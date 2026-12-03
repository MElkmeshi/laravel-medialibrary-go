package medialibrary

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"reflect"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/storage"
)

// PathGenerator returns disk-relative directories for originals, conversions and responsive images.
type PathGenerator interface{ Directory(Media, string) string }
type DefaultPaths struct{}

func (DefaultPaths) Directory(m Media, kind string) string {
	dir := strconv.FormatInt(m.ID, 10)
	if m.Connection != "" {
		dir = "connections/" + m.Connection + "/" + dir
	}
	if kind != "" {
		dir += "/" + kind
	}
	return dir
}

// DefaultFileName keeps original names and adds the conversion name before the extension.
func DefaultFileName(filename, conversion, extension string) string {
	if conversion == "" {
		return filename
	}
	return strings.TrimSuffix(filename, path.Ext(filename)) + "-" + conversion + "." + extension
}

func (l *Library) filePath(m Media, kind, filename string) (string, error) {
	if !validName(filename) {
		return "", ErrFileName
	}
	directory := l.config.Paths.Directory(m, kind)
	if l.config.Prefix != "" {
		directory = l.config.Prefix + "/" + directory
	}
	full := directory + "/" + filename
	if !fs.ValidPath(full) || strings.ContainsAny(full, "\\\x00") {
		return "", fmt.Errorf("medialibrary: invalid storage path %q", full)
	}
	return full, nil
}

func (l *Library) Find(ctx context.Context, id int64) (Media, error) {
	return l.config.Store.Find(l.context(ctx), id)
}
func (l *Library) GetMedia(ctx context.Context, owner Owner, collection string) ([]Media, error) {
	if collection == "" {
		collection = "default"
	}
	return l.config.Store.List(l.context(ctx), owner, collection)
}

// Save updates metadata. Use Rename for filenames so the physical file follows the record.
func (l *Library) Save(ctx context.Context, m *Media) error {
	ctx = l.context(ctx)
	old, err := l.Find(ctx, m.ID)
	if err != nil {
		return err
	}
	if old.FileName != m.FileName || old.OriginalPath != m.OriginalPath || old.Disk != m.Disk || old.ConversionsDisk != m.ConversionsDisk || old.Connection != m.Connection {
		return fmt.Errorf("medialibrary: Save cannot change physical storage fields")
	}
	if err := l.config.Store.Save(ctx, m); err != nil {
		return err
	}
	if !reflect.DeepEqual(old.Manipulations, m.Manipulations) {
		return l.Regenerate(ctx, m.ID, nil, false, false)
	}
	return nil
}

func (l *Library) First(ctx context.Context, owner Owner, collection string) (Media, error) {
	items, err := l.GetMedia(ctx, owner, collection)
	if err != nil {
		return Media{}, err
	}
	if len(items) == 0 {
		return Media{}, fs.ErrNotExist
	}
	return items[0], nil
}
func (l *Library) Last(ctx context.Context, owner Owner, collection string) (Media, error) {
	items, err := l.GetMedia(ctx, owner, collection)
	if err != nil {
		return Media{}, err
	}
	if len(items) == 0 {
		return Media{}, fs.ErrNotExist
	}
	return items[len(items)-1], nil
}

func (l *Library) HasMedia(ctx context.Context, owner Owner, collection string) (bool, error) {
	items, err := l.GetMedia(ctx, owner, collection)
	return len(items) > 0, err
}

func (l *Library) Path(m Media, conversion string) (string, string, error) {
	if conversion == "" {
		return m.Disk, m.OriginalPath, nil
	}
	if p := m.GeneratedConversions[conversion]; p != "" {
		return m.ConversionsDisk, p, nil
	}
	return "", "", ErrConversion
}

func (l *Library) URL(ctx context.Context, m Media, conversion string) (string, error) {
	if l.config.URL != nil {
		return l.config.URL(ctx, m, conversion)
	}
	disk, p, err := l.Path(m, conversion)
	if err != nil {
		return "", err
	}
	raw, err := storage.Use(disk).URL(ctx, p)
	if err != nil || !l.config.VersionURLs {
		return raw, err
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("v", strconv.FormatInt(m.UpdatedAt.Unix(), 10))
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (l *Library) TemporaryURL(ctx context.Context, m Media, conversion string, lifetime time.Duration) (string, error) {
	if lifetime == 0 {
		lifetime = l.config.TemporaryURLLifetime
	}
	disk, p, err := l.Path(m, conversion)
	if err != nil {
		return "", err
	}
	return storage.Use(disk).TemporaryURL(ctx, p, lifetime)
}

func (l *Library) FirstURL(ctx context.Context, owner Owner, collection, conversion string) (string, error) {
	if collection == "" {
		collection = "default"
	}
	m, err := l.First(ctx, owner, collection)
	if errors.Is(err, fs.ErrNotExist) {
		fallbacks := l.collection(owner, collection).FallbackURLs
		if value, ok := fallbacks[conversion]; ok {
			return value, nil
		}
		return fallbacks[""], nil
	}
	if err != nil {
		return "", err
	}
	return l.URL(ctx, m, conversion)
}

// FirstPath returns a disk and relative path, or an empty disk and the configured fallback path.
func (l *Library) FirstPath(ctx context.Context, owner Owner, collection, conversion string) (string, string, error) {
	if collection == "" {
		collection = "default"
	}
	m, err := l.First(ctx, owner, collection)
	if errors.Is(err, fs.ErrNotExist) {
		fallbacks := l.collection(owner, collection).FallbackPaths
		if value, ok := fallbacks[conversion]; ok {
			return "", value, nil
		}
		return "", fallbacks[""], nil
	}
	if err != nil {
		return "", "", err
	}
	return l.Path(m, conversion)
}

func (l *Library) ReadStream(ctx context.Context, m Media, conversion string) (*storage.File, error) {
	disk, p, err := l.Path(m, conversion)
	if err != nil {
		return nil, err
	}
	return storage.Use(disk).ReadStream(ctx, p)
}

func (l *Library) Delete(ctx context.Context, id int64) error {
	ctx = l.context(ctx)
	m, err := l.Find(ctx, id)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := l.config.Store.Delete(ctx, m); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			if err := l.removeFiles(ctx, m); err != nil {
				return err
			}
			return event.Dispatch(ctx, MediaDeleted{m})
		})
	})
}

func (l *Library) removeFiles(ctx context.Context, m Media) error {
	if l.config.RemoveFiles != nil {
		return l.config.RemoveFiles(ctx, m)
	}
	files := map[string][]string{m.Disk: {m.OriginalPath}}
	for _, p := range m.GeneratedConversions {
		files[m.ConversionsDisk] = append(files[m.ConversionsDisk], p)
	}
	for _, images := range m.ResponsiveImages {
		for _, image := range images {
			files[m.ConversionsDisk] = append(files[m.ConversionsDisk], image.Path)
		}
	}
	var errs []error
	for disk, paths := range files {
		for _, p := range paths {
			if err := storage.Use(disk).Delete(ctx, p); err != nil && !errors.Is(err, fs.ErrNotExist) {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func (l *Library) ClearMediaCollection(ctx context.Context, owner Owner, collection string, except ...int64) error {
	items, err := l.GetMedia(ctx, owner, collection)
	if err != nil {
		return err
	}
	keep := map[int64]bool{}
	for _, id := range except {
		keep[id] = true
	}
	for _, m := range items {
		if !keep[m.ID] {
			if err := l.Delete(ctx, m.ID); err != nil {
				return err
			}
		}
	}
	return event.Dispatch(ctx, CollectionCleared{owner, collection})
}

// SetOrder scopes IDs to an owner and collection so another model's media cannot be reordered.
func (l *Library) SetOrder(ctx context.Context, owner Owner, collection string, ids []int64, start int64) error {
	ctx = l.context(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		seen := map[int64]bool{}
		for i, id := range ids {
			m, err := l.Find(ctx, id)
			if err != nil {
				return err
			}
			if seen[id] || m.Identity() != owner || m.CollectionName != collection {
				return fmt.Errorf("medialibrary: order contains duplicate or foreign media")
			}
			seen[id] = true
			m.Order = start + int64(i)
			if err := l.Save(ctx, &m); err != nil {
				return err
			}
		}
		return nil
	})
}

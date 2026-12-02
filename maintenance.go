package medialibrary

import (
	"context"
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/storage"
)

type Selection struct {
	OwnerType  string
	Collection string
	Disk       string
	IDs        []int64
	AfterID    int64
}

// Walk visits media in bounded ID-ordered pages, including custom model stores.
func (l *Library) Walk(ctx context.Context, selection Selection, visit func(Media) error) error {
	ctx = l.context(ctx)
	after := selection.AfterID
	for {
		items, err := l.config.Store.Page(ctx, after, 100)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		for _, m := range items {
			after = m.ID
			if selection.OwnerType != "" && selection.OwnerType != m.Owner.Type || selection.Collection != "" && selection.Collection != m.CollectionName || selection.Disk != "" && selection.Disk != m.Disk || len(selection.IDs) > 0 && !slices.Contains(selection.IDs, m.ID) {
				continue
			}
			if err := visit(m); err != nil {
				return err
			}
		}
	}
}

type StoredFile struct{ Disk, Path string }

// Clean removes deprecated tracked conversions. Orphan scanning requires a dedicated nonempty Prefix.
// Dry runs report exactly the same candidate files without changing records or storage.
func (l *Library) Clean(ctx context.Context, selection Selection, dryRun, orphans bool) ([]StoredFile, error) {
	ctx = l.context(ctx)
	var removed []StoredFile
	referenced := map[StoredFile]bool{}
	var changed []Media
	err := l.Walk(ctx, Selection{}, func(m Media) error {
		referenced[StoredFile{m.Disk, m.OriginalPath}] = true
		for _, p := range m.GeneratedConversions {
			referenced[StoredFile{m.ConversionsDisk, p}] = true
		}
		for _, images := range m.ResponsiveImages {
			for _, image := range images {
				referenced[StoredFile{m.ConversionsDisk, image.Path}] = true
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = l.Walk(ctx, selection, func(m Media) error {
		active := map[string]bool{"": true}
		for _, c := range l.conversions(m) {
			if c.applies(m.CollectionName) {
				active[c.Name] = true
			}
		}
		dirty := false
		for name, p := range m.GeneratedConversions {
			if !active[name] {
				removed = append(removed, StoredFile{m.ConversionsDisk, p})
				delete(m.GeneratedConversions, name)
				dirty = true
			}
		}
		for name, images := range m.ResponsiveImages {
			if !active[name] {
				for _, image := range images {
					removed = append(removed, StoredFile{m.ConversionsDisk, image.Path})
				}
				delete(m.ResponsiveImages, name)
				delete(m.Placeholders, name)
				dirty = true
			}
		}
		if dirty {
			changed = append(changed, m)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if orphans {
		if l.config.Prefix == "" {
			return nil, fmt.Errorf("medialibrary: orphan scanning requires a dedicated Prefix")
		}
		if selection.OwnerType != "" || selection.Collection != "" || len(selection.IDs) > 0 || selection.AfterID != 0 {
			return nil, fmt.Errorf("medialibrary: orphan scanning can only be scoped by disk")
		}
		disks := []string{selection.Disk}
		if selection.Disk == "" {
			disks = nil
			for disk := range config.From(ctx).Filesystems.Disks {
				disks = append(disks, disk)
			}
			slices.Sort(disks)
		}
		for _, disk := range disks {
			for p, err := range storage.Use(disk).AllFiles(ctx, l.config.Prefix) {
				if err != nil {
					return nil, err
				}
				f := StoredFile{disk, p}
				if !referenced[f] {
					removed = append(removed, f)
				}
			}
		}
	}
	if dryRun {
		return removed, nil
	}
	for _, file := range removed {
		if err := storage.Use(file.Disk).Delete(ctx, file.Path); err != nil {
			return removed, err
		}
	}
	for i := range changed {
		if err := l.config.Store.Save(ctx, &changed[i]); err != nil {
			return removed, err
		}
	}
	return removed, nil
}

type maintenanceCommand struct {
	operation                                           string
	model, collection, disk, ids, only                  string
	after                                               int64
	missing, queued, responsive, dryRun, orphans, force bool
}

func (c *maintenanceCommand) Name() string        { return "media-library:" + c.operation }
func (c *maintenanceCommand) Description() string { return "Manage media files: " + c.operation }
func (c *maintenanceCommand) Flags(f *flag.FlagSet) {
	f.StringVar(&c.model, "model", "", "Select owner type")
	f.StringVar(&c.collection, "collection", "", "Select collection")
	f.StringVar(&c.disk, "disk", "", "Select disk")
	f.StringVar(&c.ids, "ids", "", "Comma-separated media IDs")
	f.Int64Var(&c.after, "starting-from-id", 0, "Resume after this media ID")
	f.BoolVar(&c.force, "force", false, "Allow destructive work in production")
	f.BoolVar(&c.dryRun, "dry-run", false, "Report without changing files")
	if c.operation == "regenerate" {
		f.StringVar(&c.only, "only", "", "Comma-separated conversion names")
		f.BoolVar(&c.missing, "only-missing", false, "Only generate missing files")
		f.BoolVar(&c.queued, "queue-all", false, "Queue all selected conversions")
		f.BoolVar(&c.responsive, "with-responsive-images", false, "Also regenerate responsive images")
	}
	if c.operation == "clean" {
		f.BoolVar(&c.orphans, "orphans", false, "Remove untracked files below dedicated Prefix")
	}
}
func (c *maintenanceCommand) Run(ctx context.Context, out *console.Console) error {
	if config.From(ctx).App.Env == "production" && !c.force && !c.dryRun {
		return fmt.Errorf("medialibrary: use --force for production maintenance")
	}
	selection := Selection{OwnerType: c.model, Collection: c.collection, Disk: c.disk, AfterID: c.after}
	if c.ids != "" {
		for _, raw := range strings.Split(c.ids, ",") {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id < 1 {
				return fmt.Errorf("medialibrary: invalid ID %q", raw)
			}
			selection.IDs = append(selection.IDs, id)
		}
	}
	l := From(ctx)
	if c.operation == "clean" {
		files, err := l.Clean(ctx, selection, c.dryRun, c.orphans)
		if err != nil {
			return err
		}
		for _, file := range files {
			out.Line(file.Disk + ":" + file.Path)
		}
		return nil
	}
	var names []string
	if c.only != "" {
		names = strings.Split(c.only, ",")
	}
	return l.Walk(ctx, selection, func(m Media) error {
		if c.dryRun {
			out.Line(strconv.FormatInt(m.ID, 10))
			return nil
		}
		if c.operation == "clear" {
			return l.Delete(ctx, m.ID)
		}
		if err := l.Regenerate(ctx, m.ID, names, c.missing, c.queued); err != nil {
			return err
		}
		if c.responsive {
			return l.dispatch(ctx, m.ID, nil, c.missing, c.queued, true)
		}
		return nil
	})
}

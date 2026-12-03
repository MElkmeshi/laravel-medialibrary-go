package medialibrary

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/storage"
)

// Copy associates a fresh original with another owner, retaining metadata and regenerating its conversions.
func (l *Library) Copy(ctx context.Context, id int64, owner Owner, collection, disk string, configure ...func(*FileAdder)) (Media, error) {
	m, err := l.Find(ctx, id)
	if err != nil {
		return Media{}, err
	}
	adder := l.AddMediaFromDisk(owner, m.OriginalPath, m.Disk).PreservingOriginal().UsingFileName(m.FileName).UsingName(m.Name).WithCustomProperties(m.CustomProperties).WithManipulations(m.Manipulations)
	for _, change := range configure {
		change(adder)
	}
	return adder.ToMediaCollection(ctx, collection, disk)
}

// Move copies successfully before deleting the old association. The new media ID may differ.
func (l *Library) Move(ctx context.Context, id int64, owner Owner, collection, disk string, configure ...func(*FileAdder)) (Media, error) {
	m, err := l.Copy(ctx, id, owner, collection, disk, configure...)
	if err != nil {
		return m, err
	}
	if err := l.Delete(ctx, id); err != nil {
		return m, err
	}
	return m, nil
}

// Rename changes the original's filename without discarding generated conversions.
func (l *Library) Rename(ctx context.Context, id int64, filename string) (Media, error) {
	ctx = l.context(ctx)
	m, err := l.Find(ctx, id)
	if err != nil {
		return Media{}, err
	}
	filename, err = SanitizeFileName(filename, l.config.DisallowedExtensions, l.config.AllowedExtensions)
	if err != nil {
		return Media{}, err
	}
	if filename == m.FileName {
		return m, nil
	}
	old := m.OriginalPath
	m.FileName = filename
	m.OriginalPath, err = l.filePath(m, "", filename)
	if err != nil {
		return Media{}, err
	}
	if m.OriginalPath == old {
		return Media{}, fmt.Errorf("medialibrary: renamed file must have a distinct storage path")
	}
	if exists, err := storage.Use(m.Disk).Exists(ctx, m.OriginalPath); err != nil {
		return Media{}, err
	} else if exists {
		return Media{}, fmt.Errorf("medialibrary: rename destination already exists")
	}
	source, err := storage.Use(m.Disk).ReadStream(ctx, old)
	if err != nil {
		return Media{}, err
	}
	writeErr := storage.Use(m.Disk).WriteStream(ctx, m.OriginalPath, source)
	closeErr := source.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return Media{}, err
	}
	if err := l.config.Store.Save(ctx, &m); err != nil {
		return Media{}, errors.Join(err, storage.Use(m.Disk).Delete(context.WithoutCancel(ctx), m.OriginalPath))
	}
	err = db.AfterCommit(ctx, func(ctx context.Context) error { return storage.Use(m.Disk).Delete(ctx, old) })
	return m, err
}

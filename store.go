package medialibrary

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

// Store is the persistence boundary used by every operation, including workers and maintenance.
// Implementations must reject stale saves with ErrConflict and order List by Order, then ID.
type Store interface {
	Find(context.Context, int64) (Media, error)
	List(context.Context, Owner, string) ([]Media, error)
	Page(context.Context, int64, int) ([]Media, error)
	Insert(context.Context, *Media) error
	Save(context.Context, *Media) error
	Delete(context.Context, Media) error
}

// ModelStore persists an application's real model type, retaining its extra fields and hooks.
// The model must embed Media and use the same database connection as package transactions.
type ModelStore[T any] struct{ record func(*T) *Media }

func NewModelStore[T any](record func(*T) *Media) *ModelStore[T] {
	return &ModelStore[T]{record: record}
}

func (s *ModelStore[T]) snapshot(row *T) Media {
	return *s.record(row)
}

func (s *ModelStore[T]) assign(row *T, m Media) {
	*s.record(row) = m
}

func (s *ModelStore[T]) Find(ctx context.Context, id int64) (Media, error) {
	row, err := model.Find[T](ctx, id)
	if err != nil {
		return Media{}, err
	}
	return s.snapshot(&row), nil
}

func (s *ModelStore[T]) List(ctx context.Context, owner Owner, collection string) ([]Media, error) {
	q := model.Query[T]().WhereEq("owner_type", owner.Type).WhereEq("owner_id", owner.ID)
	if collection != "*" {
		q = q.WhereEq("collection_name", collection)
	}
	rows, err := q.OrderBy("order_column").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Media, 0, len(rows))
	for i := range rows {
		items = append(items, s.snapshot(&rows[i]))
	}
	return items, nil
}

func (s *ModelStore[T]) Page(ctx context.Context, after int64, limit int) ([]Media, error) {
	rows, err := model.Query[T]().WhereGt("id", after).OrderBy("id").Limit(limit).Get(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Media, 0, len(rows))
	for i := range rows {
		items = append(items, s.snapshot(&rows[i]))
	}
	return items, nil
}

func (s *ModelStore[T]) Insert(ctx context.Context, m *Media) error {
	var row T
	m.Revision = 1
	s.assign(&row, *m)
	if err := model.Create(ctx, &row); err != nil {
		return err
	}
	*m = s.snapshot(&row)
	return nil
}

func (s *ModelStore[T]) Save(ctx context.Context, m *Media) error {
	var saved Media
	err := db.Transaction(ctx, func(ctx context.Context) error {
		row, err := model.Query[T]().LockForUpdate().Find(ctx, m.ID)
		if err != nil {
			return err
		}
		if s.record(&row).Revision != m.Revision {
			return ErrConflict
		}
		copy := *m
		copy.Revision++
		copy.UpdatedAt = date.Now(ctx)
		s.assign(&row, copy)
		if err := model.Save(ctx, &row); err != nil {
			return err
		}
		saved = s.snapshot(&row)
		return nil
	})
	if err == nil {
		*m = saved
	}
	return err
}

func (s *ModelStore[T]) Delete(ctx context.Context, m Media) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		row, err := model.Query[T]().LockForUpdate().Find(ctx, m.ID)
		if err != nil {
			return err
		}
		if s.record(&row).Revision != m.Revision {
			return ErrConflict
		}
		return model.Delete(ctx, &row)
	})
}

// CreateMediaTable creates the portable schema. Custom models may add columns in a later migration.
func CreateMediaTable(ctx context.Context) error { return CreateTable(ctx, "media") }

func CreateTable(ctx context.Context, name string) error {
	if name == "" {
		return fmt.Errorf("medialibrary: empty table name")
	}
	return schema.Create(ctx, name, func(t *schema.Blueprint) {
		t.ID()
		t.String("owner_type")
		t.String("owner_id")
		t.String("collection_name")
		t.BigInteger("order_column")
		t.BigInteger("revision")
		mediaColumns(t)
		t.Timestamps()
		t.Index("owner_type", "owner_id", "collection_name")
	})
}

func mediaColumns(t *schema.Blueprint) {
	for _, name := range []string{"uuid", "connection", "name", "file_name", "mime_type", "disk", "conversions_disk", "original_path"} {
		t.String(name).Default("")
	}
	t.BigInteger("size").Default(0)
	for _, name := range []string{"custom_properties", "manipulations", "generated_conversions", "responsive_images", "placeholders"} {
		t.JSON(name).Default("null")
	}
}

// createLegacyMediaTable preserves the already released migration verbatim in behavior.
func createLegacyMediaTable(ctx context.Context) error {
	return schema.Create(ctx, "media", func(t *schema.Blueprint) {
		t.ID()
		t.String("owner_type")
		t.String("owner_id")
		t.String("collection_name")
		t.BigInteger("order_column")
		t.BigInteger("revision")
		t.JSON("data")
		t.Timestamps()
		t.Index("owner_type", "owner_id", "collection_name")
	})
}

// UpgradeTable migrates a v0.1.0 snapshot table to native model columns.
// The default package migrations call it automatically for the media table.
// Custom tables created before v0.1.1 need a new migration calling this function.
func UpgradeTable(ctx context.Context, name string) error {
	if err := schema.Alter(ctx, name, mediaColumns); err != nil {
		return err
	}
	var after int64
	for {
		var rows []struct {
			ID   int64          `json:"id"`
			Data db.JSON[Media] `json:"data"`
		}
		if err := db.Table(name).Select("id", "data").WhereGt("id", after).OrderBy("id").Limit(100).GetInto(ctx, &rows); err != nil {
			return err
		}
		if len(rows) == 0 {
			break
		}
		for _, row := range rows {
			m := row.Data.V
			_, err := db.Table(name).WhereEq("id", row.ID).Update(ctx, db.Values{
				"uuid": m.UUID, "connection": m.Connection, "name": m.Name, "file_name": m.FileName,
				"mime_type": m.MIMEType, "size": m.Size, "disk": m.Disk,
				"conversions_disk": m.ConversionsDisk, "original_path": m.OriginalPath,
				"custom_properties": m.CustomProperties, "manipulations": m.Manipulations,
				"generated_conversions": m.GeneratedConversions, "responsive_images": m.ResponsiveImages,
				"placeholders": m.Placeholders,
			})
			if err != nil {
				return err
			}
			after = row.ID
		}
	}
	return schema.Alter(ctx, name, func(t *schema.Blueprint) { t.DropColumn("data") })
}

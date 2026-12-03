package medialibrary

import (
	"context"
	"fmt"
	"time"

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

// Record can be embedded in a custom Laravel model with extra fields and model hooks.
type Record struct {
	ID             int64          `json:"id"`
	OwnerType      string         `json:"owner_type"`
	OwnerID        string         `json:"owner_id"`
	CollectionName string         `json:"collection_name"`
	OrderColumn    int64          `json:"order_column"`
	Revision       int64          `json:"revision"`
	Data           db.JSON[Media] `json:"data"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

func (Record) TableName() string { return "media" }

// ModelStore persists an application's real model type, retaining its extra fields and hooks.
// The model must embed Record and use the same database connection as package transactions.
type ModelStore[T any] struct{ record func(*T) *Record }

func NewModelStore[T any](record func(*T) *Record) *ModelStore[T] {
	return &ModelStore[T]{record: record}
}

func (s *ModelStore[T]) snapshot(row *T) Media {
	r := s.record(row)
	m := r.Data.V
	m.ID, m.Owner, m.CollectionName, m.Order, m.Revision = r.ID, Owner{r.OwnerType, r.OwnerID}, r.CollectionName, r.OrderColumn, r.Revision
	m.CreatedAt, m.UpdatedAt = r.CreatedAt, r.UpdatedAt
	return m
}

func (s *ModelStore[T]) assign(row *T, m Media) {
	r := s.record(row)
	r.ID, r.OwnerType, r.OwnerID, r.CollectionName = m.ID, m.Owner.Type, m.Owner.ID, m.CollectionName
	r.OrderColumn, r.Revision, r.Data = m.Order, m.Revision, db.JSON[Media]{V: m}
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
		t.JSON("data")
		t.Timestamps()
		t.Index("owner_type", "owner_id", "collection_name")
	})
}

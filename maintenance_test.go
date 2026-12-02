package medialibrary_test

import (
	"fmt"
	"reflect"
	"testing"

	ml "github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/storage"
)

func TestMaintenanceDryRunSelectionAndOrphanBoundaries(t *testing.T) {
	client := application(t, func(c *ml.Config) { c.Prefix = "owned" })
	ctx := client.Context()
	l := ml.From(ctx)
	owner := ml.Owner{Type: "article", ID: "maintenance"}
	first, err := l.AddMediaFromString(owner, "keep original").ToMediaCollection(ctx, "files")
	noError(t, err)
	second, err := l.AddMediaFromString(owner, "keep selected neighbor").ToMediaCollection(ctx, "files")
	noError(t, err)
	old := fmt.Sprintf("owned/%d/conversions/old.jpg", first.ID)
	noError(t, storage.Use("public").Put(ctx, old, []byte("old conversion")))
	first.GeneratedConversions["old"] = old
	noError(t, l.Save(ctx, &first))
	noError(t, storage.Use("public").Put(ctx, "owned/orphan.txt", []byte("orphan")))
	noError(t, storage.Use("public").Put(ctx, "outside.txt", []byte("outside")))

	files, err := l.Clean(ctx, ml.Selection{IDs: []int64{second.ID}}, true, false)
	noError(t, err)
	if len(files) != 0 {
		t.Fatalf("clean ignored ID selection: %v", files)
	}
	files, err = l.Clean(ctx, ml.Selection{IDs: []int64{first.ID}}, true, false)
	noError(t, err)
	want := []ml.StoredFile{{Disk: "public", Path: old}}
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("dry run files %v, want %v", files, want)
	}
	reloaded, err := l.Find(ctx, first.ID)
	noError(t, err)
	if !reloaded.HasGeneratedConversion("old") {
		t.Fatal("dry run changed metadata")
	}
	for _, key := range []string{old, "owned/orphan.txt", "outside.txt"} {
		if exists, err := storage.Use("public").Exists(ctx, key); err != nil || !exists {
			t.Fatalf("dry run removed %s: %v %v", key, exists, err)
		}
	}
	if _, err := l.Clean(ctx, ml.Selection{OwnerType: "article"}, false, true); err == nil {
		t.Fatal("orphan cleanup accepted partial database references")
	}
	client.Command("media-library:clean --disk=public --orphans").AssertSuccessful()
	reloaded, err = l.Find(ctx, first.ID)
	noError(t, err)
	if reloaded.HasGeneratedConversion("old") {
		t.Fatal("clean retained obsolete conversion metadata")
	}
	for _, key := range []string{old, "owned/orphan.txt"} {
		if exists, err := storage.Use("public").Exists(ctx, key); err != nil || exists {
			t.Fatalf("clean retained %s: %v %v", key, exists, err)
		}
	}
	for _, key := range []string{first.OriginalPath, second.OriginalPath, "outside.txt"} {
		if exists, err := storage.Use("public").Exists(ctx, key); err != nil || !exists {
			t.Fatalf("clean removed referenced or outside file %s: %v %v", key, exists, err)
		}
	}
	client.Command(fmt.Sprintf("media-library:clear --ids=%d --dry-run", first.ID)).AssertSuccessful()
	client.AssertDatabaseCount("media", 2)
	client.Command(fmt.Sprintf("media-library:clear --ids=%d", first.ID)).AssertSuccessful()
	client.AssertDatabaseCount("media", 1)
	_, err = l.Find(ctx, second.ID)
	noError(t, err)
}

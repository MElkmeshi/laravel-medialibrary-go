package medialibrary_test

import (
	"testing"

	"golang.org/x/mod/zip"
)

func TestModuleArchive(t *testing.T) {
	files, err := zip.CheckDir(".")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("module archive: %d valid files, %d omitted, %d invalid", len(files.Valid), len(files.Omitted), len(files.Invalid))
}

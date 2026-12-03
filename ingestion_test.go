package medialibrary_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ml "github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/storage"
)

func TestAlternateSourcesAndFailedReads(t *testing.T) {
	client := application(t, func(c *ml.Config) { c.MaxFileSize = 8 })
	ctx := client.Context()
	l := ml.From(ctx)
	owner := ml.Owner{Type: "article", ID: "sources"}
	noError(t, storage.Use("public").Put(ctx, "source.txt", []byte("on disk")))

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "upload.txt")
	noError(t, err)
	_, err = io.WriteString(part, "uploaded")
	noError(t, err)
	noError(t, writer.Close())
	request := httptest.NewRequest(http.MethodPost, "/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	noError(t, request.ParseMultipartForm(1024))
	t.Cleanup(func() { request.MultipartForm.RemoveAll() })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing.txt" {
			http.Error(w, "missing", http.StatusNotFound)
			return
		}
		io.WriteString(w, "download")
	}))
	defer server.Close()
	for _, tc := range []struct {
		adder *ml.FileAdder
		want  string
	}{
		{l.AddMediaFromDisk(owner, "source.txt", "public"), "on disk"},
		{l.AddMediaFromBase64(owner, "base64.txt", "data:text/plain;base64,"+base64.StdEncoding.EncodeToString([]byte("decoded"))), "decoded"},
		{l.AddMediaFromUpload(owner, request.MultipartForm.File["file"][0]), "uploaded"},
		{l.AddMediaFromURL(owner, server.URL+"/remote.txt"), "download"},
	} {
		m, err := tc.adder.ToMediaCollection(ctx, "files")
		noError(t, err)
		got, err := storage.Use(m.Disk).Get(ctx, m.OriginalPath)
		noError(t, err)
		if string(got) != tc.want {
			t.Fatalf("source contents %q, want %q", got, tc.want)
		}
		if _, err := tc.adder.ToMediaCollection(ctx, "files"); err == nil {
			t.Fatal("reused file adder created another attachment")
		}
	}
	if exists, err := storage.Use("public").Exists(ctx, "source.txt"); err != nil || exists {
		t.Fatalf("disk source was not moved: %v %v", exists, err)
	}
	for _, adder := range []*ml.FileAdder{
		l.AddMediaFromBase64(owner, "invalid.txt", "not base64!"),
		l.AddMediaFromBase64(owner, "invalid.txt", "data:text/plain,plain"),
		l.AddMediaFromURL(owner, server.URL+"/missing.txt"),
		l.AddMediaFromURL(owner, "file:///etc/passwd"),
		l.AddMediaFromStream(owner, "large.txt", strings.NewReader("123456789")),
	} {
		if _, err := adder.ToMediaCollection(ctx, "files"); err == nil {
			t.Fatal("invalid input accepted")
		}
	}
	readErr := errors.New("broken reader")
	_, err = l.AddMediaFromStream(owner, "broken.txt", io.MultiReader(strings.NewReader("partial"), failingReader{readErr})).ToMediaCollection(ctx, "files")
	if !errors.Is(err, readErr) {
		t.Fatalf("read error lost: %v", err)
	}
	client.AssertDatabaseCount("media", 4)
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

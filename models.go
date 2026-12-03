package medialibrary

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"reflect"

	"go.laravel.com/model"
)

// OwnerOf derives an identity from a model's primary key and native morph name.
// Use it with a configured Library, such as one selected with OnConnection.
// A zero primary key is rejected. Route keys such as slugs are not used.
func OwnerOf[M any](owner *M) (Owner, error) {
	if owner == nil {
		return Owner{}, fmt.Errorf("medialibrary: owner must not be nil")
	}
	if _, err := model.KeyField(reflect.TypeFor[M]()); err != nil {
		return Owner{}, fmt.Errorf("medialibrary: owner: %w", err)
	}
	key := model.Keys([]M{*owner})[0]
	if key == nil || reflect.ValueOf(key).IsZero() {
		return Owner{}, fmt.Errorf("medialibrary: save the owner before attaching files")
	}
	return Owner{Type: model.MorphName[M](), ID: fmt.Sprint(key)}, nil
}

// AddMedia attaches a local file to a saved model. Reads use model.Load or model.Related.
func AddMedia[M any](ctx context.Context, owner *M, filename string) *FileAdder {
	identity, err := OwnerOf(owner)
	adder := From(ctx).AddMedia(identity, filename)
	adder.err = err
	return adder
}

// AddMediaFromStream attaches a caller-owned stream to a saved model.
func AddMediaFromStream[M any](ctx context.Context, owner *M, filename string, r io.Reader) *FileAdder {
	identity, err := OwnerOf(owner)
	adder := From(ctx).AddMediaFromStream(identity, filename, r)
	adder.err = err
	return adder
}

// AddMediaFromString attaches UTF-8 text to a saved model.
func AddMediaFromString[M any](ctx context.Context, owner *M, text string) *FileAdder {
	identity, err := OwnerOf(owner)
	adder := From(ctx).AddMediaFromString(identity, text)
	adder.err = err
	return adder
}

// AddMediaFromBase64 attaches base64-encoded data to a saved model.
func AddMediaFromBase64[M any](ctx context.Context, owner *M, filename, encoded string) *FileAdder {
	identity, err := OwnerOf(owner)
	adder := From(ctx).AddMediaFromBase64(identity, filename, encoded)
	if err != nil {
		adder.err = err
	}
	return adder
}

// AddMediaFromUpload attaches an uploaded file to a saved model.
func AddMediaFromUpload[M any](ctx context.Context, owner *M, file *multipart.FileHeader) *FileAdder {
	identity, err := OwnerOf(owner)
	adder := From(ctx).AddMediaFromUpload(identity, file)
	adder.err = err
	return adder
}

// AddMediaFromDisk attaches a file from a configured Laravel disk to a saved model.
func AddMediaFromDisk[M any](ctx context.Context, owner *M, key, disk string) *FileAdder {
	identity, err := OwnerOf(owner)
	adder := From(ctx).AddMediaFromDisk(identity, key, disk)
	adder.err = err
	return adder
}

// AddMediaFromURL attaches a trusted HTTP(S) URL to a saved model.
func AddMediaFromURL[M any](ctx context.Context, owner *M, raw string) *FileAdder {
	identity, err := OwnerOf(owner)
	adder := From(ctx).AddMediaFromURL(identity, raw)
	if err != nil {
		adder.err = err
	}
	return adder
}

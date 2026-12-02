package medialibrary_test

import (
	"fmt"

	medialibrary "github.com/spatie/laravel-medialibrary-go"
)

func ExampleMedia_CustomProperty() {
	media := medialibrary.Media{}
	media.SetCustomProperty("author.name", "Ada")
	name, ok := media.CustomProperty("author.name")
	fmt.Println(name, ok)
	// Output: Ada true
}

func ExampleSanitizeFileName() {
	cfg := medialibrary.DefaultConfig()
	name, err := medialibrary.SanitizeFileName("A photo#1.jpg", cfg.DisallowedExtensions, nil)
	fmt.Println(name, err)
	// Output: A-photo-1.jpg <nil>
}

// Package medialibrary associates files, conversions and responsive images with Laravel Go models.
package medialibrary

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrTooLarge   = errors.New("medialibrary: file exceeds maximum size")
	ErrFileName   = errors.New("medialibrary: filename is not allowed")
	ErrRejected   = errors.New("medialibrary: file is not accepted by collection")
	ErrConflict   = errors.New("medialibrary: media was changed by another writer")
	ErrConversion = errors.New("medialibrary: conversion does not exist")
)

// Owner identifies a saved application model. IDs may be integers or UUIDs represented as strings.
type Owner struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// Media is the portable snapshot used by storage strategies, jobs and custom persistence.
type Media struct {
	ID                   int64                        `json:"id"`
	UUID                 string                       `json:"uuid"`
	Owner                Owner                        `json:"owner"`
	Connection           string                       `json:"connection"`
	CollectionName       string                       `json:"collection_name"`
	Name                 string                       `json:"name"`
	FileName             string                       `json:"file_name"`
	MIMEType             string                       `json:"mime_type"`
	Size                 int64                        `json:"size"`
	Disk                 string                       `json:"disk"`
	ConversionsDisk      string                       `json:"conversions_disk"`
	OriginalPath         string                       `json:"original_path"`
	Order                int64                        `json:"order"`
	Revision             int64                        `json:"revision"`
	CustomProperties     map[string]any               `json:"custom_properties"`
	Manipulations        map[string][]Manipulation    `json:"manipulations"`
	GeneratedConversions map[string]string            `json:"generated_conversions"`
	ResponsiveImages     map[string][]ResponsiveImage `json:"responsive_images"`
	Placeholders         map[string]string            `json:"placeholders"`
	CreatedAt            time.Time                    `json:"created_at"`
	UpdatedAt            time.Time                    `json:"updated_at"`
}

type ResponsiveImage struct {
	Path   string `json:"path"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

func (m Media) HasGeneratedConversion(name string) bool { return m.GeneratedConversions[name] != "" }

// CustomProperty reads a dot-separated path. The boolean distinguishes a missing key from a stored null.
func (m Media) CustomProperty(key string) (any, bool) {
	var value any = m.CustomProperties
	for _, part := range strings.Split(key, ".") {
		object, ok := value.(map[string]any)
		if !ok {
			return nil, false
		}
		value, ok = object[part]
		if !ok {
			return nil, false
		}
	}
	return value, true
}

func (m *Media) SetCustomProperty(key string, value any) {
	if m.CustomProperties == nil {
		m.CustomProperties = map[string]any{}
	}
	object := m.CustomProperties
	parts := strings.Split(key, ".")
	for _, part := range parts[:len(parts)-1] {
		next, ok := object[part].(map[string]any)
		if !ok {
			next = map[string]any{}
			object[part] = next
		}
		object = next
	}
	object[parts[len(parts)-1]] = value
}

func (m *Media) ForgetCustomProperty(key string) {
	object := m.CustomProperties
	parts := strings.Split(key, ".")
	for _, part := range parts[:len(parts)-1] {
		next, ok := object[part].(map[string]any)
		if !ok {
			return
		}
		object = next
	}
	delete(object, parts[len(parts)-1])
}

// Collection defines the same collection-level policies as PHP's registerMediaCollections.
type Collection struct {
	Name             string
	Disk             string
	ConversionsDisk  string
	AcceptsMIMETypes []string
	AcceptsFile      func(Media) bool
	OnlyKeepLatest   int
	Responsive       bool
	FallbackURLs     map[string]string
	FallbackPaths    map[string]string
	Conversions      func(Media) []Conversion
}

// Profile replaces model-level collection and conversion registration. It must be safe for concurrent use.
type Profile interface {
	Collections(Owner) []Collection
	Conversions(Media) []Conversion
}

// StaticProfile is useful when every model of a type shares the same registration.
type StaticProfile struct {
	MediaCollections []Collection
	MediaConversions []Conversion
}

func (p StaticProfile) Collections(Owner) []Collection { return p.MediaCollections }
func (p StaticProfile) Conversions(Media) []Conversion { return p.MediaConversions }

type MediaAdded struct{ Media Media }
type MediaDeleted struct{ Media Media }
type CollectionCleared struct {
	Owner      Owner
	Collection string
}
type ConversionStarting struct {
	Media      Media
	Conversion string
}
type ConversionCompleted struct {
	Media      Media
	Conversion string
}
type ResponsiveImagesGenerated struct {
	Media      Media
	Conversion string
}

package medialibrary

import (
	"archive/zip"
	"context"
	"fmt"
	"html"
	"io"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/mail"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// Download returns a native range-aware download response. The caller must authorize access first.
func (l *Library) Download(ctx context.Context, m Media, conversion string, inline bool) *web.Response {
	disk, p, err := l.Path(m, conversion)
	if err != nil {
		return web.Fail(err)
	}
	if inline {
		return web.DiskFile(storage.From(ctx).Disk(disk), p)
	}
	return web.DiskDownload(storage.From(ctx).Disk(disk), p, path.Base(p))
}

func (l *Library) MailAttachment(m Media, conversion string) (mail.Attachment, error) {
	disk, p, err := l.Path(m, conversion)
	if err != nil {
		return mail.Attachment{}, err
	}
	return mail.AttachDisk(disk, p).As(path.Base(p)), nil
}

// AvailableConversion selects the first generated conversion, or the original when none is ready.
func (m Media) AvailableConversion(names ...string) string {
	for _, name := range names {
		if m.HasGeneratedConversion(name) {
			return name
		}
	}
	return ""
}

func (l *Library) Srcset(ctx context.Context, m Media, conversion string) (string, error) {
	var entries []string
	for _, image := range m.ResponsiveImages[conversion] {
		u, err := storage.Use(m.ConversionsDisk).URL(ctx, image.Path)
		if err != nil {
			return "", err
		}
		entries = append(entries, u+" "+strconv.Itoa(image.Width)+"w")
	}
	if placeholder := m.Placeholders[conversion]; placeholder != "" && len(entries) > 0 {
		entries = append(entries, placeholder+" 1w")
	}
	return strings.Join(entries, ", "), nil
}

// ImageHTML escapes text and attribute values. Event handlers and URL-bearing custom attributes are not accepted.
// Applications may render their own template using URL and Srcset instead.
func (l *Library) ImageHTML(ctx context.Context, m Media, conversion string, attributes map[string]string) (string, error) {
	u, err := l.URL(ctx, m, conversion)
	if err != nil {
		return "", err
	}
	attrs := map[string]string{"src": u, "alt": m.Name}
	if srcset, err := l.Srcset(ctx, m, conversion); err != nil {
		return "", err
	} else if srcset != "" {
		attrs["srcset"] = srcset
		attrs["sizes"] = "100vw"
	}
	for key, value := range attributes {
		if !slices.Contains([]string{"alt", "class", "id", "sizes", "loading", "width", "height", "title", "decoding", "fetchpriority"}, key) && !strings.HasPrefix(key, "data-") && !strings.HasPrefix(key, "aria-") {
			return "", fmt.Errorf("medialibrary: HTML attribute %q is not allowed", key)
		}
		if strings.ContainsAny(key, " \t\n\r\"'<>/=") {
			return "", fmt.Errorf("medialibrary: invalid HTML attribute")
		}
		attrs[key] = value
	}
	var b strings.Builder
	b.WriteString("<img")
	for _, key := range slices.Sorted(maps.Keys(attrs)) {
		b.WriteString(" " + key + "=\"" + html.EscapeString(attrs[key]) + "\"")
	}
	b.WriteString(">")
	return b.String(), nil
}

// WriteZIP streams an archive without buffering file contents. Duplicate names receive numbered suffixes.
func (l *Library) WriteZIP(ctx context.Context, w io.Writer, items []Media) error {
	archive := zip.NewWriter(w)
	used := map[string]bool{}
	for _, m := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		prefix := ""
		if value, ok := m.CustomProperty("zip_filename_prefix"); ok {
			prefix, ok = value.(string)
			if !ok {
				return fmt.Errorf("medialibrary: zip_filename_prefix must be a string")
			}
			prefix = strings.ReplaceAll(prefix, "\\", "/")
			parts := strings.Split(prefix, "/")
			clean := parts[:0]
			for _, part := range parts {
				if part != "" && part != "." && part != ".." {
					clean = append(clean, part)
				}
			}
			prefix = strings.Join(clean, "/")
		}
		if !validName(m.FileName) {
			return ErrFileName
		}
		name := path.Join(prefix, m.FileName)
		for n := 1; used[name]; n++ {
			name = path.Join(prefix, strings.TrimSuffix(m.FileName, path.Ext(m.FileName))+fmt.Sprintf(" (%d)", n)+path.Ext(m.FileName))
		}
		used[name] = true
		entry, err := archive.Create(name)
		if err != nil {
			return err
		}
		file, err := l.ReadStream(ctx, m, "")
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(entry, file)
		closeErr := file.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return archive.Close()
}

// ZIPDownload streams a ZIP response. The caller must authorize every media item before returning it.
func (l *Library) ZIPDownload(ctx context.Context, name string, items []Media) *web.Response {
	return web.StreamDownload(name, func(w io.Writer) error { return l.WriteZIP(ctx, w, items) })
}

package laneshift

import (
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path"
	"slices"
	"strings"
)

// Upload stores files from a multipart/form-data request on a disk, the way
// `$request->file($field)->store($dir, $disk)` does (random 40-character name plus the extension).
type Upload struct {
	Disk *Disk
	Dir  string // directory on the disk, "" = root
	// MaxMemory is the multipart parse memory budget (rest spills to temp files). Default 32 MiB.
	MaxMemory int64
	// MaxSize rejects bigger uploads with ErrTooLarge; 0 = unlimited.
	MaxSize int64
	// AllowedExtensions, when set, restricts uploads to these extensions (lower case, no dot, e.g. "png").
	// An upload with any other extension is ErrExtensionNotAllowed.
	AllowedExtensions []string
}

// ErrExtensionNotAllowed is returned when the file's extension is not in Upload.AllowedExtensions.
var ErrExtensionNotAllowed = errors.New("laneshift: uploaded file type not allowed")

// ErrTooLarge is returned when the uploaded file exceeds Upload.MaxSize.
var ErrTooLarge = errors.New("laneshift: uploaded file too large")

// FromMultipart stores the file in form field `field` and returns its stored path (dir/hash.ext).
// A request with no such file is http.ErrMissingFile.
func (u Upload) FromMultipart(ctx context.Context, r *http.Request, field string) (string, error) {
	mem := u.MaxMemory
	if mem <= 0 {
		mem = 32 << 20
	}
	if u.MaxSize > 0 {
		// Cap the body before parsing, or an oversize upload is fully buffered/spooled to disk before the
		// size check below can reject it. The slack covers multipart framing and the other form fields.
		r.Body = http.MaxBytesReader(nil, r.Body, u.MaxSize+1<<20)
	}
	if err := r.ParseMultipartForm(mem); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return "", ErrTooLarge
		}
		return "", err
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	f, h, err := r.FormFile(field)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return u.store(ctx, f, h)
}

func (u Upload) store(ctx context.Context, f multipart.File, h *multipart.FileHeader) (string, error) {
	if u.MaxSize > 0 && h.Size > u.MaxSize {
		return "", ErrTooLarge
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(h.Filename), "."))
	if len(u.AllowedExtensions) > 0 && !slices.Contains(u.AllowedExtensions, ext) {
		return "", ErrExtensionNotAllowed
	}
	// The client's Content-Type is never trusted: it ends up as the object's Content-Type on S3, so a
	// spoofed text/html would be served as a page. Derive it from the extension or the bytes instead.
	ct := safeContentType(ext, data)
	if ext == "" { // Laravel guesses the extension from the content type
		if exts, _ := mime.ExtensionsByType(ct); len(exts) > 0 && ct != "application/octet-stream" {
			ext = strings.TrimPrefix(exts[0], ".")
		}
	}
	stored := path.Join(u.Dir, hashName(ext))
	if err := u.Disk.Put(ctx, stored, data, &PutOptions{ContentType: ct}); err != nil {
		return "", err
	}
	n, _ := NormalizePath(stored)
	return n, nil
}

// passiveTypes are the only media types stored as-is: formats a browser displays without running script.
// Anything else (HTML, SVG, any XML flavour, JavaScript, unknown types) is stored as application/octet-stream,
// so an uploaded file can never be served from a public bucket as an active page.
var passiveTypes = map[string]bool{
	"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true, "image/avif": true, "image/bmp": true,
	"image/x-icon": true, "image/vnd.microsoft.icon": true,
	"application/pdf": true, "text/plain": true, "text/csv": true, "application/json": true,
	"application/zip": true, "application/gzip": true, "application/x-tar": true,
	"audio/mpeg": true, "audio/ogg": true, "audio/wav": true, "audio/mp4": true,
	"video/mp4": true, "video/webm": true, "video/ogg": true,
}

// safeContentType picks the stored Content-Type from the extension (falling back to sniffing the bytes). It
// must be on the passive allowlist, and the bytes must not sniff as something else active, or it becomes
// application/octet-stream.
func safeContentType(ext string, data []byte) string {
	base := func(t string) string { t, _, _ = strings.Cut(t, ";"); return strings.ToLower(strings.TrimSpace(t)) }
	sniffed := base(http.DetectContentType(data))
	ct := ""
	if ext != "" {
		ct = base(mime.TypeByExtension("." + ext))
	}
	if ct == "" {
		ct = sniffed
	}
	if !passiveTypes[ct] {
		return "application/octet-stream"
	}
	// text under a benign name that is really markup (the sniffer only reports html for a document it recognises)
	if sniffed == "text/html" || strings.Contains(sniffed, "xml") {
		return "application/octet-stream"
	}
	return ct
}

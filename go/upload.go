package laneshift

import (
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path"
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
}

// ErrTooLarge is returned when the uploaded file exceeds Upload.MaxSize.
var ErrTooLarge = errors.New("laneshift: uploaded file too large")

// FromMultipart stores the file in form field `field` and returns its stored path (dir/hash.ext).
// A request with no such file is http.ErrMissingFile.
func (u Upload) FromMultipart(ctx context.Context, r *http.Request, field string) (string, error) {
	mem := u.MaxMemory
	if mem <= 0 {
		mem = 32 << 20
	}
	if err := r.ParseMultipartForm(mem); err != nil {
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
	ext := strings.TrimPrefix(path.Ext(h.Filename), ".")
	ct := h.Header.Get("Content-Type")
	if ext == "" && ct != "" { // Laravel guesses the extension from the mime type
		if exts, _ := mime.ExtensionsByType(ct); len(exts) > 0 {
			ext = strings.TrimPrefix(exts[0], ".")
		}
	}
	stored := path.Join(u.Dir, hashName(strings.ToLower(ext)))
	if err := u.Disk.Put(ctx, stored, data, &PutOptions{ContentType: ct}); err != nil {
		return "", err
	}
	n, _ := NormalizePath(stored)
	return n, nil
}

package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// extensionByMIME maps a validated MIME type to the extension to store under.
// The client's own extension is never trusted: it is trivially spoofed, and
// content sniffing has already established what the file really is.
var extensionByMIME = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/avif": ".avif",
	"image/gif":  ".gif",
}

// Local stores files on the filesystem under a single root directory.
type Local struct {
	root string
	// publicPrefix is the URL path the root is served under, e.g. "/uploads".
	publicPrefix string
	// baseURL, when set, makes URL return absolute addresses.
	baseURL string
}

// NewLocal prepares the storage root, creating it if necessary.
func NewLocal(root, publicPrefix, baseURL string) (*Local, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve storage root: %w", err)
	}

	if err := os.MkdirAll(absRoot, 0o755); err != nil {
		return nil, fmt.Errorf("create storage root: %w", err)
	}

	return &Local{
		root:         absRoot,
		publicPrefix: "/" + strings.Trim(publicPrefix, "/"),
		baseURL:      strings.TrimRight(baseURL, "/"),
	}, nil
}

// Save writes the content under a generated name and returns its metadata.
//
// The stored name is a UUID plus an extension derived from the MIME type, so
// uploads never collide, never overwrite one another, and never carry an
// attacker-chosen name onto the disk.
func (l *Local) Save(ctx context.Context, req SaveRequest) (SavedFile, error) {
	folder := sanitiseSegment(req.Folder)
	if folder == "" {
		return SavedFile{}, errors.New("storage: folder is required")
	}

	extension, ok := extensionByMIME[req.MIMEType]
	if !ok {
		return SavedFile{}, fmt.Errorf("storage: unsupported mime type %q", req.MIMEType)
	}

	// Date subdirectories keep any single directory from accumulating tens of
	// thousands of entries, which slows down listing on most filesystems.
	now := time.Now().UTC()
	relativeDir := path.Join(folder, now.Format("2006"), now.Format("01"))
	relativePath := path.Join(relativeDir, uuid.NewString()+extension)

	absoluteDir := filepath.Join(l.root, filepath.FromSlash(relativeDir))
	if err := os.MkdirAll(absoluteDir, 0o755); err != nil {
		return SavedFile{}, fmt.Errorf("create upload directory: %w", err)
	}

	absolutePath := filepath.Join(l.root, filepath.FromSlash(relativePath))

	// O_EXCL turns a UUID collision into an error rather than silent data
	// loss. Writing through a temporary file is unnecessary because the name
	// is new every time, so a partial file is never visible under a name
	// anything else refers to.
	file, err := os.OpenFile(absolutePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return SavedFile{}, fmt.Errorf("create upload file: %w", err)
	}

	written, copyErr := io.Copy(file, req.Content)
	closeErr := file.Close()

	if copyErr != nil {
		// Leaving a truncated file behind would strand bytes nothing points to.
		_ = os.Remove(absolutePath)
		return SavedFile{}, fmt.Errorf("write upload file: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(absolutePath)
		return SavedFile{}, fmt.Errorf("close upload file: %w", closeErr)
	}

	return SavedFile{
		Path:         relativePath,
		OriginalName: req.OriginalName,
		MIMEType:     req.MIMEType,
		Size:         written,
	}, nil
}

// Delete removes a stored file, treating an already-absent file as success.
func (l *Local) Delete(_ context.Context, storedPath string) error {
	absolutePath, err := l.resolve(storedPath)
	if err != nil {
		return err
	}

	if err := os.Remove(absolutePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete upload file: %w", err)
	}
	return nil
}

// URL returns the public address of a stored path, absolute when a base URL
// is configured and root-relative otherwise.
func (l *Local) URL(storedPath string) string {
	if storedPath == "" {
		return ""
	}
	return l.baseURL + l.publicPrefix + "/" + strings.TrimPrefix(storedPath, "/")
}

// Root exposes the storage directory so the API can serve it as static files.
func (l *Local) Root() string { return l.root }

// resolve turns a stored path into an absolute one, refusing anything that
// would land outside the root. Paths come from the database rather than
// directly from users, but a traversal check here means a single bad row can
// never turn into an arbitrary file delete.
func (l *Local) resolve(storedPath string) (string, error) {
	cleaned := path.Clean("/" + strings.ReplaceAll(storedPath, "\\", "/"))
	absolutePath := filepath.Join(l.root, filepath.FromSlash(cleaned))

	if absolutePath != l.root && !strings.HasPrefix(absolutePath, l.root+string(os.PathSeparator)) {
		return "", fmt.Errorf("storage: path %q escapes the storage root", storedPath)
	}
	return absolutePath, nil
}

// sanitiseSegment reduces a folder name to lowercase letters, digits, hyphen
// and underscore, which removes separators and dot segments by construction.
func sanitiseSegment(segment string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(segment)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

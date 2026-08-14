// Package storage abstracts where uploaded files live. Business code depends
// only on the Storage interface, so replacing local disk with an object store
// later is a wiring change in main and nothing else.
//
// The interface stores bytes and nothing more. Deciding which files are
// acceptable is the upload feature's job, because the rules come from
// configuration rather than from the storage backend.
package storage

import (
	"context"
	"io"
)

// SaveRequest describes one file to persist.
type SaveRequest struct {
	// Folder is the logical bucket ("products", "hero", ...). The backend
	// is free to add its own structure underneath.
	Folder string
	// OriginalName is kept for display only. It never influences the stored
	// path, so a hostile filename cannot escape the storage root.
	OriginalName string
	// MIMEType must already be validated by the caller; the backend uses it
	// to pick a trustworthy file extension.
	MIMEType string
	Content  io.Reader
}

// SavedFile is the metadata to record in the database after a successful save.
type SavedFile struct {
	// Path is provider-relative and stable, e.g. "products/2026/08/<uuid>.webp".
	// Storing it without a host or scheme means a CDN or bucket change does
	// not invalidate a single row.
	Path         string
	OriginalName string
	MIMEType     string
	Size         int64
}

type Storage interface {
	// Save persists the content and returns its metadata.
	Save(ctx context.Context, req SaveRequest) (SavedFile, error)

	// Delete removes a file. Deleting something already gone is not an
	// error: cleanup paths must stay idempotent.
	Delete(ctx context.Context, path string) error

	// URL builds the publicly reachable address for a stored path.
	URL(path string) string
}

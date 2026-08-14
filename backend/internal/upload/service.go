package upload

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/pagination"
	"github.com/Madoha/gulder.kz/backend/internal/common/storage"
)

// allowedFolders mirrors the CHECK constraint on uploads.folder. Validating
// here turns a bad value into a field error rather than a 500 from the
// database, and keeps a caller from inventing directories on disk.
var allowedFolders = []string{"products", "categories", "hero", "avatars", "flowers", "wrappings"}

// sniffLength is what http.DetectContentType inspects.
const sniffLength = 512

// allowedExtensions is a second, independent check. Content sniffing decides
// what the file really is; this refuses names that would be dangerous to
// serve even if the bytes look like an image — a defence-in-depth measure
// against a misconfigured static handler.
var allowedExtensions = []string{".jpg", ".jpeg", ".png", ".webp", ".avif", ".gif"}

type Repository interface {
	CreateUpload(ctx context.Context, arg db.CreateUploadParams) (db.Upload, error)
	GetUploadByID(ctx context.Context, id uuid.UUID) (db.Upload, error)
	ListUploads(ctx context.Context, arg db.ListUploadsParams) ([]db.ListUploadsRow, error)
	DeleteUpload(ctx context.Context, id uuid.UUID) (int64, error)
}

type Response struct {
	ID           uuid.UUID `json:"id"`
	Path         string    `json:"path"`
	URL          string    `json:"url"`
	OriginalName string    `json:"original_name"`
	MIMEType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	Folder       string    `json:"folder"`
	CreatedAt    time.Time `json:"created_at"`
}

type Service struct {
	repo    Repository
	storage storage.Storage
	cfg     config.Storage
}

func NewService(repo Repository, store storage.Storage, cfg config.Storage) *Service {
	return &Service{repo: repo, storage: store, cfg: cfg}
}

// Save validates and stores one uploaded file.
//
// Validation order matters: size is checked before anything is read, then the
// real content type is sniffed from the bytes. The browser-supplied
// Content-Type and filename are never trusted — both are attacker-controlled.
func (s *Service) Save(
	ctx context.Context, file multipart.File, header *multipart.FileHeader, folder string, uploadedBy *uuid.UUID,
) (Response, error) {
	if !slices.Contains(allowedFolders, folder) {
		return Response{}, apperr.ValidationFields("invalid folder", map[string]string{
			"folder": "must be one of: " + strings.Join(allowedFolders, ", "),
		})
	}

	if header.Size <= 0 {
		return Response{}, apperr.Validation("the uploaded file is empty")
	}
	if header.Size > s.cfg.MaxFileSize {
		return Response{}, apperr.TooLarge(fmt.Sprintf(
			"file is larger than the %d MB limit", s.cfg.MaxFileSize/(1024*1024)))
	}

	extension := strings.ToLower(filepath.Ext(header.Filename))
	if !slices.Contains(allowedExtensions, extension) {
		return Response{}, apperr.ValidationFields("unsupported file type", map[string]string{
			"file": "must be one of: " + strings.Join(allowedExtensions, ", "),
		})
	}

	mimeType, err := sniffMIME(file)
	if err != nil {
		return Response{}, apperr.Internal(fmt.Errorf("read upload: %w", err))
	}

	if !slices.Contains(s.cfg.AllowedMIME, mimeType) {
		// The declared extension and the actual bytes disagree, or the type
		// simply is not allowed. Either way the file is refused.
		return Response{}, apperr.Unsupported(fmt.Sprintf(
			"file content is %s, which is not an allowed image type", mimeType))
	}

	saved, err := s.storage.Save(ctx, storage.SaveRequest{
		Folder:       folder,
		OriginalName: header.Filename,
		MIMEType:     mimeType,
		Content:      file,
	})
	if err != nil {
		return Response{}, apperr.Internal(fmt.Errorf("store upload: %w", err))
	}

	row, err := s.repo.CreateUpload(ctx, db.CreateUploadParams{
		Path:         saved.Path,
		OriginalName: truncate(header.Filename, 255),
		MimeType:     mimeType,
		SizeBytes:    saved.Size,
		Folder:       folder,
		UploadedBy:   uploadedBy,
	})
	if err != nil {
		// The bytes are on disk but unreferenced; removing them keeps the
		// storage directory consistent with the database.
		_ = s.storage.Delete(ctx, saved.Path)
		return Response{}, apperr.Internal(fmt.Errorf("record upload: %w", err))
	}

	return s.toResponse(row), nil
}

func (s *Service) List(
	ctx context.Context, folder *string, page pagination.Params,
) ([]Response, pagination.Meta, error) {
	if folder != nil && !slices.Contains(allowedFolders, *folder) {
		return nil, pagination.Meta{}, apperr.ValidationFields("invalid folder", map[string]string{
			"folder": "must be one of: " + strings.Join(allowedFolders, ", "),
		})
	}

	rows, err := s.repo.ListUploads(ctx, db.ListUploadsParams{
		Folder: folder,
		Lim:    page.Limit(),
		Off:    page.Offset(),
	})
	if err != nil {
		return nil, pagination.Meta{}, apperr.Internal(fmt.Errorf("list uploads: %w", err))
	}

	items := make([]Response, 0, len(rows))
	for _, row := range rows {
		items = append(items, Response{
			ID:           row.ID,
			Path:         row.Path,
			URL:          s.storage.URL(row.Path),
			OriginalName: row.OriginalName,
			MIMEType:     row.MimeType,
			SizeBytes:    row.SizeBytes,
			Folder:       row.Folder,
			CreatedAt:    row.CreatedAt,
		})
	}

	total := int64(0)
	if len(rows) > 0 {
		total = rows[0].TotalCount
	}
	return items, pagination.NewMeta(page, total), nil
}

// Delete removes the record and then the file.
//
// The row goes first so that a failed file delete leaves an orphaned file
// rather than a database row pointing at nothing.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	row, err := s.repo.GetUploadByID(ctx, id)
	if err != nil {
		if database.IsNoRows(err) {
			return apperr.NotFound("upload")
		}
		return apperr.Internal(fmt.Errorf("get upload: %w", err))
	}

	if _, err := s.repo.DeleteUpload(ctx, id); err != nil {
		return apperr.Internal(fmt.Errorf("delete upload: %w", err))
	}

	if err := s.storage.Delete(ctx, row.Path); err != nil {
		return apperr.Internal(fmt.Errorf("delete upload file: %w", err))
	}
	return nil
}

func (s *Service) toResponse(row db.Upload) Response {
	return Response{
		ID:           row.ID,
		Path:         row.Path,
		URL:          s.storage.URL(row.Path),
		OriginalName: row.OriginalName,
		MIMEType:     row.MimeType,
		SizeBytes:    row.SizeBytes,
		Folder:       row.Folder,
		CreatedAt:    row.CreatedAt,
	}
}

// sniffMIME determines the real content type and rewinds the reader so the
// storage layer still receives the whole file.
func sniffMIME(file multipart.File) (string, error) {
	header := make([]byte, sniffLength)

	read, err := file.Read(header)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	// DetectContentType appends a charset for some types; only the media
	// type is compared against the allow-list.
	detected := http.DetectContentType(header[:read])
	return strings.TrimSpace(strings.SplitN(detected, ";", 2)[0]), nil
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit]
}

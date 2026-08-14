package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestStorage(t *testing.T) *Local {
	t.Helper()

	local, err := NewLocal(t.TempDir(), "/uploads", "https://cdn.example.kz")
	if err != nil {
		t.Fatalf("NewLocal: %v", err)
	}
	return local
}

func TestSaveWritesFileAndReturnsMetadata(t *testing.T) {
	local := newTestStorage(t)
	content := "pretend this is a jpeg"

	saved, err := local.Save(context.Background(), SaveRequest{
		Folder:       "products",
		OriginalName: "bouquet.jpg",
		MIMEType:     "image/jpeg",
		Content:      strings.NewReader(content),
	})
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	if saved.Size != int64(len(content)) {
		t.Errorf("size = %d, want %d", saved.Size, len(content))
	}
	if !strings.HasPrefix(saved.Path, "products/") {
		t.Errorf("path %q does not start with the folder", saved.Path)
	}
	// The extension must come from the validated MIME type, not the filename.
	if !strings.HasSuffix(saved.Path, ".jpg") {
		t.Errorf("path %q does not carry a .jpg extension", saved.Path)
	}

	onDisk := filepath.Join(local.Root(), filepath.FromSlash(saved.Path))
	written, err := os.ReadFile(onDisk)
	if err != nil {
		t.Fatalf("reading the saved file: %v", err)
	}
	if string(written) != content {
		t.Errorf("file content = %q, want %q", written, content)
	}
}

// A client-supplied filename must never reach the filesystem: the stored name
// is generated, so ../ sequences and shell characters are inert by design.
func TestSaveIgnoresHostileFilenames(t *testing.T) {
	local := newTestStorage(t)

	for _, name := range []string{
		"../../../../etc/passwd",
		"..\\..\\windows\\system32\\config",
		"shell.php.jpg",
		"'; DROP TABLE products;--.png",
	} {
		saved, err := local.Save(context.Background(), SaveRequest{
			Folder:       "products",
			OriginalName: name,
			MIMEType:     "image/png",
			Content:      strings.NewReader("x"),
		})
		if err != nil {
			t.Fatalf("Save(%q): %v", name, err)
		}

		if strings.Contains(saved.Path, "..") {
			t.Errorf("stored path %q contains a traversal sequence", saved.Path)
		}
		if !strings.HasSuffix(saved.Path, ".png") {
			t.Errorf("stored path %q does not use the MIME-derived extension", saved.Path)
		}

		// The original name is kept as metadata only.
		if saved.OriginalName != name {
			t.Errorf("original name = %q, want %q", saved.OriginalName, name)
		}
	}
}

func TestSaveRejectsUnsupportedMIME(t *testing.T) {
	local := newTestStorage(t)

	_, err := local.Save(context.Background(), SaveRequest{
		Folder:       "products",
		OriginalName: "script.svg",
		MIMEType:     "image/svg+xml",
		Content:      strings.NewReader("<svg/>"),
	})
	if err == nil {
		t.Fatal("a MIME type with no known extension was accepted")
	}
}

func TestSaveRejectsEmptyFolder(t *testing.T) {
	local := newTestStorage(t)

	// A folder that sanitises to nothing would place the file at the storage
	// root, outside any bucket the application knows about.
	for _, folder := range []string{"", "  ", "../", "..."} {
		if _, err := local.Save(context.Background(), SaveRequest{
			Folder:       folder,
			OriginalName: "a.png",
			MIMEType:     "image/png",
			Content:      strings.NewReader("x"),
		}); err == nil {
			t.Errorf("folder %q was accepted", folder)
		}
	}
}

func TestSaveGeneratesUniquePaths(t *testing.T) {
	local := newTestStorage(t)

	seen := make(map[string]bool)
	for range 25 {
		saved, err := local.Save(context.Background(), SaveRequest{
			Folder:       "banners",
			OriginalName: "same-name.webp",
			MIMEType:     "image/webp",
			Content:      strings.NewReader("x"),
		})
		if err != nil {
			t.Fatalf("Save: %v", err)
		}
		if seen[saved.Path] {
			t.Fatalf("path %q was generated twice; an upload would overwrite another", saved.Path)
		}
		seen[saved.Path] = true
	}
}

func TestDeleteIsIdempotent(t *testing.T) {
	local := newTestStorage(t)

	saved, err := local.Save(context.Background(), SaveRequest{
		Folder:       "products",
		OriginalName: "a.png",
		MIMEType:     "image/png",
		Content:      strings.NewReader("x"),
	})
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	if err := local.Delete(context.Background(), saved.Path); err != nil {
		t.Fatalf("first Delete: %v", err)
	}
	// Cleanup paths retry, so deleting something already gone must succeed.
	if err := local.Delete(context.Background(), saved.Path); err != nil {
		t.Errorf("second Delete: %v", err)
	}
}

// Paths come from the database rather than from users, but a single bad row
// must not turn into an arbitrary file delete.
func TestDeleteRefusesPathsOutsideRoot(t *testing.T) {
	local := newTestStorage(t)

	outside := filepath.Join(filepath.Dir(local.Root()), "victim.txt")
	if err := os.WriteFile(outside, []byte("do not delete"), 0o644); err != nil {
		t.Fatalf("writing the sentinel file: %v", err)
	}

	// path.Clean collapses these to inside the root, so Delete must simply
	// find nothing rather than escape.
	for _, hostile := range []string{
		"../victim.txt",
		"../../victim.txt",
		"products/../../victim.txt",
		"..\\victim.txt",
	} {
		if err := local.Delete(context.Background(), hostile); err != nil {
			t.Errorf("Delete(%q) returned %v; it should be a no-op", hostile, err)
		}
	}

	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("a file outside the storage root was deleted: %v", err)
	}
}

func TestURL(t *testing.T) {
	local := newTestStorage(t)

	if got := local.URL("products/2026/08/abc.webp"); got != "https://cdn.example.kz/uploads/products/2026/08/abc.webp" {
		t.Errorf("URL = %q", got)
	}
	// An empty path must not produce a link to the uploads root.
	if got := local.URL(""); got != "" {
		t.Errorf("URL(\"\") = %q, want empty", got)
	}
}

func TestSanitiseSegment(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"products", "products"},
		{"Products", "products"},
		{"  banners  ", "banners"},
		{"../etc", "etc"},
		{"a/b", "ab"},
		{"..", ""},
		{"", ""},
	} {
		if got := sanitiseSegment(tc.in); got != tc.want {
			t.Errorf("sanitiseSegment(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

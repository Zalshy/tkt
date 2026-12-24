package docs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// helpers

func makeTempDocsDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	dir := DocsDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("makeTempDocsDir: %v", err)
	}
	return root
}

func writeDoc(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writeDoc: %v", err)
	}
	return path
}

// TestNextDocID_Empty verifies that an empty docs dir returns "001".
func TestNextDocID_Empty(t *testing.T) {
	root := makeTempDocsDir(t)
	got, err := NextDocID(root)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "001" {
		t.Errorf("want %q, got %q", "001", got)
	}
}

// TestNextDocID_Gap verifies that gaps are ignored and max+1 is returned.
func TestNextDocID_Gap(t *testing.T) {
	root := makeTempDocsDir(t)
	dir := DocsDir(root)
	writeDoc(t, dir, "001-foo.md", "")
	writeDoc(t, dir, "003-bar.md", "")
	got, err := NextDocID(root)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "004" {
		t.Errorf("want %q, got %q", "004", got)
	}
}

// TestNextDocID_NonMatchingIgnored verifies that non-NNN files don't affect the counter.
func TestNextDocID_NonMatchingIgnored(t *testing.T) {
	root := makeTempDocsDir(t)
	dir := DocsDir(root)
	writeDoc(t, dir, "readme.txt", "")
	got, err := NextDocID(root)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "001" {
		t.Errorf("want %q, got %q", "001", got)
	}
}

// Titles of documents as v0.6.0 and earlier left them, and of new ones.
func TestParseDocMeta_Title(t *testing.T) {
	cases := []struct{ content, want string }{
		{"# 007 — Old header\n\n**Type:** analysis\n**Date:** 2026-04-05\n**By:** architect\n\n---\n\nbody\n", "Old header"},
		{"# 007 — \n\n**Type:** analysis\n", "login design"},
		{"# Own heading\n\nbody", "Own heading"},
		{"\n\r\n# After blank lines\r\n", "After blank lines"},
		{"plain body\n# not the title\n", "login design"},
		{"## Section\n", "login design"},
		{"# 404 — Not found\n", "404 — Not found"},
		{"# Größe: a \"quoted\" title #2\n", `Größe: a "quoted" title #2`},
	}
	root := makeTempDocsDir(t)
	for _, tc := range cases {
		meta, err := ParseDocMeta(writeDoc(t, DocsDir(root), "007-login-design.md", tc.content))
		if err != nil || meta.ID != 7 || meta.Title != tc.want {
			t.Errorf("%q: got %+v, %v; want title %q", tc.content, meta, err, tc.want)
		}
	}
}

func TestFileName(t *testing.T) {
	cases := []struct{ title, want string }{
		{"Login design", "001-login-design.md"},
		{"  --What's new (v2)?  ", "001-what-s-new-v2.md"},
		{"日本語", "001-doc.md"},
		{strings.Repeat("a", 49) + " bcd", "001-" + strings.Repeat("a", 49) + ".md"},
		{strings.Repeat("a", 60), "001-" + strings.Repeat("a", 50) + ".md"},
	}
	for _, tc := range cases {
		if got := FileName("001", tc.title); got != tc.want {
			t.Errorf("FileName(%q) = %q, want %q", tc.title, got, tc.want)
		}
	}
}

func TestUpdate(t *testing.T) {
	const old = "# 001 — Old\n\n**Type:** plan\n**Date:** 2026-04-05\n**By:** architect\n\n---\n\ntext\n"
	cases := []struct{ name, old, title, body, want string }{
		{"body", old, "", "new", "# Old\n\nnew\n"},
		{"body with the same heading", old, "", "# Old\n\nnew\n", "# Old\n\nnew\n"},
		{"body with another heading", old, "", "# Part\nnew", "# Old\n\n# Part\nnew\n"},
		{"body and title", old, "New", "new", "# New\n\nnew\n"},
		{"body keeps indentation", "plain", "", "\n    code\n\n", "# x\n\n    code\n"},
		{"title", old, "New", "", "# New" + strings.TrimPrefix(old, "# 001 — Old")},
		{"title without heading", "plain\r\n# later\n", "New", "", "# New\n\nplain\r\n# later\n"},
		{"title keeps line endings", "\n# Old\r\ntext\r\n", "New", "", "\n# New\r\ntext\r\n"},
	}
	root := makeTempDocsDir(t)
	for _, tc := range cases {
		path := writeDoc(t, DocsDir(root), "001-x.md", tc.old)
		if err := Update(path, tc.title, tc.body); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got, _ := os.ReadFile(path); string(got) != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestResolveDoc_ByID verifies resolution by numeric ID.
func TestResolveDoc_ByID(t *testing.T) {
	root := makeTempDocsDir(t)
	dir := DocsDir(root)
	writeDoc(t, dir, "001-alpha.md", "")
	writeDoc(t, dir, "002-beta.md", "")

	path, err := ResolveDoc(root, "2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filepath.Base(path) != "002-beta.md" {
		t.Errorf("want 002-beta.md, got %s", filepath.Base(path))
	}
}

// TestResolveDoc_BySlug verifies resolution by full slug.
func TestResolveDoc_BySlug(t *testing.T) {
	root := makeTempDocsDir(t)
	dir := DocsDir(root)
	writeDoc(t, dir, "001-alpha.md", "")
	writeDoc(t, dir, "002-beta.md", "")

	path, err := ResolveDoc(root, "alpha")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filepath.Base(path) != "001-alpha.md" {
		t.Errorf("want 001-alpha.md, got %s", filepath.Base(path))
	}
}

// TestResolveDoc_Ambiguous verifies an error is returned when multiple files match.
func TestResolveDoc_Ambiguous(t *testing.T) {
	root := makeTempDocsDir(t)
	dir := DocsDir(root)
	writeDoc(t, dir, "001-foo-bar.md", "")
	writeDoc(t, dir, "002-foo-baz.md", "")

	_, err := ResolveDoc(root, "foo")
	if err == nil {
		t.Fatal("expected ambiguous error, got nil")
	}
	if !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("expected 'ambiguous' in error, got: %v", err)
	}
}

// TestResolveDoc_NotFound verifies an error is returned when nothing matches.
func TestResolveDoc_NotFound(t *testing.T) {
	root := makeTempDocsDir(t)
	dir := DocsDir(root)
	writeDoc(t, dir, "001-alpha.md", "")

	_, err := ResolveDoc(root, "zzz")
	if err == nil {
		t.Fatal("expected not-found error, got nil")
	}
	if !strings.Contains(err.Error(), "no doc found") {
		t.Errorf("expected 'no doc found' in error, got: %v", err)
	}
}

// A number that no document has is tried as a part of a name.
func TestResolveDoc_NumberFirst(t *testing.T) {
	root := makeTempDocsDir(t)
	writeDoc(t, DocsDir(root), "001-plan-2026.md", "")
	writeDoc(t, DocsDir(root), "002-v1.md", "")
	for query, want := range map[string]string{"1": "001-plan-2026.md", "2026": "001-plan-2026.md"} {
		path, err := ResolveDoc(root, query)
		if err != nil || filepath.Base(path) != want {
			t.Errorf("ResolveDoc(%q) = %q, %v; want %s", query, path, err, want)
		}
	}
}

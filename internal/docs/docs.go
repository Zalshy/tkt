package docs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// DocsDir returns the path to the active docs directory.
func DocsDir(root string) string { return filepath.Join(root, ".tkt", "docs") }

// DocsArchivedDir returns the path to the archived docs directory.
func DocsArchivedDir(root string) string { return filepath.Join(root, ".tkt", "docs", "archived") }

var numPrefixRe = regexp.MustCompile(`^(\d+)-`)
var oldNumberRe = regexp.MustCompile(`^(\d+)\s*—\s*`)
var nameSepRe = regexp.MustCompile(`[^a-z0-9]+`)

// NextDocID scans DocsDir(root) for *.md files (non-recursive) and returns the
// next available NNN string, e.g. "001", "004". Empty or no matching files
// returns "001".
func NextDocID(root string) (string, error) {
	entries, err := os.ReadDir(DocsDir(root))
	if err != nil {
		if os.IsNotExist(err) {
			return "001", nil
		}
		return "", fmt.Errorf("NextDocID: read dir: %w", err)
	}

	max := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".md") {
			continue
		}
		m := numPrefixRe.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		if n > max {
			max = n
		}
	}
	archivedEntries, err := os.ReadDir(DocsArchivedDir(root))
	if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("NextDocID: read archived dir: %w", err)
	}
	for _, e := range archivedEntries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".md") {
			continue
		}
		m := numPrefixRe.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		if n > max {
			max = n
		}
	}
	return fmt.Sprintf("%03d", max+1), nil
}

// DocMeta is a document as `doc list` shows it.
type DocMeta struct {
	ID    int
	Title string
}

// ParseDocMeta returns the number and title of the document at path.
func ParseDocMeta(path string) (DocMeta, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return DocMeta{}, fmt.Errorf("ParseDocMeta: %w", err)
	}
	name := filepath.Base(path)
	var id int
	if m := numPrefixRe.FindStringSubmatch(name); m != nil {
		id, _ = strconv.Atoi(m[1])
	}
	return DocMeta{ID: id, Title: titleOf(string(content), name)}, nil
}

// CleanTitle trims a title and refuses one that is empty or longer than a line.
func CleanTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || strings.ContainsAny(title, "\r\n") {
		return "", errors.New("the title must be one non-empty line")
	}
	return title, nil
}

// FileName returns the file name of document number id with the given title.
func FileName(id, title string) string {
	name := strings.Trim(nameSepRe.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(name) > 50 {
		name = strings.TrimRight(name[:50], "-")
	}
	if name == "" {
		name = "doc"
	}
	return id + "-" + name + ".md"
}

// Heading finds the "# " heading on the first non-empty line of content:
// its text and the span of the line without the line break.
func Heading(content string) (text string, start, end int, ok bool) {
	start = len(content) - len(strings.TrimLeft(content, " \t\r\n"))
	line, _, _ := strings.Cut(content[start:], "\n")
	line = strings.TrimSuffix(line, "\r")
	text, ok = strings.CutPrefix(line, "# ")
	return strings.TrimSpace(text), start, start + len(line), ok
}

// titleOf returns the title of the document with this content and file name.
func titleOf(content, name string) string {
	title, _, _, ok := Heading(content)
	if !ok {
		title = ""
	}
	prefix := numPrefixRe.FindStringSubmatch(name)
	// Only the file's own number: "404 — Not found" is a title.
	if m := oldNumberRe.FindStringSubmatch(title); m != nil && prefix != nil && m[1] == prefix[1] {
		title = title[len(m[0]):]
	}
	if title != "" {
		return title
	}
	name = strings.TrimSuffix(numPrefixRe.ReplaceAllString(name, ""), ".md")
	return strings.ReplaceAll(name, "-", " ")
}

// Compose returns the file content of a document with this title and body.
func Compose(title, body string) string {
	body = strings.TrimRight(strings.TrimLeft(body, "\r\n"), " \t\r\n") + "\n"
	first, _, _ := strings.Cut(body, "\n")
	if strings.TrimRight(first, " \t\r") == "# "+title {
		return body
	}
	return "# " + title + "\n\n" + body
}

// ResolveDoc finds the active or archived document matching query: its number,
// or else a part of its file name. Errors on zero or multiple matches.
func ResolveDoc(root, query string) (string, error) {
	queryN, err := strconv.Atoi(query)
	isID := err == nil

	var byNumber, byName []string
	for _, dir := range []string{DocsDir(root), DocsArchivedDir(root)} {
		entries, err := os.ReadDir(dir)
		if err != nil && !os.IsNotExist(err) {
			return "", fmt.Errorf("ResolveDoc: read dir: %w", err)
		}
		for _, e := range entries {
			name := e.Name()
			m := numPrefixRe.FindStringSubmatch(name)
			if e.IsDir() || !strings.HasSuffix(name, ".md") || m == nil {
				continue
			}
			if n, err := strconv.Atoi(m[1]); isID && err == nil && n == queryN {
				byNumber = append(byNumber, filepath.Join(dir, name))
			}
			if strings.Contains(strings.TrimSuffix(name[len(m[0]):], ".md"), query) {
				byName = append(byName, filepath.Join(dir, name))
			}
		}
	}

	matches := byName
	if len(byNumber) > 0 {
		matches = byNumber
	}
	sort.Strings(matches)

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("no doc found matching %q", query)
	case 1:
		return matches[0], nil
	default:
		names := make([]string, len(matches))
		for i, p := range matches {
			names[i] = filepath.Base(p)
		}
		return "", fmt.Errorf("ambiguous: %q matches %s", query, strings.Join(names, ", "))
	}
}

// Update atomically rewrites the document at path. An empty title keeps the old
// one; an empty body changes only the heading and needs a title.
func Update(path, title, body string) error {
	old, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("Update: %w", err)
	}
	text := string(old)
	if title == "" {
		title = titleOf(text, filepath.Base(path))
	}
	if body != "" {
		text = Compose(title, body)
	} else if _, start, end, ok := Heading(text); ok {
		text = text[:start] + "# " + title + text[end:]
	} else {
		text = "# " + title + "\n\n" + text
	}

	// CreateTemp gives mode 0600; the name has no .md suffix, so listings skip it.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".update-*")
	if err != nil {
		return fmt.Errorf("Update: %w", err)
	}
	defer os.Remove(tmp.Name())

	_, err = tmp.WriteString(text)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return fmt.Errorf("Update: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("Update: %w", err)
	}
	return nil
}

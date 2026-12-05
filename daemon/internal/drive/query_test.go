package drive

import (
	"strings"
	"testing"
)

func TestEscapeDriveQueryLiteral(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "notes.txt", "notes.txt"},
		{"single quote", "O'Brien.txt", `O\'Brien.txt`},
		{"backslash", `back\slash.txt`, `back\\slash.txt`},
		{"quote and backslash", `a'b\c.txt`, `a\'b\\c.txt`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := escapeDriveQueryLiteral(tc.in); got != tc.want {
				t.Fatalf("escapeDriveQueryLiteral(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestNameInFolderQueryEscapesFileName(t *testing.T) {
	query := nameInFolderQuery("O'Brien\\notes.txt", "parent-id")
	if !strings.Contains(query, `name='O\'Brien\\notes.txt'`) {
		t.Fatalf("file name was not escaped in query: %s", query)
	}
	if !strings.Contains(query, `'parent-id' in parents`) {
		t.Fatalf("parent id missing from query: %s", query)
	}
}

func TestFolderQueryEscapesFolderName(t *testing.T) {
	query := folderQuery("Bryan's notes", "parent-id")
	if !strings.Contains(query, `name='Bryan\'s notes'`) {
		t.Fatalf("folder name was not escaped in query: %s", query)
	}
}

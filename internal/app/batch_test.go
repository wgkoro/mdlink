package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBatchMatchesSingleQueries(t *testing.T) {
	dir := fixture(t, map[string]string{
		"A.md": "[[B]] [[B#Absent]] [[Missing]] [[Missing]]", "B.md": "# Here\n",
		"C.md": "[[A]] [[B]] [[Other]]", "Empty.md": "",
	})
	if err := os.Symlink("missing", filepath.Join(dir, "alias")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MDLINK_FOLLOW_SYMLINKS", "")
	runJSON := func(command string, code int, args ...string) []byte {
		t.Helper()
		var out, stderr bytes.Buffer
		args = append([]string{command, "--root", dir, "--format", "json"}, args...)
		if got := Run(args, &out, &stderr); got != code || stderr.Len() != 0 {
			t.Fatalf("%v: %d/%s", args, got, &stderr)
		}
		return out.Bytes()
	}
	raw := runJSON("batch", 3, "--strict", "--check-fragments", "Empty.md", "B.md", "A.md", "A.md")
	var got struct {
		Version       int `json:"schema_version"`
		Command, Root string
		Queries       []json.RawMessage
	}
	if json.Unmarshal(raw, &got) != nil || got.Version != 1 || got.Command != "batch" || got.Root != "." || len(got.Queries) != 7 {
		t.Fatal(string(raw))
	}
	var want [][]byte
	for _, name := range []string{"A.md", "B.md", "Empty.md"} {
		want = append(want, runJSON("outgoing", 0, name), runJSON("backlinks", 0, name))
	}
	want = append(want, runJSON("unresolved", 0, "--check-fragments", "--source", "A.md", "--source", "B.md", "--source", "Empty.md"))
	for i, query := range got.Queries {
		if !bytes.Equal(query, bytes.TrimSpace(want[i])) {
			t.Errorf("query %d: %s, want %s", i, query, want[i])
		}
	}
}

func TestBatchArguments(t *testing.T) {
	dir := fixture(t, map[string]string{"A.md": ""})
	t.Setenv("MDLINK_FOLLOW_SYMLINKS", "")
	base := []string{"batch", "--root", dir}
	for _, args := range [][]string{nil, {"A"}, {"../A.md"}, {"A.md", "Missing.md"}, {"--format", "text", "A.md"}, {"--source", "A.md"}} {
		checkRun(t, append(base, args...), 2, "", true)
	}
	var out, stderr bytes.Buffer
	if code := Run([]string{"batch", "--help"}, &out, &stderr); code != 0 || !strings.Contains(out.String(), "PATH...") || stderr.Len() != 0 {
		t.Fatal(code, &out, &stderr)
	}
	out.Reset()
	if code := Run(append(base, "--strict", "A.md"), &out, &stderr); code != 0 || !json.Valid(out.Bytes()) || stderr.Len() != 0 {
		t.Fatal(code, &out, &stderr)
	}
	if code := Run(append(base, "A.md"), failingWriter{}, &stderr); code != 1 || stderr.Len() == 0 {
		t.Fatal(code, &stderr)
	}
}

func TestBatchStrictAnyQuery(t *testing.T) {
	t.Setenv("MDLINK_FOLLOW_SYMLINKS", "")
	for _, files := range []map[string]string{
		{"A.md": "[[A#Missing]]"},
		{"A.md": "", "Other.md": "[[Missing]]"},
	} {
		args := []string{"batch", "--root", fixture(t, files), "--check-fragments", "A.md"}
		var out, stderr bytes.Buffer
		if code := Run(args, &out, &stderr); code != 0 || !json.Valid(out.Bytes()) || stderr.Len() != 0 {
			t.Fatal(code, &out, &stderr)
		}
		checkRun(t, append([]string{"batch", "--strict"}, args[1:]...), 3, out.String(), false)
	}
}

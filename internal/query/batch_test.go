package query

import (
	"testing"

	"mdlink/internal/diagnostic"
	"mdlink/internal/root"
)

func TestBatchReadsEachSourceOnce(t *testing.T) {
	catalog := backlinkCatalog(t, map[string]string{"A.md": "", "B.md": "", "C.md": "[[A]] [[B]]"})
	for _, count := range []int{1, 2} {
		reads := map[string]int{}
		result, err := batch(catalog, catalog.MarkdownFiles[:count], false, func(file root.File) ([]byte, *diagnostic.Diagnostic) {
			reads[file.LogicalPath]++
			return root.ReadMarkdown(file)
		})
		if err != nil {
			t.Fatal(err)
		}
		for i, file := range catalog.MarkdownFiles {
			if reads[file.LogicalPath] != 1 {
				t.Fatal(reads)
			}
			if i < count && len(result.Targets[file.LogicalPath].Backlinks) != 1 {
				t.Fatal(result)
			}
		}
	}
}

func TestBatchReadFailure(t *testing.T) {
	catalog := backlinkCatalog(t, map[string]string{"A.md": "", "B.md": ""})
	read := func(file root.File) ([]byte, *diagnostic.Diagnostic) {
		if file.LogicalPath == "B.md" {
			return nil, &diagnostic.Diagnostic{Code: "unreadable-file", Source: file.LogicalPath}
		}
		return root.ReadMarkdown(file)
	}
	result, err := batch(catalog, catalog.MarkdownFiles[:1], false, read)
	if err != nil || len(result.BacklinkDiagnostics) != 1 || len(result.UnresolvedDiagnostics) != 0 {
		t.Fatal(result, err)
	}
	if _, err := batch(catalog, catalog.MarkdownFiles, false, read); err == nil {
		t.Fatal("expected fatal error on unreadable selected source")
	}
}

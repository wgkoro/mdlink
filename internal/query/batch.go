package query

import (
	"mdlink/internal/diagnostic"
	"mdlink/internal/root"
)

type TargetResult struct {
	Outgoing, Backlinks []Result
	OutgoingDiagnostics []diagnostic.Diagnostic
}

type BatchResult struct {
	Targets               map[string]*TargetResult
	BacklinkDiagnostics   []diagnostic.Diagnostic
	Unresolved            []UnresolvedResult
	UnresolvedDiagnostics []diagnostic.Diagnostic
}

func Batch(catalog *root.Catalog, sources []*root.File, checkFragments bool) (BatchResult, error) {
	return batch(catalog, sources, checkFragments, root.ReadMarkdown)
}

func batch(catalog *root.Catalog, sources []*root.File, checkFragments bool, read func(root.File) ([]byte, *diagnostic.Diagnostic)) (BatchResult, error) {
	result := BatchResult{Targets: make(map[string]*TargetResult, len(sources))}
	for _, file := range sources {
		result.Targets[file.LogicalPath] = &TargetResult{}
	}
	// Catalog order is also the required backlink source order.
	for _, file := range catalog.MarkdownFiles {
		name := file.LogicalPath
		selected := result.Targets[name]
		links, items, err := outgoing(catalog, *file, selected != nil && checkFragments, read)
		if selected != nil {
			if err != nil {
				return BatchResult{}, err
			}
			selected.Outgoing = links
		}
		for _, link := range links {
			if target := result.Targets[link.Path]; target != nil {
				target.Backlinks = append(target.Backlinks, Result{Path: name, Count: link.Count})
			}
		}
		for _, item := range items {
			if item.Phase != "fragment" {
				result.BacklinkDiagnostics = append(result.BacklinkDiagnostics, item)
				if selected != nil {
					selected.OutgoingDiagnostics = append(selected.OutgoingDiagnostics, item)
				}
				item.Phase = "source"
			}
			if selected != nil {
				result.UnresolvedDiagnostics = append(result.UnresolvedDiagnostics, item)
			}
		}
	}
	result.Unresolved = unresolvedResults(result.UnresolvedDiagnostics)
	return result, nil
}

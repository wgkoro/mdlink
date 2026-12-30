package output

import (
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"

	"mdlink/internal/diagnostic"
	"mdlink/internal/query"
)

type linkResponse struct {
	SchemaVersion int                     `json:"schema_version"`
	Command       string                  `json:"command"`
	Root          string                  `json:"root"`
	Target        string                  `json:"target"`
	Results       []query.Result          `json:"results"`
	Diagnostics   []diagnostic.Diagnostic `json:"diagnostics"`
}

func JSON(stdout io.Writer, command, target string, results []query.Result, diagnostics []diagnostic.Diagnostic) error {
	if err := validatePaths(resultPaths(target, results, diagnostics)); err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(newLinkResponse(command, target, results, sortedDiagnostics(diagnostics)))
}

func newLinkResponse(command, target string, results []query.Result, diagnostics []diagnostic.Diagnostic) linkResponse {
	if results == nil {
		results = []query.Result{}
	}
	return linkResponse{1, command, ".", target, results, diagnostics}
}

func sortedDiagnostics(diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if diagnostics == nil {
		diagnostics = []diagnostic.Diagnostic{}
	}
	sortDiagnostics(diagnostics)
	return diagnostics
}

func validatePaths(paths []string) error {
	for _, name := range paths {
		if !utf8.ValidString(name) {
			return errors.New("JSON path is not valid UTF-8")
		}
	}
	return nil
}

func BatchJSON(stdout io.Writer, batch query.BatchResult, catalog []diagnostic.Diagnostic, sources []string) error {
	backlinks := sortedDiagnostics(append(batch.BacklinkDiagnostics, catalog...))
	if err := validatePaths(resultPaths("", nil, backlinks)); err != nil {
		return err
	}
	queries := make([]any, 0, 2*len(sources)+1)
	for _, name := range sources {
		target := batch.Targets[name]
		for _, results := range [][]query.Result{target.Outgoing, target.Backlinks} {
			if err := validatePaths(resultPaths(name, results, nil)); err != nil {
				return err
			}
		}
		outgoing := sortedDiagnostics(append(target.OutgoingDiagnostics, catalog...))
		queries = append(queries, newLinkResponse("outgoing", name, target.Outgoing, outgoing),
			newLinkResponse("backlinks", name, target.Backlinks, backlinks))
	}
	items := batch.UnresolvedDiagnostics
	for _, item := range catalog {
		item.Phase = "catalog"
		items = append(items, item)
	}
	unresolved, err := newUnresolvedResponse(batch.Unresolved, items, sources)
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(struct {
		SchemaVersion int    `json:"schema_version"`
		Command       string `json:"command"`
		Root          string `json:"root"`
		Queries       []any  `json:"queries"`
	}{1, "batch", ".", append(queries, unresolved)})
}

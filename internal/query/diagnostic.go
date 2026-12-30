package query

import (
	"unicode/utf8"

	"mdlink/internal/diagnostic"
	"mdlink/internal/link"
	"mdlink/internal/markdown"
)

type sourcePosition struct {
	offset, line, column int
}

// The scanner emits links in increasing byte order within a validated UTF-8 source.
func (p *sourcePosition) locate(body []byte, d diagnostic.Diagnostic) diagnostic.Diagnostic {
	for p.offset < *d.Offset {
		r, size := utf8.DecodeRune(body[p.offset:])
		p.offset += size
		if r == '\n' {
			p.line++
			p.column = 0
		} else {
			p.column++
		}
	}
	d.Line, d.Column = p.line+1, p.column+1
	return d
}

func linkDiagnostic(raw markdown.RawLink, result link.Resolution) diagnostic.Diagnostic {
	code := "unresolved-link"
	if result.Status == link.Ambiguous {
		code = "ambiguous-link"
	} else if result.Status == link.Unsafe {
		code = "unsafe-path"
	}
	offset, target := raw.Offset, raw.RawTarget
	item := diagnostic.Diagnostic{Code: code, Source: raw.SourceLogicalPath, Offset: &offset, RawTarget: &target}
	for _, candidate := range result.Candidates {
		item.Candidates = append(item.Candidates, candidate.LogicalPath)
	}
	return item
}

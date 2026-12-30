package diagnostic

type Diagnostic struct {
	RawLink      string   `json:"raw_link,omitempty"`
	Fragment     string   `json:"fragment,omitempty"`
	Target       string   `json:"target,omitempty"`
	Reason       string   `json:"reason,omitempty"`
	TargetSyntax string   `json:"target_syntax,omitempty"`
	TargetLine   int      `json:"target_line,omitempty"`
	Phase        string   `json:"phase,omitempty"`
	Code         string   `json:"code"`
	Source       string   `json:"source"`
	Offset       *int     `json:"offset,omitempty"`
	Line         int      `json:"line,omitempty"`
	Column       int      `json:"column,omitempty"`
	RawTarget    *string  `json:"raw_target,omitempty"`
	Candidates   []string `json:"candidates,omitempty"`
}

package upstream

import "sort"

// Item statuses. Only safe statuses are written by sync.
const (
	StatusSafe      = "safe"
	StatusAdded     = "added"
	StatusRemoved   = "removed"
	StatusModified  = "modified"
	StatusPreserve  = "preserve"
	StatusAdapted   = "adapted"
	StatusConflict  = "conflict"
	StatusBlocked   = "blocked"
	StatusOwn       = "own"
	StatusGenerated = "generated"
	StatusManual    = "manual"
	StatusReference = "reference"
	StatusUnchanged = "unchanged"
)

// Item is one file-level result of a three-way comparison.
type Item struct {
	Source   string `json:"source"`
	Status   string `json:"status"`
	Upstream string `json:"upstream"`
	Local    string `json:"local"`
	Kind     string `json:"kind"`
	Reason   string `json:"reason"`
	Resolved string `json:"resolved,omitempty"`
}

func (i Item) writable() bool {
	switch i.Status {
	case StatusSafe, StatusAdded, StatusRemoved, StatusModified:
		return true
	}
	return false
}

// Plan groups every comparison item of one run.
type Plan struct {
	Items []Item `json:"items"`
}

// Grouped returns stable, named buckets for humans and JSON.
func (p Plan) Grouped() map[string][]Item {
	groups := map[string][]Item{
		"safe": {}, "preserve": {}, "conflict": {}, "blocked": {},
		"manual": {}, "reference": {}, "own": {}, "generated": {},
	}
	for _, item := range p.Items {
		switch item.Status {
		case StatusSafe, StatusAdded, StatusRemoved, StatusModified:
			groups["safe"] = append(groups["safe"], item)
		case StatusPreserve, StatusAdapted:
			groups["preserve"] = append(groups["preserve"], item)
		case StatusConflict:
			groups["conflict"] = append(groups["conflict"], item)
		case StatusBlocked:
			groups["blocked"] = append(groups["blocked"], item)
		case StatusManual:
			groups["manual"] = append(groups["manual"], item)
		case StatusReference:
			groups["reference"] = append(groups["reference"], item)
		case StatusOwn:
			groups["own"] = append(groups["own"], item)
		case StatusGenerated:
			groups["generated"] = append(groups["generated"], item)
		}
	}
	return groups
}

func (p Plan) Conflicts() []Item {
	return p.filter(StatusConflict)
}

func (p Plan) Blocked() []Item {
	return p.filter(StatusBlocked)
}

func (p Plan) filter(status string) []Item {
	out := []Item{}
	for _, item := range p.Items {
		if item.Status == status {
			out = append(out, item)
		}
	}
	return out
}

// SourceState is the observable result of status or check.
type SourceState struct {
	Source         Source `json:"source"`
	Status         string `json:"status"`
	Current        string `json:"current"`
	Locked         string `json:"locked"`
	Detail         string `json:"detail,omitempty"`
	LicenseChanged bool   `json:"licenseChanged"`
	Compatible     bool   `json:"compatible"`
	RecordedAt     string `json:"recordedAt,omitempty"`
	CheckedAt      string `json:"checkedAt,omitempty"`
}

// ApplyResult is the observable outcome of Sync.
type ApplyResult struct {
	Written      []string `json:"written"`
	Removed      []string `json:"removed"`
	Skipped      []Item   `json:"skipped"`
	Conflicts    []Item   `json:"conflicts"`
	Blocked      []Item   `json:"blocked"`
	LockAdvanced bool     `json:"lockAdvanced"`
}

// Resolution ties a plan to its target revisions and file contents.
type Resolution struct {
	Plan        Plan
	Comparisons map[string]Comparison
	Targets     map[string]string
	Changes     map[string][]byte // nil means delete
	States      map[string]SourceState
	Order       []string
}

func newResolution() *Resolution {
	return &Resolution{
		Comparisons: map[string]Comparison{},
		Targets:     map[string]string{},
		Changes:     map[string][]byte{},
		States:      map[string]SourceState{},
	}
}

// sortedKeys is used by tests and deterministic output.
func sortedKeys[T any](values map[string]T) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Package audit inventories observable local project structure without running project code.
package audit

// Report contains structural observations in lexicographic ID order.
type Report struct {
	Facts []Fact `json:"facts"`
}

// Fact identifies a check and its slash-relative evidence path ("." is the root).
// Status is present, absent, or unknown. Value is declared data for a present
// fact or a safe reason for an unknown fact; otherwise it is empty.
type Fact struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Status string `json:"status"`
	Value  string `json:"value,omitempty"`
}

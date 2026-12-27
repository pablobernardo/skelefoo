// Package engineering distributes a fixed selection of the Markdown sources.
package engineering

import _ "embed"

const KnowledgeVersion = "0.1.0"

//go:embed cli-experience.md
var cli string

//go:embed development-workflow.md
var workflow string

//go:embed documentation.md
var documentation string

type Guide struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Status  string `json:"status"`
	Summary string `json:"summary"`
	Content string `json:"content,omitempty"`
}

// Catalog returns an independent copy in ID order.
func Catalog() []Guide {
	return []Guide{
		{"cli-experience", "CLI experience for people and automation", "proposed", "Design CLIs for people and automation.", cli},
		{"development-workflow", "Development workflow", "proposed-pilot", "Plan and verify engineering changes.", workflow},
		{"documentation", "Documentation by reader and task", "proposed", "Write documentation by reader and task.", documentation},
	}
}

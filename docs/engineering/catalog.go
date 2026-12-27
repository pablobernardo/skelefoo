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

//go:embed filesystem-layout.md
var layout string

//go:embed intelligent-tooling.md
var tooling string

//go:embed release-channels.md
var channels string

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
		{"filesystem-layout", "Skele Filesystem Layout v1", "proposed", "Plan file ownership and storage locations.", layout},
		{"intelligent-tooling", "Tools for people, automation and agents", "proposed", "Design tools for people, automation and agents.", tooling},
		{"release-channels", "Versioning, release channels and distribution", "proposed", "Plan versioning, release channels and distribution.", channels},
	}
}

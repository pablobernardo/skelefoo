// Package engineering distributes a fixed selection of the Markdown sources.
package engineering

import _ "embed"

const KnowledgeVersion = "0.5.0"

//go:embed architecture.md
var architecture string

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

//go:embed release-engineering.md
var releaseEngineering string

//go:embed verification-and-evidence.md
var verification string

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
		{"architecture", "Pragmatic Architecture", "proposed", "Decide where rules belong, what to share and when to separate responsibilities.", architecture},
		{"cli-experience", "CLI experience for people and automation", "proposed", "Design CLIs for people and automation.", cli},
		{"development-workflow", "Development workflow", "recommended", "Plan, verify and integrate engineering changes.", workflow},
		{"documentation", "Documentation by reader and task", "proposed", "Write documentation by reader and task.", documentation},
		{"filesystem-layout", "Skele Filesystem Layout v1", "proposed", "Plan installation paths, file ownership and storage.", layout},
		{"intelligent-tooling", "Tools for people, automation and agents", "proposed", "Design tools for people, automation and AI agents.", tooling},
		{"release-channels", "Versioning, release channels and distribution", "proposed", "Choose versions, release channels and upgrade policies.", channels},
		{"release-engineering", "Release engineering", "proposed", "Build, package and verify release artifacts.", releaseEngineering},
		{"verification-and-evidence", "Verification and evidence", "proposed", "Verify final artifacts and reuse valid evidence.", verification},
	}
}

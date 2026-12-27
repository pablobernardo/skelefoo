package main

import (
	"fmt"
	"strings"

	"github.com/pablobernardo/skelefoo/docs/engineering"
)

const (
	guidesGroup = "guides"
	listCommand = "guides.list"
	showCommand = "guides.show"
	listName    = "guides list"
	showName    = "guides show"
)

var listInfo = commandInfo{Name: listName, Usage: listName, Summary: "List guides and editorial status."}
var showInfo = commandInfo{Name: showName, Usage: showName + " <guide>", Summary: "Read one guide as Markdown."}

type guideResult struct {
	Version string              `json:"knowledge_version"`
	Guides  []engineering.Guide `json:"guides,omitempty"`
	Guide   *engineering.Guide  `json:"guide,omitempty"`
}

func queryGuides(command, id string) (guideResult, *diagnostic) {
	result := guideResult{Version: engineering.KnowledgeVersion}
	catalog := engineering.Catalog()
	if command == listCommand {
		for i := range catalog {
			catalog[i].Content = ""
		}
		result.Guides = catalog
		return result, nil
	}
	for _, guide := range catalog {
		if guide.ID == id {
			result.Guide = &guide
			return result, nil
		}
	}
	return result, &diagnostic{invalidArgument, fmt.Sprintf("Unknown guide: %q. Run \"skelefoo guides list\".", id)}
}

func (r guideResult) text() string {
	if r.Guide != nil {
		return r.Guide.Content
	}
	var out strings.Builder
	for _, g := range r.Guides {
		fmt.Fprintf(&out, "%s [%s] %s\n", g.ID, g.Status, g.Summary)
	}
	return out.String()
}

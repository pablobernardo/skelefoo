package main

import (
	"fmt"
	"strings"

	"github.com/pablobernardo/skelefoo/internal/audit"
)

const (
	auditCommand = "audit"
	auditFailed  = "audit.inspect-failed"
)

var auditInfo = commandInfo{
	Name:    auditCommand,
	Summary: "Inventory a local project without writing files.",
	Usage:   auditCommand + " <directory>",
}

func auditText(report audit.Report) string {
	var out strings.Builder
	out.WriteString("Project inventory (structural evidence only)\n")
	for _, group := range []struct{ prefix, label string }{
		{"go.", "Go"},
		{"docs.", "Documentation"},
		{"governance.", "Governance"},
		{"agents.", "Agent instructions"},
		{"legal.", "Licenses and notices"},
		{"build.", "Build"},
		{"tests.", "Tests"},
		{"ci.", "CI"},
		{"distribution.", "Distribution"},
	} {
		started := false
		for _, fact := range report.Facts {
			if !strings.HasPrefix(fact.ID, group.prefix) {
				continue
			}
			if !started {
				fmt.Fprintf(&out, "\n%s\n", group.label)
				started = true
			}
			fmt.Fprintf(&out, "  %s: %s [%q]", fact.ID, fact.Status, fact.Path)
			if fact.Value != "" {
				fmt.Fprintf(&out, " — %q", fact.Value)
			}
			out.WriteByte('\n')
		}
	}
	return out.String()
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func testGuides(t *testing.T, binary string) {
	check := func(args string, code int, stderr string) string {
		t.Helper()
		cmd := exec.Command(binary, strings.Fields(args)...)
		cmd.Dir = t.TempDir()
		cmd.Env = []string{"HOME=" + cmd.Dir, "TMPDIR=" + cmd.Dir}
		exit, out, errOut := invokeCLI(t, cmd, false)
		if exit != code || errOut != stderr {
			t.Fatalf("%s: exit=%d stderr=%q", args, exit, errOut)
		}
		if entries, err := os.ReadDir(cmd.Dir); err != nil || len(entries) != 0 {
			t.Fatalf("%s: unexpected effects: %v %v", args, entries, err)
		}
		return out
	}
	var catalog []map[string]string
	var list strings.Builder
	for _, g := range []struct{ id, title, status, summary, marker string }{
		{"architecture", "Pragmatic Architecture", "proposed", "Decide where rules belong, what to share and when to separate responsibilities.", "Status: Proposed"},
		{"cli-experience", "CLI experience for people and automation", "proposed", "Design CLIs for people and automation.", "Proposed recommendations"},
		{"development-workflow", "Development workflow", "recommended", "Plan, verify and integrate engineering changes.", "Recommended practice · Voluntary adoption"},
		{"documentation", "Documentation by reader and task", "proposed", "Write documentation by reader and task.", "Proposed recommendations"},
		{"filesystem-layout", "Skele Filesystem Layout v1", "proposed", "Plan installation paths, file ownership and storage.", "Proposed convention"},
		{"intelligent-tooling", "Tools for people, automation and agents", "proposed", "Design tools for people, automation and AI agents.", "Proposed patterns"},
		{"release-channels", "Versioning, release channels and distribution", "proposed", "Choose versions, release channels and upgrade policies.", "Proposed convention"},
		{"release-engineering", "Release engineering", "proposed", "Build, package and verify release artifacts.", "Status: Proposed"},
		{"verification-and-evidence", "Verification and evidence", "proposed", "Verify final artifacts and reuse valid evidence.", "Status: Proposed"},
	} {
		doc, err := os.ReadFile("../../docs/engineering/" + g.id + ".md")
		if err != nil {
			t.Fatal(err)
		}
		body := string(doc)
		if !strings.HasPrefix(body, "# "+g.title+"\n") || !strings.Contains(body, g.marker) {
			t.Errorf("stale metadata for %s", g.id)
		}
		meta := map[string]string{"id": g.id, "title": g.title, "status": g.status, "summary": g.summary}
		catalog = append(catalog, meta)
		fmt.Fprintf(&list, "%s [%s] %s\n", g.id, g.status, g.summary)
		args := "guides show " + g.id
		if check(args, 0, "") != body {
			t.Errorf("%s: changed Markdown", args)
		}
		meta["content"] = body
		expected, _ := json.Marshal(meta)
		delete(meta, "content")
		assertJSON(t, check(args+" --format json", 0, ""), `{"api_version":"v1","command":"guides.show","ok":true,"result":{"knowledge_version":"0.5.0","guide":`+string(expected)+`}}`)
	}
	if got := check("guides list", 0, ""); got != list.String() {
		t.Errorf("unexpected list %q", got)
	}
	expected, _ := json.Marshal(catalog)
	assertJSON(t, check("guides list --format json", 0, ""), `{"api_version":"v1","command":"guides.list","ok":true,"result":{"knowledge_version":"0.5.0","guides":`+string(expected)+`}}`)
	for _, topic := range []string{"guides", "guides list", "guides show"} {
		out := check("help "+topic, 0, "")
		if !strings.Contains(out, "skelefoo "+topic) || out != check(topic+" --help", 0, "") {
			t.Errorf("bad help for %s", topic)
		}
	}
	assertJSON(t, check("guides show ../documentation --format json", 3, ""), `{"api_version":"v1","command":"guides.show","ok":false,"error":{"id":"usage.invalid-argument","message":"Unknown guide: \"../documentation\". Run \"skelefoo guides list\"."}}`)
	assertJSON(t, check("guides show ../documentation --help --format json", 3, ""), `{"api_version":"v1","command":"guides.show","ok":false,"error":{"id":"usage.invalid-argument","message":"Unknown guide: \"../documentation\". Run \"skelefoo guides list\"."}}`)
	if got := check("guides show ../documentation --help", 3, "Error: Unknown guide: \"../documentation\". Run \"skelefoo guides list\".\nNext: skelefoo help guides show\n"); got != "" {
		t.Errorf("unexpected stdout %q", got)
	}
	for args, msg := range map[string]string{"guides show": "Specify a guide.", "guides list extra": `Invalid argument: "extra".`, "guides show documentation extra": `Invalid argument: "extra".`} {
		if check(args, 3, "Error: "+msg+"\nNext: skelefoo help "+strings.Join(strings.Fields(args)[:2], " ")+"\n") != "" {
			t.Error(args)
		}
	}
}

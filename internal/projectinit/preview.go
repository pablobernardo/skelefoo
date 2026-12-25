// Package projectinit previews and generates new projects.
package projectinit

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"text/template"
)

type Input struct {
	Destination, Profile, Name, ID, Module string
}

type Plan struct {
	Destination string   `json:"destination"`
	Profile     string   `json:"profile"`
	Name        string   `json:"name"`
	ID          string   `json:"id"`
	Module      string   `json:"module"`
	Executable  string   `json:"executable"`
	Prefix      string   `json:"prefix"`
	Template    string   `json:"template"`
	Files       []File   `json:"files"`
	Conflicts   []string `json:"conflicts,omitempty"`
	Created     []string `json:"created,omitempty"`
}

type File struct {
	Path    string `json:"path"`
	SHA256  string `json:"sha256"`
	Content []byte `json:"-"`
}

//go:embed starter/*.tmpl starter/cmd/EXECUTABLE/*.tmpl starter/docs/*.tmpl starter/docs/odd/*.tmpl
var starter embed.FS

// Preview returns the rendered files even when the destination is occupied.
// Its read-only destination check is not a lock or authority to write later.
func Preview(in Input) (Plan, error) {
	plan, err := projectPlan(in)
	if err != nil {
		return Plan{}, err
	}
	occupied, err := occupiedDestination(plan.Destination)
	if err != nil {
		return Plan{}, fmt.Errorf("destination: %w", err)
	}
	if err := plan.populate(occupied); err != nil {
		return Plan{}, err
	}
	return plan, nil
}

// Generate publishes one new project under a local parent on macOS ARM64.
// The operator must prevent concurrent changes to the parent chain and
// staging tree, including moves or replacement, throughout generation.
// A conflict returns a plan without an error. On error, Created reports any
// completed creations, including directories and files not fully written.
func Generate(in Input) (Plan, error) {
	plan, err := projectPlan(in)
	if err != nil {
		return Plan{}, err
	}
	return generate(plan)
}

func projectPlan(in Input) (Plan, error) {
	executable, err := validateIdentity(in)
	if err != nil {
		return Plan{}, err
	}
	destination, err := absoluteDestination(in.Destination)
	if err != nil {
		return Plan{}, fmt.Errorf("destination: %w", err)
	}
	return Plan{
		Destination: destination, Profile: in.Profile, Name: in.Name, ID: in.ID, Module: in.Module,
		Executable: executable, Prefix: strings.ToUpper(in.ID), Template: "skelefoo/go-cli@1",
	}, nil
}

func (plan *Plan) markConflict() {
	plan.Conflicts = []string{"Destination already exists: " + plan.Destination}
}

func (plan *Plan) populate(occupied bool) error {
	if occupied {
		plan.markConflict()
	}
	var err error
	plan.Files, err = render(*plan)
	return err
}

func render(plan Plan) ([]File, error) {
	var files []File
	paths := strings.NewReplacer("EXECUTABLE", plan.Executable, "PREFIX", plan.Prefix)
	err := fs.WalkDir(starter, "starter", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		tmpl, err := template.ParseFS(starter, path)
		if err != nil {
			return err
		}
		var content bytes.Buffer
		if err := tmpl.Execute(&content, plan); err != nil {
			return err
		}
		name := paths.Replace(strings.TrimSuffix(strings.TrimPrefix(path, "starter/"), ".tmpl"))
		files = append(files, File{Path: name, SHA256: fmt.Sprintf("%x", sha256.Sum256(content.Bytes())), Content: content.Bytes()})
		return nil
	})
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return files, err
}

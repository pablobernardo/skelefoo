//go:build darwin && arm64 && !ios

package projectinit

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func generationFixture(t *testing.T) (Plan, *location) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	plan, err := projectPlan(Input{filepath.Join(root, "project"), "go-cli", "Example", "example", "example.test/example"})
	if err != nil {
		t.Fatal(err)
	}
	loc, err := locate(plan.Destination)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(loc.close)
	if err := plan.populate(loc.occupied); err != nil {
		t.Fatal(err)
	}
	return plan, loc
}

func TestVerificationFailureDoesNotPublish(t *testing.T) {
	plan, initial := generationFixture(t)
	plan.Files[0].SHA256 = "wrong"
	result, err := execute(plan, initial)
	if err == nil || !strings.Contains(err.Error(), "generated contents differ") || len(result.Created) == 0 {
		t.Fatalf("want retained staging after verification failure: %v", err)
	}
	if _, err := os.Lstat(plan.Destination); !os.IsNotExist(err) {
		t.Fatalf("unexpected publication: %v", err)
	}
	if _, err := os.Stat(filepath.Join(result.Destination, plan.Files[0].Path)); err != nil {
		t.Fatal(err)
	}
}

func TestRevalidateGeneration(t *testing.T) {
	for _, change := range []string{"appeared", "occupied", "replaced destination", "replaced parent"} {
		t.Run(change, func(t *testing.T) {
			plan, initial := generationFixture(t)
			require := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			object := plan.Destination
			if change == "replaced parent" {
				plan.Destination = filepath.Join(object, "child")
			}
			dest := plan.Destination
			require(os.MkdirAll(dest, 0o700))
			if change != "appeared" {
				var err error
				initial, err = locate(dest)
				require(err)
				defer initial.close()
			}
			switch change {
			case "replaced destination", "replaced parent":
				require(os.Rename(object, object+"-old"))
				require(os.MkdirAll(dest, 0o700))
			case "occupied":
				require(os.Mkdir(filepath.Join(dest, ".git"), 0o700))
			}
			result, err := execute(plan, initial)
			entries, readErr := os.ReadDir(dest)
			if readErr != nil || len(result.Created) != 0 {
				t.Fatalf("unexpected result: entries %v (%v), created %v", entries, readErr, result.Created)
			}
			if change == "occupied" {
				if err != nil || len(result.Conflicts) != 1 || len(entries) != 1 || entries[0].Name() != ".git" {
					t.Fatalf("want conflict preserving .git: %v, %v (%v)", result.Conflicts, entries, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "changed") || len(entries) != 0 {
				t.Fatalf("want stale destination rejection: %v (%v)", entries, err)
			}
		})
	}
}

func TestWriteCollisionAndFinalVerification(t *testing.T) {
	for _, change := range []string{"file collision", "directory collision", "extra entry", "modified content"} {
		t.Run(change, func(t *testing.T) {
			plan, loc := generationFixture(t)
			dir, err := createDirectory(loc.parent, loc.name, ".", &plan)
			if err != nil {
				t.Fatal(err)
			}
			loc.dir = dir
			tree := newTree(dir)
			defer tree.close()
			foreignFile := filepath.Join(plan.Destination, "README.md")
			switch change {
			case "file collision":
				if err := os.WriteFile(foreignFile, []byte("keep"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "directory collision":
				if err := os.Mkdir(filepath.Join(plan.Destination, "cmd"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			err = tree.write(&plan)
			switch change {
			case "file collision", "directory collision":
				want := []string{".", ".gitattributes", ".gitignore", "AGENTS.md", "GOVERNANCE.md"}
				if change == "directory collision" {
					want = append(want, "README.md")
				}
				if !errors.Is(err, os.ErrExist) || !slices.Equal(plan.Created, want) {
					t.Fatalf("want collision and exact partial result %v, got %v (%v)", want, plan.Created, err)
				}
				if change == "file collision" {
					if data, err := os.ReadFile(foreignFile); err != nil || string(data) != "keep" {
						t.Fatalf("overwrote collision: %q (%v)", data, err)
					}
				} else if entries, err := os.ReadDir(filepath.Join(plan.Destination, "cmd")); err != nil || len(entries) != 0 {
					t.Fatalf("adopted existing directory: %v (%v)", entries, err)
				}
			default:
				if err != nil {
					t.Fatal(err)
				}
				target, want := foreignFile, "generated contents differ"
				if change == "extra entry" {
					target, want = filepath.Join(plan.Destination, "docs", "extra"), "unexpected entry"
				}
				if err := os.WriteFile(target, []byte("changed"), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := tree.verify(plan); err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("want %q, got %v", want, err)
				}
			}
		})
	}
}

func TestExclusivePublication(t *testing.T) {
	plan, loc := generationFixture(t)
	stage := filepath.Join(filepath.Dir(plan.Destination), "stage")
	if err := os.Mkdir(stage, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(plan.Destination, 0o700); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(plan.Destination)
	if err != nil {
		t.Fatal(err)
	}
	if err := publish(loc.parent, "stage", loc.name); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected EEXIST: %v", err)
	}
	after, err := os.Stat(plan.Destination)
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("destination replaced: %v", err)
	}
	if _, err := os.Stat(stage); err != nil {
		t.Fatalf("stage lost: %v", err)
	}
}

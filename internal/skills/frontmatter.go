package skills

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
)

const maxFrontmatterBytes = 1 << 20

var skillName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func readManifest(path, directoryName string) (Report, error) {
	file, err := os.Open(path)
	if err != nil {
		return Report{}, err
	}
	defer file.Close()
	text, err := readFrontmatter(file)
	if err != nil {
		return Report{}, err
	}
	loader, err := yaml.NewLoader(strings.NewReader(text))
	if err != nil {
		return Report{}, errors.New("SKILL.md frontmatter contains invalid YAML")
	}
	var doc, extra yaml.Node
	if loader.Load(&doc) != nil || !errors.Is(loader.Load(&extra), io.EOF) {
		return Report{}, errors.New("SKILL.md frontmatter contains invalid YAML")
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return Report{}, errors.New("SKILL.md frontmatter must be a YAML mapping")
	}
	report := Report{}
	err = mapping(doc.Content[0], "frontmatter", func(key string, value *yaml.Node) error {
		if key == "metadata" {
			report.Metadata = make(map[string]string)
			return mapping(value, "metadata", func(key string, value *yaml.Node) error {
				if !isString(value) {
					return errors.New("SKILL.md metadata values must be strings")
				}
				report.Metadata[key] = value.Value
				return nil
			})
		}
		var dest *string
		switch key {
		case "name":
			dest = &report.Name
		case "description":
			dest = &report.Description
		case "license":
			dest = &report.License
		case "compatibility":
			dest = &report.Compatibility
		case "allowed-tools":
			dest = &report.AllowedTools
		default:
			return errors.New("SKILL.md frontmatter contains an unsupported field")
		}
		if !isString(value) {
			return fmt.Errorf("SKILL.md %s must be a string", key)
		}
		if key == "compatibility" && (value.Value == "" || utf8.RuneCountInString(value.Value) > 500) {
			return errors.New("SKILL.md compatibility must contain 1–500 characters")
		}
		*dest = value.Value
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	if len(report.Name) > 64 || !skillName.MatchString(report.Name) {
		return Report{}, errors.New("SKILL.md name must contain 1–64 lowercase letters, digits, or single interior hyphens")
	}
	if report.Name != directoryName {
		return Report{}, errors.New("SKILL.md name must match its directory name")
	}
	if strings.TrimSpace(report.Description) == "" || utf8.RuneCountInString(report.Description) > 1024 {
		return Report{}, errors.New("SKILL.md description must be nonblank and contain 1–1024 characters")
	}
	return report, nil
}

func readFrontmatter(r io.Reader) (string, error) {
	reader := bufio.NewReader(io.LimitReader(r, maxFrontmatterBytes+1))
	line, err := reader.ReadString('\n')
	remaining := maxFrontmatterBytes - len(line)
	if remaining < 0 {
		return "", errors.New("SKILL.md frontmatter is too large (maximum 1 MiB)")
	}
	if err != nil || !isFence(line) {
		return "", errors.New("SKILL.md must start with YAML frontmatter delimited by ---")
	}
	var text strings.Builder
	for {
		line, err := reader.ReadString('\n')
		remaining -= len(line)
		if remaining < 0 {
			return "", errors.New("SKILL.md frontmatter is too large (maximum 1 MiB)")
		}
		if isFence(line) && (err == nil || errors.Is(err, io.EOF)) {
			return text.String(), nil
		}
		if errors.Is(err, io.EOF) {
			return "", errors.New("SKILL.md frontmatter is missing its closing ---")
		}
		if err != nil {
			return "", fmt.Errorf("read SKILL.md frontmatter: %w", err)
		}
		text.WriteString(line)
	}
}

func isFence(line string) bool {
	return line == "---\n" || line == "---\r\n" || line == "---"
}

// Work on YAML nodes: decoding directly into Go strings would coerce typed
// scalars, and loading nodes bypasses the library's mapping duplicate check.
// Only literal string keys/values and YAML mappings are accepted. Aliases,
// merge keys, custom tags and unknown top-level fields are not supported.
func mapping(node *yaml.Node, field string, visit func(string, *yaml.Node) error) error {
	if node.Kind != yaml.MappingNode || node.ShortTag() != "!!map" {
		return fmt.Errorf("SKILL.md %s must be a YAML mapping", field)
	}
	seen := make(map[string]bool)
	for i := 0; i < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		if !isString(key) {
			return fmt.Errorf("SKILL.md %s keys must be strings", field)
		}
		if seen[key.Value] {
			return fmt.Errorf("SKILL.md %s contains a duplicate key", field)
		}
		seen[key.Value] = true
		if err := visit(key.Value, value); err != nil {
			return err
		}
	}
	return nil
}

func isString(node *yaml.Node) bool {
	return node.Kind == yaml.ScalarNode && node.ShortTag() == "!!str"
}

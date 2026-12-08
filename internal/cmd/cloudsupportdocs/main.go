/*
 * Copyright (c) 2019-present Sonatype, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// Command cloudsupportdocs writes the tfplugindocs templates that add the "Not supported for Sonatype Nexus
// Repository Cloud" note to the documentation page of every resource and data source that the Nexus Repository
// Cloud support registry (internal/provider/common/cloud_support.go) marks Not Supported.
//
// It removes the templates it wrote earlier for types that are now Supported, and never overwrites a template
// written by hand.
//
// It also fills the generated blocks of the Sonatype Nexus Repository Cloud guide template (guideTemplate): the tables of
// what Sonatype Nexus Repository Cloud supports, from the same registry, and the table of contents. The rest of the guide is
// written by hand.
//
// It runs from tools/tools.go, before tfplugindocs, with the templates directory as argument:
//
//	go run ./internal/cmd/cloudsupportdocs templates
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"terraform-provider-sonatyperepo/internal/provider/common"
)

// templateSubDirs are the templates subdirectories that hold resource and data source templates.
var templateSubDirs = []string{"resources", "data-sources"}

// guideTemplate is the template of the Sonatype Nexus Repository Cloud guide, relative to the templates directory.
const guideTemplate = "guides/nexus-repository-cloud.md.tmpl"

// The names of the generated blocks of the guide (see blockMarkers).
const (
	guideBlockContents = "contents"
	guideBlockSupport  = "support"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: cloudsupportdocs <templates directory>")
		os.Exit(2)
	}

	if err := writeTemplates(os.Args[1], common.CloudSupportDocTemplates()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := updateGuide(filepath.Join(os.Args[1], filepath.FromSlash(guideTemplate))); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// updateGuide fills the generated blocks of the guide template at filePath (see generateGuide).
func updateGuide(filePath string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	updated, err := generateGuide(string(content), common.CloudSupportGuide())
	if err != nil {
		return fmt.Errorf("%s: %w", filePath, err)
	}
	if updated == string(content) {
		return nil
	}
	return os.WriteFile(filePath, []byte(updated), 0o644)
}

// generateGuide returns the guide template content with its support block set to support, then its contents block
// set to the table of contents of the result.
func generateGuide(content, support string) (string, error) {
	content, err := replaceGeneratedBlock(content, guideBlockSupport, support)
	if err != nil {
		return "", err
	}
	return replaceGeneratedBlock(content, guideBlockContents, tableOfContents(content))
}

// blockMarkers returns the lines that start and end the generated block name of the guide template. They are
// template comments that trim the line breaks next to them, so they render to nothing.
func blockMarkers(name string) (begin, end string) {
	return "{{/* cloudsupportdocs:begin " + name + " */ -}}", "{{- /* cloudsupportdocs:end " + name + " */}}"
}

// replaceGeneratedBlock returns content with everything between the markers of the generated block name replaced
// by body. Each marker must occur exactly once, the begin marker first.
func replaceGeneratedBlock(content, name, body string) (string, error) {
	begin, end := blockMarkers(name)
	if strings.Count(content, begin) != 1 || strings.Count(content, end) != 1 {
		return "", fmt.Errorf("the guide must contain %q and %q exactly once each", begin, end)
	}

	start := strings.Index(content, begin) + len(begin)
	stop := strings.Index(content, end)
	if stop < start {
		return "", fmt.Errorf("%q must come before %q in the guide", begin, end)
	}

	return content[:start] + "\n" + strings.TrimSpace(body) + "\n" + content[stop:], nil
}

// tableOfContents returns a Markdown list that links to every level 2 and level 3 heading of content, a Markdown
// document, outside its front matter and fenced code blocks. Level 3 headings are nested under level 2 headings.
func tableOfContents(content string) string {
	lines := strings.Split(content, "\n")

	// Skip the front matter
	if len(lines) > 0 && lines[0] == "---" {
		for i := 1; i < len(lines); i++ {
			if lines[i] == "---" {
				lines = lines[i+1:]
				break
			}
		}
	}

	var b strings.Builder
	anchors := map[string]int{}
	inFence := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}

		var level int
		switch {
		case strings.HasPrefix(line, "## "):
			level = 2
		case strings.HasPrefix(line, "### "):
			level = 3
		default:
			continue
		}

		title := strings.TrimSpace(line[level+1:])
		fmt.Fprintf(&b, "%s- [%s](#%s)\n", strings.Repeat("  ", level-2), title, uniqueAnchor(headingAnchor(title), anchors))
	}
	return b.String()
}

// headingAnchor returns the GitHub-style anchor of the heading title: lower case, with spaces turned into hyphens
// and punctuation other than hyphens and underscores removed. Keep the guide headings to words and spaces, so that
// every renderer gives them the same anchor.
func headingAnchor(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	return b.String()
}

// uniqueAnchor numbers the repeats of anchor, as GitHub does: the second heading with the same anchor gets "-1",
// the third "-2", and so on. seen counts the headings with each anchor so far.
func uniqueAnchor(anchor string, seen map[string]int) string {
	count := seen[anchor]
	seen[anchor]++
	if count == 0 {
		return anchor
	}
	return fmt.Sprintf("%s-%d", anchor, count)
}

// writeTemplates writes templates, keyed by their slash-separated path relative to dir, into dir. It first removes
// every template that an earlier run generated and that templates no longer contains.
func writeTemplates(dir string, templates map[string]string) error {
	for _, subDir := range templateSubDirs {
		entries, err := os.ReadDir(filepath.Join(dir, subDir))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}

		for _, entry := range entries {
			relPath := path.Join(subDir, entry.Name())
			if _, ok := templates[relPath]; ok || entry.IsDir() {
				continue
			}

			generated, err := isGeneratedTemplate(filepath.Join(dir, filepath.FromSlash(relPath)))
			if err != nil {
				return err
			}
			if generated {
				if err := os.Remove(filepath.Join(dir, filepath.FromSlash(relPath))); err != nil {
					return err
				}
			}
		}
	}

	for _, relPath := range slices.Sorted(maps.Keys(templates)) {
		target := filepath.Join(dir, filepath.FromSlash(relPath))

		generated, err := isGeneratedTemplate(target)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			// Not written yet
		case err != nil:
			return err
		case !generated:
			return fmt.Errorf("%s was not generated by cloudsupportdocs: remove it so that it can be generated", target)
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, []byte(templates[relPath]), 0o644); err != nil {
			return err
		}
	}

	return nil
}

// isGeneratedTemplate reports whether the template at filePath was generated by this command.
func isGeneratedTemplate(filePath string) (bool, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return false, err
	}
	return common.IsCloudSupportDocTemplate(string(content)), nil
}

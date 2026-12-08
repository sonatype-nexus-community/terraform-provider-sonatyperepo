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

package main

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The repository root, relative to this package
var repositoryRoot = filepath.Join("..", "..", "..")

const (
	generatedNote = common.CLOUD_SUPPORT_DOC_TEMPLATE_HEADER + "\nnote"
	handWritten   = "---\npage_title: \"written by hand\"\n---\n"
)

// TestWriteTemplates covers writing, rewriting and removing generated templates, and leaving templates written
// by hand alone.
func TestWriteTemplates(t *testing.T) {
	testCases := map[string]struct {
		existing      map[string]string
		templates     map[string]string
		expected      map[string]string
		expectedError bool
	}{
		"writes into an empty directory": {
			templates: map[string]string{"resources/a.md.tmpl": generatedNote, "data-sources/b.md.tmpl": generatedNote},
			expected:  map[string]string{"resources/a.md.tmpl": generatedNote, "data-sources/b.md.tmpl": generatedNote},
		},
		"rewrites a generated template": {
			existing:  map[string]string{"resources/a.md.tmpl": common.CLOUD_SUPPORT_DOC_TEMPLATE_HEADER + "\nold"},
			templates: map[string]string{"resources/a.md.tmpl": generatedNote},
			expected:  map[string]string{"resources/a.md.tmpl": generatedNote},
		},
		"removes a generated template no longer needed": {
			existing:  map[string]string{"resources/a.md.tmpl": generatedNote, "data-sources/b.md.tmpl": generatedNote},
			templates: map[string]string{"resources/a.md.tmpl": generatedNote},
			expected:  map[string]string{"resources/a.md.tmpl": generatedNote, "data-sources/b.md.tmpl": ""},
		},
		"keeps other templates written by hand": {
			existing:  map[string]string{"resources/c.md.tmpl": handWritten, "index.md.tmpl": handWritten},
			templates: map[string]string{"resources/a.md.tmpl": generatedNote},
			expected:  map[string]string{"resources/a.md.tmpl": generatedNote, "resources/c.md.tmpl": handWritten, "index.md.tmpl": handWritten},
		},
		"refuses to overwrite a template written by hand": {
			existing:      map[string]string{"resources/a.md.tmpl": handWritten},
			templates:     map[string]string{"resources/a.md.tmpl": generatedNote},
			expected:      map[string]string{"resources/a.md.tmpl": handWritten},
			expectedError: true,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for relPath, content := range tc.existing {
				target := filepath.Join(dir, filepath.FromSlash(relPath))
				require.NoError(t, os.MkdirAll(filepath.Dir(target), 0o755))
				require.NoError(t, os.WriteFile(target, []byte(content), 0o644))
			}

			err := writeTemplates(dir, tc.templates)

			if tc.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			for relPath, expected := range tc.expected {
				content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(relPath)))
				if expected == "" {
					assert.ErrorIs(t, err, os.ErrNotExist, "%s should have been removed", relPath)
					continue
				}
				require.NoError(t, err)
				assert.Equal(t, expected, string(content))
			}
		})
	}
}

// TestCommittedTemplatesAreCurrent fails when the templates directory does not hold exactly the templates that the
// Sonatype Nexus Repository Cloud support registry generates: run "cd tools && go generate" and commit the result.
func TestCommittedTemplatesAreCurrent(t *testing.T) {
	templatesDir := filepath.Join(repositoryRoot, "templates")
	expected := common.CloudSupportDocTemplates()

	for relPath, content := range expected {
		committed, err := os.ReadFile(filepath.Join(templatesDir, filepath.FromSlash(relPath)))
		require.NoError(t, err, "templates/%s is missing: run \"cd tools && go generate\"", relPath)
		assert.Equal(t, content, string(committed), "templates/%s is out of date: run \"cd tools && go generate\"", relPath)
	}

	for _, subDir := range templateSubDirs {
		entries, err := os.ReadDir(filepath.Join(templatesDir, subDir))
		if os.IsNotExist(err) {
			continue
		}
		require.NoError(t, err)
		for _, entry := range entries {
			relPath := subDir + "/" + entry.Name()
			if _, ok := expected[relPath]; ok {
				continue
			}
			generated, err := isGeneratedTemplate(filepath.Join(templatesDir, subDir, entry.Name()))
			require.NoError(t, err)
			assert.False(t, generated, "templates/%s is no longer generated: run \"cd tools && go generate\"", relPath)
		}
	}
}

// guideWithBlocks returns a guide template with empty generated blocks around the hand-written text of a guide.
func guideWithBlocks() string {
	beginContents, endContents := blockMarkers(guideBlockContents)
	beginSupport, endSupport := blockMarkers(guideBlockSupport)
	return "---\npage_title: \"Guide\"\ndescription: |-\n  ## Not a heading\n---\n\n# Guide\n\n" +
		beginContents + "\nstale\n" + endContents + "\n\n" +
		"## First\n\nText.\n\n" +
		beginSupport + "\n" + endSupport + "\n\n" +
		"## Second Part\n\n```terraform\n## not a heading\n```\n\n### Sub-part, with `code`\n\n## First\n"
}

// TestGenerateGuide covers filling both generated blocks of the guide: the table of contents lists the headings
// of the hand-written text and of the generated support block, and not those in the front matter or in code.
func TestGenerateGuide(t *testing.T) {
	beginContents, endContents := blockMarkers(guideBlockContents)
	beginSupport, endSupport := blockMarkers(guideBlockSupport)

	generated, err := generateGuide(guideWithBlocks(), "### Generated\n\n| table |\n")
	require.NoError(t, err)

	assert.Contains(t, generated, beginContents+"\n"+
		"- [First](#first)\n"+
		"  - [Generated](#generated)\n"+
		"- [Second Part](#second-part)\n"+
		"  - [Sub-part, with `code`](#sub-part-with-code)\n"+
		"- [First](#first-1)\n"+
		endContents)
	assert.Contains(t, generated, beginSupport+"\n### Generated\n\n| table |\n"+endSupport)
	assert.NotContains(t, generated, "stale")

	// Generating again changes nothing
	again, err := generateGuide(generated, "### Generated\n\n| table |\n")
	require.NoError(t, err)
	assert.Equal(t, generated, again)
}

// TestGenerateGuideRendersWithoutMarkers checks that the generated blocks render to their content only.
func TestGenerateGuideRendersWithoutMarkers(t *testing.T) {
	generated, err := generateGuide(guideWithBlocks(), "### Generated\n")
	require.NoError(t, err)

	rendered := renderGuide(t, generated)

	assert.NotContains(t, rendered, "cloudsupportdocs")
	assert.Contains(t, rendered, "# Guide\n\n- [First](#first)\n")
	assert.Contains(t, rendered, "- [First](#first-1)\n\n## First\n")
	assert.Contains(t, rendered, "Text.\n\n### Generated\n\n## Second Part")
}

// TestReplaceGeneratedBlockErrors covers guides whose markers are missing, repeated or out of order.
func TestReplaceGeneratedBlockErrors(t *testing.T) {
	begin, end := blockMarkers(guideBlockSupport)
	testCases := map[string]string{
		"no markers":       "# Guide\n",
		"no end marker":    begin + "\n",
		"no begin marker":  end + "\n",
		"repeated markers": begin + "\n" + end + "\n" + begin + "\n" + end + "\n",
		"out of order":     end + "\n" + begin + "\n",
	}

	for name, content := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := replaceGeneratedBlock(content, guideBlockSupport, "body")
			assert.Error(t, err)
		})
	}
}

// TestHeadingAnchor pins the anchors of headings.
func TestHeadingAnchor(t *testing.T) {
	testCases := map[string]string{
		"Overview":                      "overview",
		"How Cloud Mode Is Chosen":      "how-cloud-mode-is-chosen",
		"Supported and Not Supported":   "supported-and-not-supported",
		"Sub-part, with `code`":         "sub-part-with-code",
		"The blob_store_name Attribute": "the-blob_store_name-attribute",
	}

	for title, expected := range testCases {
		t.Run(title, func(t *testing.T) {
			assert.Equal(t, expected, headingAnchor(title))
		})
	}
}

// TestUpdateGuide fills the blocks of a guide file, and leaves a file that is current untouched.
func TestUpdateGuide(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "guide.md.tmpl")
	require.NoError(t, os.WriteFile(filePath, []byte(guideWithBlocks()), 0o644))

	require.NoError(t, updateGuide(filePath))
	updated, err := os.ReadFile(filePath)
	require.NoError(t, err)
	expected, err := generateGuide(guideWithBlocks(), common.CloudSupportGuide())
	require.NoError(t, err)
	assert.Equal(t, expected, string(updated))

	require.NoError(t, updateGuide(filePath))
	again, err := os.ReadFile(filePath)
	require.NoError(t, err)
	assert.Equal(t, string(updated), string(again))

	assert.Error(t, updateGuide(filepath.Join(t.TempDir(), "missing.md.tmpl")))
}

// renderGuide renders a guide template as tfplugindocs does: guide templates get no data, and the guide uses no
// template functions.
func renderGuide(t *testing.T, content string) string {
	t.Helper()
	tmpl, err := template.New("guide").Parse(content)
	require.NoError(t, err)
	rendered := strings.Builder{}
	require.NoError(t, tmpl.Execute(&rendered, nil))
	return rendered.String()
}

// TestCommittedGuideIsCurrent fails when the generated blocks of the Sonatype Nexus Repository Cloud guide template do not
// match the registry or the headings of the guide, or when docs/guides does not hold the guide rendered from the
// template: run "cd tools && go generate" and commit the result.
func TestCommittedGuideIsCurrent(t *testing.T) {
	committed, err := os.ReadFile(filepath.Join(repositoryRoot, "templates", filepath.FromSlash(guideTemplate)))
	require.NoError(t, err)

	expected, err := generateGuide(string(committed), common.CloudSupportGuide())
	require.NoError(t, err)
	assert.Equal(t, expected, string(committed), "templates/%s is out of date: run \"cd tools && go generate\"", guideTemplate)

	page, err := os.ReadFile(filepath.Join(repositoryRoot, "docs", "guides", strings.TrimSuffix(path.Base(guideTemplate), ".tmpl")))
	require.NoError(t, err)
	assert.Equal(t, renderGuide(t, string(committed)), string(page), "docs/guides is out of date: run \"cd tools && go generate\"")
}

// TestGuideQuotesMessages fails when the Sonatype Nexus Repository Cloud guide no longer quotes the messages of the common
// package as they are: update templates/guides/nexus-repository-cloud.md.tmpl.
func TestGuideQuotesMessages(t *testing.T) {
	content, err := os.ReadFile(filepath.Join(repositoryRoot, "templates", filepath.FromSlash(guideTemplate)))
	require.NoError(t, err)

	userSupport, ok := common.CloudSupportForResource("user")
	require.True(t, ok)

	for _, quoted := range []string{
		common.CLOUD_NOT_SUPPORTED_SUMMARY,
		common.CLOUD_ONLY_SUMMARY,
		common.CLOUD_SUPPORT_DOC_NOTE_TITLE,
		"> [!IMPORTANT]\n> " + common.CLOUD_EARLY_ACCESS_NOTE + "\n",
		"`" + common.CloudSupport{}.NotSupportedMessage("<type>") + "`",
		"``" + userSupport.NotSupportedMessage("user") + "``",
		"``" + common.CloudOnlyMessage("<type>") + "``",
		"`" + common.CloudModeDecision{Enabled: true, Source: common.CLOUD_MODE_SOURCE_URL}.String() + "`",
		"`" + common.CLOUD_HOST_SUFFIX[1:] + "`",
		"`" + common.CLOUD_USER_REALM_OAUTH2 + "`",
		"`" + common.CLOUD_MODE_ENV_VAR + "`",
	} {
		assert.Contains(t, string(content), quoted)
	}
}

// TestDocsCarryCloudEarlyAccessNote fails when a document that introduces Sonatype Nexus Repository Cloud support no
// longer quotes the early access note as it is: update the document, then run "cd tools && go generate".
func TestDocsCarryCloudEarlyAccessNote(t *testing.T) {
	for _, document := range []string{
		"README.md",
		"CHANGELOG.md",
		filepath.Join("templates", "index.md.tmpl"),
		filepath.Join("templates", filepath.FromSlash(guideTemplate)),
		filepath.Join("docs", "index.md"),
		filepath.Join("docs", "guides", strings.TrimSuffix(path.Base(guideTemplate), ".tmpl")),
		filepath.Join("docs", "resources", "cloud_user_roles.md"),
		filepath.Join("docs", "data-sources", "cloud_user.md"),
		filepath.Join("docs", "data-sources", "cloud_users.md"),
	} {
		t.Run(document, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(repositoryRoot, document))
			require.NoError(t, err)
			assert.Contains(t, string(content), common.CLOUD_EARLY_ACCESS_NOTE)
		})
	}
}

// TestDocsCarryCloudSupportNote fails when the documentation page of a Not Supported resource or data source lacks
// the "Not supported for Sonatype Nexus Repository Cloud" note, or a Supported one carries it.
func TestDocsCarryCloudSupportNote(t *testing.T) {
	type docPage struct {
		support    common.CloudSupport
		dataSource bool
	}
	pages := map[string]docPage{}
	for typeName, support := range common.CloudSupportResources() {
		pages[filepath.Join("resources", typeName+".md")] = docPage{support: support}
	}
	for typeName, support := range common.CloudSupportDataSources() {
		pages[filepath.Join("data-sources", typeName+".md")] = docPage{support: support, dataSource: true}
	}

	for page, tc := range pages {
		t.Run(page, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(repositoryRoot, "docs", page))
			require.NoError(t, err)
			if tc.support.Supported {
				assert.NotContains(t, string(content), common.CLOUD_SUPPORT_DOC_NOTE_TITLE)
				return
			}
			assert.Contains(t, string(content), tc.support.DocNote(tc.dataSource), "run \"cd tools && go generate\"")
		})
	}
}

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
	"path/filepath"
	"testing"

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
// Nexus Repository Cloud support registry generates: run "cd tools && go generate" and commit the result.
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

// TestDocsCarryCloudSupportNote fails when the documentation page of a Not Supported resource or data source lacks
// the "Not available on Nexus Repository Cloud" note, or a Supported one carries it.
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

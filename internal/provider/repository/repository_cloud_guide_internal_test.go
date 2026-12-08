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

package repository

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cloudGuideTemplate is the template of the Sonatype Nexus Repository Cloud guide, relative to this package.
var cloudGuideTemplate = filepath.Join("..", "..", "..", "templates", "guides", "nexus-repository-cloud.md.tmpl")

// cloudGuideIgnoredAttributesHeading starts the section of the guide that lists cloudIgnoredAttributes.
const cloudGuideIgnoredAttributesHeading = "### Attributes Ignored on Sonatype Nexus Repository Cloud\n"

// TestCloudGuideListsCloudIgnoredAttributes fails when the table of attributes ignored on Sonatype Nexus Repository Cloud in
// the guide does not have one row for each entry of cloudIgnoredAttributes, or when the guide does not quote the
// blob_store_name messages as they are: update templates/guides/nexus-repository-cloud.md.tmpl.
func TestCloudGuideListsCloudIgnoredAttributes(t *testing.T) {
	content, err := os.ReadFile(cloudGuideTemplate)
	require.NoError(t, err)
	guide := string(content)

	start := strings.Index(guide, cloudGuideIgnoredAttributesHeading)
	require.GreaterOrEqual(t, start, 0, "the guide has no %q section", strings.TrimSpace(cloudGuideIgnoredAttributesHeading))
	section := guide[start+len(cloudGuideIgnoredAttributesHeading):]
	if end := strings.Index(section, "\n## "); end >= 0 {
		section = section[:end]
	}

	var rows []string
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "| `") {
			rows = append(rows, line)
		}
	}
	assert.Len(t, rows, len(cloudIgnoredAttributes), "the guide table must have one row per entry of cloudIgnoredAttributes")

	for i, a := range cloudIgnoredAttributes {
		cell := "| `" + a.path.String() + "` |"
		if assert.Less(t, i, len(rows), "no guide table row for %s", a.path) {
			assert.True(t, strings.HasPrefix(rows[i], cell), "row %d of the guide table must be for %s, in the order of cloudIgnoredAttributes: %s", i+1, a.path, rows[i])
		}
	}

	for _, quoted := range []string{
		CLOUD_IGNORED_SUMMARY,
		BLOB_STORE_NAME_REQUIRED_SUMMARY,
		BLOB_STORE_NAME_REQUIRED_DETAIL,
		cloudIgnoredAttributes[0].warning,
	} {
		assert.Contains(t, guide, quoted)
	}
	assert.Equal(t, pathBlobStoreName, cloudIgnoredAttributes[0].path, "the guide quotes the warning of the first entry as the blob_store_name warning")
}

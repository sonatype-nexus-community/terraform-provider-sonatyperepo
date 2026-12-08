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

package common_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
	"text/template"

	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	notSupportedResource      = "blob_store_file"
	supportedResource         = "repository_maven_hosted"
	createUpdateOnlyResource  = "user"
	cloudOnlyResource         = "cloud_user_roles"
	unclassifiedResource      = "not_a_resource"
	notSupportedDataSource    = "blob_stores"
	supportedDataSource       = "repositories"
	cloudOnlyDataSource       = "cloud_users"
	notSupportedResourceError = "sonatyperepo_blob_store_file is not supported for Sonatype Nexus Repository Cloud. Remove it from your configuration."
	createUpdateOnlyError     = "sonatyperepo_user is not supported for Sonatype Nexus Repository Cloud. Remove it from your configuration. " + userHint
	notSupportedDataSourceErr = "sonatyperepo_blob_stores is not supported for Sonatype Nexus Repository Cloud. Remove it from your configuration."
	notSupportedTaskError     = "sonatyperepo_task_blobstore_compact is not supported for Sonatype Nexus Repository Cloud. Remove it from your configuration."
	userHint                  = "Users cannot be created or updated with Terraform on Sonatype Nexus Repository Cloud. Use `sonatyperepo_cloud_user_roles` to manage the roles of existing users."
	cloudOnlyResourceError    = "sonatyperepo_cloud_user_roles is only supported on Sonatype Nexus Repository Cloud, and the provider is not in Cloud mode (see `cloud_mode` in the provider configuration). Remove it from your configuration."
	cloudOnlyDataSourceError  = "sonatyperepo_cloud_users is only supported on Sonatype Nexus Repository Cloud, and the provider is not in Cloud mode (see `cloud_mode` in the provider configuration). Remove it from your configuration."
)

// taskTypeConstants returns the value of every TaskType constant declared in task.go, so that a Task type added
// there without a Cloud support classification fails TestCloudSupportClassifiesEveryTaskType.
func taskTypeConstants(t *testing.T) []common.TaskType {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "task.go", nil, 0)
	require.NoError(t, err)

	var taskTypes []common.TaskType
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.CONST {
			continue
		}
		for _, spec := range genDecl.Specs {
			valueSpec := spec.(*ast.ValueSpec)
			if typeName, ok := valueSpec.Type.(*ast.Ident); !ok || typeName.Name != "TaskType" {
				continue
			}
			for _, value := range valueSpec.Values {
				literal, ok := value.(*ast.BasicLit)
				require.True(t, ok, "TaskType constants must be string literals")
				taskType, err := strconv.Unquote(literal.Value)
				require.NoError(t, err)
				taskTypes = append(taskTypes, common.TaskType(taskType))
			}
		}
	}
	require.NotEmpty(t, taskTypes)
	return taskTypes
}

// TestCloudSupportClassifiesEveryTaskType fails when a TaskType constant has no Cloud support classification,
// or when the registry classifies a Task type that does not exist.
func TestCloudSupportClassifiesEveryTaskType(t *testing.T) {
	taskTypes := taskTypeConstants(t)
	for _, taskType := range taskTypes {
		_, ok := common.CloudSupportForTaskType(taskType)
		assert.True(t, ok, "Task type %q is not classified in internal/provider/common/cloud_support.go", taskType)
	}

	assert.Len(t, common.CloudSupportTaskTypes(), len(taskTypes), "the registry classifies Task types that task.go does not declare")
}

// TestCloudSupportNotSupportedTaskTypes pins the Task types that Sonatype Nexus Repository Cloud does not support.
func TestCloudSupportNotSupportedTaskTypes(t *testing.T) {
	expected := []common.TaskType{
		common.TASK_TYPE_BLOBSTORE_COMPACT,
		common.TASK_TYPE_BLOBSTORE_DELETE_TEMP_FILES,
		common.TASK_TYPE_BLOBSTORE_EXECUTERECONCILIATIONPLAN,
		common.TASK_TYPE_BLOBSTORE_GCS_SOFT_DELETED_BLOBS_MIGRATION,
		common.TASK_TYPE_BLOBSTORE_GROUP_MEMBERREMOVAL,
		common.TASK_TYPE_BLOBSTORE_METRICS_RECONCILE,
		common.TASK_TYPE_BLOBSTORE_PLANRECONCILIATION,
		common.TASK_TYPE_H2_BACKUP_TASK,
		common.TASK_TYPE_LICENSE_EXPIRATION_NOTIFICATION,
		common.TASK_TYPE_REPOSITORY_EXPORT,
		common.TASK_TYPE_REPOSITORY_IMPORT,
		common.TASK_TYPE_REPOSITORY_MOVE,
		common.TASK_TYPE_S3_COMPACT_TASK_SCHEDULING_MIGRATION,
	}

	var notSupported []common.TaskType
	for taskType, support := range common.CloudSupportTaskTypes() {
		if !support.Supported {
			notSupported = append(notSupported, taskType)
			assert.Empty(t, support.Hint, "Task type %s", taskType)
		}
	}
	assert.ElementsMatch(t, expected, notSupported)
}

// TestCloudSupportHints checks that only the user resource has a hint, which is made of full sentences that do not
// mention the API, and that no Supported type carries one.
func TestCloudSupportHints(t *testing.T) {
	classifications := map[string]common.CloudSupport{}
	for typeName, support := range common.CloudSupportResources() {
		classifications["resource "+typeName] = support
	}
	for typeName, support := range common.CloudSupportDataSources() {
		classifications["data source "+typeName] = support
	}
	for taskType, support := range common.CloudSupportTaskTypes() {
		classifications["task type "+taskType.String()] = support
	}

	for name, support := range classifications {
		t.Run(name, func(t *testing.T) {
			if support.Supported {
				assert.Empty(t, support.Hint)
				assert.False(t, support.OnlyCreateAndUpdate)
				return
			}
			assert.False(t, support.CloudOnly, "a Cloud-only type is Supported")
			if name != "resource "+createUpdateOnlyResource {
				assert.Empty(t, support.Hint)
				return
			}
			assert.Equal(t, userHint, support.Hint)
			assert.True(t, strings.HasSuffix(support.Hint, "."), "the hint is made of full sentences")
			assert.Equal(t, strings.ToUpper(support.Hint[:1]), support.Hint[:1], "the hint is made of full sentences")
			assert.NotContains(t, strings.ToLower(support.Hint), "api")
		})
	}
}

// TestCloudSupportNotSupportedMessage pins the diagnostic text.
func TestCloudSupportNotSupportedMessage(t *testing.T) {
	testCases := map[string]struct {
		lookup   func() (common.CloudSupport, bool)
		typeName string
		expected string
	}{
		"resource":                {func() (common.CloudSupport, bool) { return common.CloudSupportForResource(notSupportedResource) }, notSupportedResource, notSupportedResourceError},
		"create and update only":  {func() (common.CloudSupport, bool) { return common.CloudSupportForResource(createUpdateOnlyResource) }, createUpdateOnlyResource, createUpdateOnlyError},
		"data source":             {func() (common.CloudSupport, bool) { return common.CloudSupportForDataSource(notSupportedDataSource) }, notSupportedDataSource, notSupportedDataSourceErr},
		"task resource of a type": {func() (common.CloudSupport, bool) { return common.CloudSupportForResource("task_blobstore_compact") }, "task_blobstore_compact", notSupportedTaskError},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			support, ok := tc.lookup()
			require.True(t, ok)
			assert.False(t, support.Supported)
			assert.Equal(t, tc.expected, support.NotSupportedMessage(tc.typeName))
		})
	}
}

// planTestSchema is a minimal resource schema for the plan check tests.
var planTestSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"name": schema.StringAttribute{Required: true},
	},
}

// planTestValue returns a resource object with the given name, or a null object when name is nil.
func planTestValue(name *string) tftypes.Value {
	objectType := planTestSchema.Type().TerraformType(context.Background())
	if name == nil {
		return tftypes.NewValue(objectType, nil)
	}
	return tftypes.NewValue(objectType, map[string]tftypes.Value{
		"name": tftypes.NewValue(tftypes.String, *name),
	})
}

// TestFailPlanIfNotSupportedOnCloud covers creating, updating, keeping and destroying a resource, in and out
// of Cloud mode.
func TestFailPlanIfNotSupportedOnCloud(t *testing.T) {
	first, second := "first", "second"

	type change struct{ state, plan *string }
	var (
		create  = change{state: nil, plan: &first}
		update  = change{state: &first, plan: &second}
		keep    = change{state: &first, plan: &first}
		destroy = change{state: &first, plan: nil}
	)

	testCases := map[string]struct {
		cloud         bool
		typeName      string
		change        change
		expectedError string
		// expectedSummary defaults to CLOUD_NOT_SUPPORTED_SUMMARY
		expectedSummary string
	}{
		"on-prem, create Not Supported":       {cloud: false, typeName: notSupportedResource, change: create},
		"on-prem, update Not Supported":       {cloud: false, typeName: notSupportedResource, change: update},
		"on-prem, create user":                {cloud: false, typeName: createUpdateOnlyResource, change: create},
		"on-prem, create Supported":           {cloud: false, typeName: supportedResource, change: create},
		"on-prem, create Cloud-only":          {cloud: false, typeName: cloudOnlyResource, change: create, expectedError: cloudOnlyResourceError, expectedSummary: common.CLOUD_ONLY_SUMMARY},
		"on-prem, update Cloud-only":          {cloud: false, typeName: cloudOnlyResource, change: update, expectedError: cloudOnlyResourceError, expectedSummary: common.CLOUD_ONLY_SUMMARY},
		"on-prem, keep Cloud-only":            {cloud: false, typeName: cloudOnlyResource, change: keep, expectedError: cloudOnlyResourceError, expectedSummary: common.CLOUD_ONLY_SUMMARY},
		"on-prem, destroy Cloud-only":         {cloud: false, typeName: cloudOnlyResource, change: destroy},
		"on-prem, create unclassified":        {cloud: false, typeName: unclassifiedResource, change: create},
		"Cloud, create Cloud-only":            {cloud: true, typeName: cloudOnlyResource, change: create},
		"Cloud, update Cloud-only":            {cloud: true, typeName: cloudOnlyResource, change: update},
		"Cloud, create Not Supported":         {cloud: true, typeName: notSupportedResource, change: create, expectedError: notSupportedResourceError},
		"Cloud, update Not Supported":         {cloud: true, typeName: notSupportedResource, change: update, expectedError: notSupportedResourceError},
		"Cloud, keep Not Supported":           {cloud: true, typeName: notSupportedResource, change: keep, expectedError: notSupportedResourceError},
		"Cloud, destroy Not Supported":        {cloud: true, typeName: notSupportedResource, change: destroy},
		"Cloud, create Supported":             {cloud: true, typeName: supportedResource, change: create},
		"Cloud, update Supported":             {cloud: true, typeName: supportedResource, change: update},
		"Cloud, create user":                  {cloud: true, typeName: createUpdateOnlyResource, change: create, expectedError: createUpdateOnlyError},
		"Cloud, update user":                  {cloud: true, typeName: createUpdateOnlyResource, change: update, expectedError: createUpdateOnlyError},
		"Cloud, keep user":                    {cloud: true, typeName: createUpdateOnlyResource, change: keep},
		"Cloud, destroy user":                 {cloud: true, typeName: createUpdateOnlyResource, change: destroy},
		"Cloud, create unclassified resource": {cloud: true, typeName: unclassifiedResource, change: create},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			r := common.BaseResource{CloudMode: tc.cloud}
			req := resource.ModifyPlanRequest{
				State: tfsdk.State{Schema: planTestSchema, Raw: planTestValue(tc.change.state)},
				Plan:  tfsdk.Plan{Schema: planTestSchema, Raw: planTestValue(tc.change.plan)},
			}
			resp := &resource.ModifyPlanResponse{Plan: req.Plan}

			r.FailPlanIfNotSupportedOnCloud(tc.typeName, req, resp)

			if tc.expectedError == "" {
				assert.Empty(t, resp.Diagnostics)
				return
			}
			expectedSummary := tc.expectedSummary
			if expectedSummary == "" {
				expectedSummary = common.CLOUD_NOT_SUPPORTED_SUMMARY
			}
			require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
			assert.Equal(t, expectedSummary, resp.Diagnostics[0].Summary())
			assert.Equal(t, tc.expectedError, resp.Diagnostics[0].Detail())
		})
	}
}

// TestFailDeleteIfNotSupportedOnCloud covers deleting a resource in and out of Cloud mode.
func TestFailDeleteIfNotSupportedOnCloud(t *testing.T) {
	testCases := map[string]struct {
		cloud         bool
		typeName      string
		expectedError string
	}{
		"on-prem, Not Supported":    {cloud: false, typeName: notSupportedResource},
		"on-prem, Supported":        {cloud: false, typeName: supportedResource},
		"on-prem, Cloud-only":       {cloud: false, typeName: cloudOnlyResource},
		"on-prem, unclassified":     {cloud: false, typeName: unclassifiedResource},
		"Cloud, Not Supported":      {cloud: true, typeName: notSupportedResource, expectedError: notSupportedResourceError},
		"Cloud, Supported":          {cloud: true, typeName: supportedResource},
		"Cloud, Cloud-only":         {cloud: true, typeName: cloudOnlyResource},
		"Cloud, user":               {cloud: true, typeName: createUpdateOnlyResource},
		"Cloud, unclassified":       {cloud: true, typeName: unclassifiedResource},
		"Cloud, data-source name":   {cloud: true, typeName: notSupportedDataSource},
		"Cloud, task not supported": {cloud: true, typeName: "task_blobstore_compact", expectedError: notSupportedTaskError},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			r := common.BaseResource{CloudMode: tc.cloud}
			diags := diag.Diagnostics{}

			failed := r.FailDeleteIfNotSupportedOnCloud(tc.typeName, &diags)

			if tc.expectedError == "" {
				assert.False(t, failed)
				assert.Empty(t, diags)
				return
			}
			assert.True(t, failed)
			require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
			assert.Equal(t, common.CLOUD_NOT_SUPPORTED_SUMMARY, diags[0].Summary())
			assert.Equal(t, tc.expectedError, diags[0].Detail())
		})
	}
}

// TestFailReadIfNotSupportedOnCloud covers reading a data source in and out of Cloud mode.
func TestFailReadIfNotSupportedOnCloud(t *testing.T) {
	testCases := map[string]struct {
		cloud         bool
		typeName      string
		expectedError string
		// expectedSummary defaults to CLOUD_NOT_SUPPORTED_SUMMARY
		expectedSummary string
	}{
		"on-prem, Not Supported":    {cloud: false, typeName: notSupportedDataSource},
		"on-prem, Supported":        {cloud: false, typeName: supportedDataSource},
		"on-prem, Cloud-only":       {cloud: false, typeName: cloudOnlyDataSource, expectedError: cloudOnlyDataSourceError, expectedSummary: common.CLOUD_ONLY_SUMMARY},
		"on-prem, unclassified":     {cloud: false, typeName: "not_a_data_source"},
		"Cloud, Not Supported":      {cloud: true, typeName: notSupportedDataSource, expectedError: notSupportedDataSourceErr},
		"Cloud, Supported":          {cloud: true, typeName: supportedDataSource},
		"Cloud, Cloud-only":         {cloud: true, typeName: cloudOnlyDataSource},
		"Cloud, unclassified":       {cloud: true, typeName: "not_a_data_source"},
		"Cloud, resource-only name": {cloud: true, typeName: "user"},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			d := common.BaseDataSource{CloudMode: tc.cloud}
			diags := diag.Diagnostics{}

			failed := d.FailReadIfNotSupportedOnCloud(tc.typeName, &diags)

			if tc.expectedError == "" {
				assert.False(t, failed)
				assert.Empty(t, diags)
				return
			}
			expectedSummary := tc.expectedSummary
			if expectedSummary == "" {
				expectedSummary = common.CLOUD_NOT_SUPPORTED_SUMMARY
			}
			assert.True(t, failed)
			require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
			assert.Equal(t, expectedSummary, diags[0].Summary())
			assert.Equal(t, tc.expectedError, diags[0].Detail())
		})
	}
}

// TestCloudSupportDocNote pins the documentation note for resources and data sources.
func TestCloudSupportDocNote(t *testing.T) {
	testCases := map[string]struct {
		lookup     func() (common.CloudSupport, bool)
		dataSource bool
		expected   string
	}{
		"resource": {
			lookup: func() (common.CloudSupport, bool) { return common.CloudSupportForResource(notSupportedResource) },
			expected: "> [!IMPORTANT]\n> **Not supported for Sonatype Nexus Repository Cloud.** " +
				"In Cloud mode (see `cloud_mode` in the provider configuration), a plan with this resource in the configuration fails.",
		},
		"create and update only": {
			lookup: func() (common.CloudSupport, bool) { return common.CloudSupportForResource(createUpdateOnlyResource) },
			expected: "> [!IMPORTANT]\n> **Not supported for Sonatype Nexus Repository Cloud.** " + userHint + " " +
				"In Cloud mode (see `cloud_mode` in the provider configuration), a plan that creates or updates this resource fails.",
		},
		"data source": {
			lookup:     func() (common.CloudSupport, bool) { return common.CloudSupportForDataSource(notSupportedDataSource) },
			dataSource: true,
			expected: "> [!IMPORTANT]\n> **Not supported for Sonatype Nexus Repository Cloud.** " +
				"In Cloud mode (see `cloud_mode` in the provider configuration), reading this data source fails.",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			support, ok := tc.lookup()
			require.True(t, ok)
			assert.Equal(t, tc.expected, support.DocNote(tc.dataSource))
		})
	}
}

// docTemplateData holds the fields of the tfplugindocs resource template data that the templates use.
type docTemplateData struct {
	Type, Name, Description, ProviderName, SchemaMarkdown string
	HasExample, HasImport                                 bool
	ExampleFile, ImportFile                               string
}

// TestCloudSupportDocTemplates checks that there is a template for every Not Supported resource and data source
// and for nothing else, and that each renders as a tfplugindocs page carrying the note.
func TestCloudSupportDocTemplates(t *testing.T) {
	expected := map[string]string{}
	for typeName, support := range common.CloudSupportResources() {
		if !support.Supported {
			expected["resources/"+typeName+".md.tmpl"] = support.DocNote(false)
		}
	}
	for typeName, support := range common.CloudSupportDataSources() {
		if !support.Supported {
			expected["data-sources/"+typeName+".md.tmpl"] = support.DocNote(true)
		}
	}

	templates := common.CloudSupportDocTemplates()
	require.Len(t, templates, len(expected))

	// Stand-ins for the tfplugindocs template functions
	funcs := template.FuncMap{
		"codefile":      func(format, file string) string { return "codefile " + file },
		"plainmarkdown": func(s string) string { return s },
		"prefixlines":   func(prefix, s string) string { return prefix + s },
		"tffile":        func(file string) string { return "tffile " + file },
		"trimspace":     strings.TrimSpace,
	}
	data := docTemplateData{
		Type: "Resource", Name: "sonatyperepo_example", Description: "Example description", ProviderName: "sonatyperepo",
		SchemaMarkdown: "## Schema", HasExample: true, ExampleFile: "resource.tf", HasImport: true, ImportFile: "import.sh",
	}

	for relPath, note := range expected {
		t.Run(relPath, func(t *testing.T) {
			content, ok := templates[relPath]
			require.True(t, ok, "no template for %s", relPath)
			assert.True(t, common.IsCloudSupportDocTemplate(content))

			tmpl, err := template.New(relPath).Funcs(funcs).Parse(content)
			require.NoError(t, err)
			rendered := strings.Builder{}
			require.NoError(t, tmpl.Execute(&rendered, data))

			assert.True(t, strings.HasPrefix(rendered.String(), "---\n# generated by https://github.com/hashicorp/terraform-plugin-docs\n"), "the header must render to nothing:\n%s", rendered.String())
			assert.Contains(t, rendered.String(), "# sonatyperepo_example (Resource)\n\nExample description\n\n"+note+"\n\n## Example Usage")
			assert.Contains(t, rendered.String(), "## Import")
		})
	}
}

// TestCloudSupportGuide checks that the guide tables list every resource and data source exactly once, with its
// classification, and that the guide lists exactly the Task types that Sonatype Nexus Repository Cloud does not support.
func TestCloudSupportGuide(t *testing.T) {
	guide := common.CloudSupportGuide()

	resourcesAt := strings.Index(guide, "### Resources\n\n| Resource | Sonatype Nexus Repository Cloud | Details |\n|---|---|---|\n")
	dataSourcesAt := strings.Index(guide, "\n### Data Sources\n\n| Data Source | Sonatype Nexus Repository Cloud | Details |\n|---|---|---|\n")
	taskTypesAt := strings.Index(guide, "\n### Task Types\n\n")
	require.Equal(t, 0, resourcesAt, "the guide must start with the resources table:\n%s", guide)
	require.Greater(t, dataSourcesAt, resourcesAt, "the data sources table must follow the resources table")
	require.Greater(t, taskTypesAt, dataSourcesAt, "the Task types must follow the data sources table")
	sections := map[string]string{
		"resources":    guide[resourcesAt:dataSourcesAt],
		"data sources": guide[dataSourcesAt:taskTypesAt],
		"task types":   guide[taskTypesAt:],
	}

	// Pinned rows, one of each kind of classification
	pinnedRows := map[string]struct {
		section, row string
	}{
		"supported resource": {"resources", "| `sonatyperepo_repository_maven_hosted` | Supported |  |\n"},
		"not supported resource": {"resources", "| `sonatyperepo_blob_store_file` | **Not supported** | " +
			"Not supported for Sonatype Nexus Repository Cloud. |\n"},
		"not supported task resource": {"resources", "| `sonatyperepo_task_blobstore_compact` | **Not supported** | " +
			"Not supported for Sonatype Nexus Repository Cloud. |\n"},
		"create and update only resource": {"resources", "| `sonatyperepo_user` | **Not supported** (create and update) | " +
			"Not supported for Sonatype Nexus Repository Cloud. " + userHint + " |\n"},
		"cloud-only resource": {"resources", "| `sonatyperepo_cloud_user_roles` | Supported (only on Sonatype Nexus Repository Cloud) | " +
			"Outside Cloud mode, a plan with this resource in the configuration fails. |\n"},
		"supported data source": {"data sources", "| `sonatyperepo_repositories` | Supported |  |\n"},
		"not supported data source": {"data sources", "| `sonatyperepo_blob_stores` | **Not supported** | " +
			"Not supported for Sonatype Nexus Repository Cloud. |\n"},
		"cloud-only data source": {"data sources", "| `sonatyperepo_cloud_users` | Supported (only on Sonatype Nexus Repository Cloud) | " +
			"Outside Cloud mode, reading this data source fails. |\n"},
	}
	for name, tc := range pinnedRows {
		t.Run(name, func(t *testing.T) {
			assert.Contains(t, sections[tc.section], tc.row)
		})
	}

	// Every type has exactly one row, in the right table, with its classification
	for section, classification := range map[string]map[string]common.CloudSupport{
		"resources":    common.CloudSupportResources(),
		"data sources": common.CloudSupportDataSources(),
	} {
		rows := strings.Count(sections[section], "\n| `sonatyperepo_")
		assert.Equal(t, len(classification), rows, "the %s table must have one row per type", section)
		for typeName, support := range classification {
			cell := "\n| `sonatyperepo_" + typeName + "` | "
			assert.Equal(t, 1, strings.Count(sections[section], cell), "%s must have exactly one row for %s", section, typeName)
			rowStart := strings.Index(sections[section], cell) + len(cell)
			row := sections[section][rowStart : rowStart+strings.Index(sections[section][rowStart:], "\n")]
			if support.Supported {
				assert.True(t, strings.HasPrefix(row, "Supported"), "%s %s must be shown Supported: %s", section, typeName, row)
			} else {
				assert.True(t, strings.HasPrefix(row, "**Not supported**"), "%s %s must be shown Not supported: %s", section, typeName, row)
				assert.Contains(t, row, " | "+common.CLOUD_NOT_SUPPORTED_SUMMARY+".", "%s %s must say it is not supported", section, typeName)
				assert.Contains(t, row, support.Hint, "%s %s must give its hint", section, typeName)
			}
		}
	}

	// Exactly the Task types that are not supported are listed
	assert.Contains(t, sections["task types"], "The Task types below are not supported for Sonatype Nexus Repository Cloud.")
	for taskType, support := range common.CloudSupportTaskTypes() {
		assert.Equal(t, !support.Supported, strings.Contains(sections["task types"], "\n- `"+string(taskType)+"`\n"),
			"Task type %s must be listed exactly when it is not supported", taskType)
	}

	// Nothing that the guide generates explains a Not Supported type by the API
	for _, phrase := range []string{"rest api", "endpoint"} {
		assert.NotContains(t, strings.ToLower(guide), phrase)
	}
}

// TestIsCloudSupportDocTemplate tells generated templates apart from those written by hand.
func TestIsCloudSupportDocTemplate(t *testing.T) {
	testCases := map[string]struct {
		content  string
		expected bool
	}{
		"generated":       {content: common.CloudSupportDocTemplates()["resources/"+notSupportedResource+".md.tmpl"], expected: true},
		"written by hand": {content: "---\npage_title: \"Example\"\n---\n", expected: false},
		"empty":           {content: "", expected: false},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, common.IsCloudSupportDocTemplate(tc.content))
		})
	}
}

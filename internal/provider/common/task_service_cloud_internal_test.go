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

package common

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
)

const (
	cloudTasksPath = "/service/rest/v1/tasks"
	cloudTaskId    = "5c8b1f8e-2d3a-4b6c-9e7f-0a1b2c3d4e5f"
	cloudTaskPath  = cloudTasksPath + "/" + cloudTaskId

	// cloudTaskStartDate is 2026-12-06T01:00:00Z, the startDate of cloudTaskBody, in Unix seconds.
	cloudTaskStartDate int64 = 1796518800

	// cloudTaskBody is a task shaped like a Sonatype Nexus Repository Cloud Tasks API response, including
	// the read-only fields (typeName, message, currentState, lastRun, lastRunResult, nextRun) the
	// provider does not use.
	cloudTaskBody = `{
  "id" : "5c8b1f8e-2d3a-4b6c-9e7f-0a1b2c3d4e5f",
  "name" : "example-docker-gc",
  "type" : "repository.docker.gc",
  "typeName" : "Docker - Delete unused manifests and images",
  "message" : "Delete unused manifests and images in example-docker",
  "currentState" : "WAITING",
  "lastRun" : "2026-11-29T01:00:00.000+00:00",
  "lastRunResult" : "OK",
  "nextRun" : "2026-12-06T01:00:00.000+00:00",
  "enabled" : true,
  "alertEmail" : "alerts@example.com",
  "notificationCondition" : "FAILURE",
  "schedule" : "weekly",
  "startDate" : "2026-12-06T01:00:00.000+00:00",
  "timeZoneOffset" : "+00:00",
  "recurringDays" : [ 1, 4 ],
  "properties" : {
    "repositoryName" : "example-docker",
    "deployOffset" : "24"
  }
}`

	// cloudTaskListBody is a task list as the Sonatype Nexus Repository Cloud Tasks API returns it: a page
	// with items and no continuation token. The second task uses a cron schedule.
	cloudTaskListBody = `{
  "items" : [ ` + cloudTaskBody + `, {
    "id" : "9a7e6d5c-4b3a-4f2e-8d1c-0b9a8f7e6d5c",
    "name" : "example-purge-unused",
    "type" : "repository.purge-unused",
    "typeName" : "Repository - Delete unused components",
    "currentState" : "WAITING",
    "enabled" : false,
    "notificationCondition" : "SUCCESS_FAILURE",
    "schedule" : "advanced",
    "cronExpression" : "0 0 2 * * ?",
    "properties" : {
      "repositoryName" : "example-hosted",
      "lastUsed" : "30"
    }
  } ],
  "continuationToken" : null
}`

	// cloudTaskRequestBody is what the provider sends to create the task in cloudTaskBody. The
	// update body is the same without "type": the Cloud update body has no type.
	cloudTaskRequestBody = `{
		"name": "example-docker-gc",
		"type": "repository.docker.gc",
		"enabled": true,
		"alertEmail": "alerts@example.com",
		"notificationCondition": "FAILURE",
		"frequency": {"schedule": "weekly", "startDate": 1796518800, "timeZoneOffset": "+00:00", "recurringDays": [1, 4]},
		"properties": {"repositoryName": "example-docker", "deployOffset": "24"}
	}`
	cloudTaskUpdateRequestBody = `{
		"name": "example-docker-gc",
		"enabled": true,
		"alertEmail": "alerts@example.com",
		"notificationCondition": "FAILURE",
		"frequency": {"schedule": "weekly", "startDate": 1796518800, "timeZoneOffset": "+00:00", "recurringDays": [1, 4]},
		"properties": {"repositoryName": "example-docker", "deployOffset": "24"}
	}`
)

// newCloudTaskTestService returns a Cloud task adapter pointed at the fake Sonatype Nexus Repository Cloud
// server of newCloudRepositoryTestService.
func newCloudTaskTestService(t *testing.T, respond func(r cloudRequest) (int, string)) (*taskServiceCloud, *cloudTestServer) {
	t.Helper()
	repository, fake := newCloudRepositoryTestService(t, respond)
	return &taskServiceCloud{client: repository.client}, fake
}

// assertCloudTask checks task is cloudTaskBody mapped to the generation-agnostic model.
func assertCloudTask(t *testing.T, task *TaskApiModel) {
	t.Helper()
	require.NotNil(t, task)
	assert.Equal(t, cloudTaskId, *task.Id)
	assert.Equal(t, "example-docker-gc", *task.Name)
	assert.Equal(t, TASK_TYPE_REPOSITORY_DOCKER_GC.String(), *task.Type)
	assert.True(t, *task.Enabled)
	assert.Equal(t, "alerts@example.com", *task.AlertEmail)
	assert.Equal(t, "FAILURE", *task.NotificationCondition)
	assert.Equal(t, "weekly", *task.Schedule)
	require.NotNil(t, task.StartDate)
	assert.Equal(t, cloudTaskStartDate, *task.StartDate)
	assert.Equal(t, "+00:00", *task.TimeZoneOffset)
	assert.Equal(t, []int32{1, 4}, task.RecurringDays)
	assert.Nil(t, task.CronExpression)
	assert.Equal(t, &map[string]string{"repositoryName": "example-docker", "deployOffset": "24"}, task.Properties)
}

// cloudTaskPlans returns the create and update requests the model layer would send for the task
// in cloudTaskBody. The update request has a type, to show it is not sent.
func cloudTaskPlans() (*TaskCreateApiModel, *TaskUpdateApiModel) {
	startDate := cloudTaskStartDate
	frequency := TaskFrequencyApiModel{
		Schedule:       "weekly",
		StartDate:      &startDate,
		TimeZoneOffset: StringPointer("+00:00"),
		RecurringDays:  []int32{1, 4},
	}
	properties := map[string]string{"repositoryName": "example-docker", "deployOffset": "24"}
	create := &TaskCreateApiModel{
		Name:                  "example-docker-gc",
		Enabled:               true,
		Frequency:             frequency,
		AlertEmail:            StringPointer("alerts@example.com"),
		NotificationCondition: "FAILURE",
		Type:                  TASK_TYPE_REPOSITORY_DOCKER_GC.String(),
		Properties:            &properties,
	}
	update := &TaskUpdateApiModel{
		Name:                  create.Name,
		Enabled:               create.Enabled,
		Frequency:             frequency,
		AlertEmail:            create.AlertEmail,
		NotificationCondition: create.NotificationCondition,
		Type:                  StringPointer(TASK_TYPE_REPOSITORY_DOCKER_GC.String()),
		Properties:            &properties,
	}
	return create, update
}

func TestTaskApiModelFromCloud(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		check func(t *testing.T, task *TaskApiModel)
	}{
		{
			name:  "every field the provider uses",
			body:  cloudTaskBody,
			check: assertCloudTask,
		},
		{
			name: "cron schedule without start date or alert email",
			body: `{"id":"a","name":"b","type":"repository.purge-unused","enabled":false,"notificationCondition":"SUCCESS_FAILURE","schedule":"advanced","cronExpression":"0 0 2 * * ?"}`,
			check: func(t *testing.T, task *TaskApiModel) {
				require.NotNil(t, task)
				assert.Equal(t, "advanced", *task.Schedule)
				assert.Equal(t, "0 0 2 * * ?", *task.CronExpression)
				assert.False(t, *task.Enabled)
				assert.Nil(t, task.StartDate)
				assert.Nil(t, task.AlertEmail)
				assert.Nil(t, task.TimeZoneOffset)
				assert.Nil(t, task.RecurringDays)
				assert.Nil(t, task.Properties)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var api sonatyperepoCloud.TaskXO
			require.NoError(t, json.Unmarshal([]byte(tc.body), &api), "the Cloud client must decode its own body")
			tc.check(t, taskApiModelFromCloud(&api))
		})
	}

	t.Run("nil", func(t *testing.T) {
		assert.Nil(t, taskApiModelFromCloud(nil))
	})
}

func TestTaskServiceCloudListTasks(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		expectIds []string
	}{
		{"tasks", cloudTaskListBody, []string{cloudTaskId, "9a7e6d5c-4b3a-4f2e-8d1c-0b9a8f7e6d5c"}},
		{"no tasks", `{"items":[],"continuationToken":null}`, []string{}},
		{"no items", `{}`, []string{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudTaskTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})

			tasks, httpResponse, err := service.ListTasks(context.Background())

			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			ids := make([]string, 0, len(tasks))
			for _, task := range tasks {
				ids = append(ids, *task.Id)
			}
			assert.Equal(t, tc.expectIds, ids)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudTasksPath}}, fake.received())
		})
	}

	t.Run("tasks are mapped", func(t *testing.T) {
		service, _ := newCloudTaskTestService(t, func(_ cloudRequest) (int, string) {
			return http.StatusOK, cloudTaskListBody
		})

		tasks, _, err := service.ListTasks(context.Background())

		require.NoError(t, err)
		require.Len(t, tasks, 2)
		assertCloudTask(t, &tasks[0])
		assert.Equal(t, TASK_TYPE_REPOSITORY_PURGE_UNUSED.String(), *tasks[1].Type)
		assert.Equal(t, "0 0 2 * * ?", *tasks[1].CronExpression)
		assert.Nil(t, tasks[1].StartDate)
	})
}

func TestTaskServiceCloudGetTaskById(t *testing.T) {
	service, fake := newCloudTaskTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudTaskBody
	})

	task, httpResponse, err := service.GetTaskById(context.Background(), cloudTaskId)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	assertCloudTask(t, task)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudTaskPath}}, fake.received())
}

func TestTaskServiceCloudWrites(t *testing.T) {
	create, update := cloudTaskPlans()

	tests := []struct {
		name         string
		status       int
		response     string
		write        func(t *testing.T, s *taskServiceCloud) (*http.Response, error)
		expectMethod string
		expectPath   string
		expectBody   string
	}{
		{
			name:     "create",
			status:   http.StatusCreated,
			response: cloudTaskBody,
			write: func(t *testing.T, s *taskServiceCloud) (*http.Response, error) {
				task, httpResponse, err := s.CreateTask(context.Background(), create)
				if err == nil {
					assertCloudTask(t, task)
				}
				return httpResponse, err
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudTasksPath,
			expectBody:   cloudTaskRequestBody,
		},
		{
			name:   "update does not send the type",
			status: http.StatusOK,
			write: func(_ *testing.T, s *taskServiceCloud) (*http.Response, error) {
				return s.UpdateTask(context.Background(), cloudTaskId, update)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudTaskPath,
			expectBody:   cloudTaskUpdateRequestBody,
		},
		{
			name:   "delete",
			status: http.StatusOK,
			write: func(_ *testing.T, s *taskServiceCloud) (*http.Response, error) {
				return s.DeleteTaskById(context.Background(), cloudTaskId)
			},
			expectMethod: http.MethodDelete,
			expectPath:   cloudTaskPath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudTaskTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.response
			})

			httpResponse, err := tc.write(t, service)

			require.NoError(t, err)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			received := fake.received()
			require.Len(t, received, 1)
			assert.Equal(t, tc.expectMethod, received[0].Method)
			assert.Equal(t, tc.expectPath, received[0].Path)
			if tc.expectBody == "" {
				assert.Empty(t, received[0].Body)
			} else {
				assert.JSONEq(t, tc.expectBody, received[0].Body)
			}
		})
	}
}

// TestTaskServiceCloudErrors checks every method hands back the error and the HTTP response, and
// nothing else, when the Cloud API refuses the call or answers with a body the Cloud client
// cannot decode.
func TestTaskServiceCloudErrors(t *testing.T) {
	create, update := cloudTaskPlans()

	calls := map[string]func(s *taskServiceCloud) (any, *http.Response, error){
		"ListTasks": func(s *taskServiceCloud) (any, *http.Response, error) {
			return s.ListTasks(context.Background())
		},
		"GetTaskById": func(s *taskServiceCloud) (any, *http.Response, error) {
			return s.GetTaskById(context.Background(), cloudTaskId)
		},
		"CreateTask": func(s *taskServiceCloud) (any, *http.Response, error) {
			return s.CreateTask(context.Background(), create)
		},
		"UpdateTask": func(s *taskServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.UpdateTask(context.Background(), cloudTaskId, update)
			return nil, httpResponse, err
		},
		"DeleteTaskById": func(s *taskServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.DeleteTaskById(context.Background(), cloudTaskId)
			return nil, httpResponse, err
		},
	}

	tests := []struct {
		name    string
		status  int
		body    string
		methods []string
	}{
		{"not found", http.StatusNotFound, ``, []string{"ListTasks", "GetTaskById", "CreateTask", "UpdateTask", "DeleteTaskById"}},
		{"bad request", http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`, []string{"CreateTask", "UpdateTask"}},
		{"server error", http.StatusInternalServerError, `{}`, []string{"ListTasks", "GetTaskById", "CreateTask", "UpdateTask", "DeleteTaskById"}},
		{"body the Cloud client cannot decode", http.StatusOK, `[]`, []string{"ListTasks", "GetTaskById", "CreateTask"}},
	}

	for _, tc := range tests {
		for _, method := range tc.methods {
			t.Run(tc.name+"/"+method, func(t *testing.T) {
				service, _ := newCloudTaskTestService(t, func(_ cloudRequest) (int, string) {
					return tc.status, tc.body
				})

				result, httpResponse, err := calls[method](service)

				require.Error(t, err)
				assert.Nil(t, result)
				require.NotNil(t, httpResponse)
				assert.Equal(t, tc.status, httpResponse.StatusCode)
			})
		}
	}
}

// TestTaskServiceCloudRoundTrip reads a Cloud-shaped task and writes it straight back, as an apply
// with no changes does: the frequency sent must match the one Cloud returned.
func TestTaskServiceCloudRoundTrip(t *testing.T) {
	service, fake := newCloudTaskTestService(t, func(r cloudRequest) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, cloudTaskBody
		}
		return http.StatusOK, ""
	})

	task, _, err := service.GetTaskById(context.Background(), cloudTaskId)
	require.NoError(t, err)
	_, err = service.UpdateTask(context.Background(), cloudTaskId, &TaskUpdateApiModel{
		Name:    *task.Name,
		Enabled: *task.Enabled,
		Frequency: TaskFrequencyApiModel{
			Schedule:       *task.Schedule,
			StartDate:      task.StartDate,
			TimeZoneOffset: task.TimeZoneOffset,
			RecurringDays:  task.RecurringDays,
			CronExpression: task.CronExpression,
		},
		AlertEmail:            task.AlertEmail,
		NotificationCondition: *task.NotificationCondition,
		Type:                  task.Type,
		Properties:            task.Properties,
	})
	require.NoError(t, err)

	received := fake.received()
	require.Len(t, received, 2)
	assert.JSONEq(t, cloudTaskUpdateRequestBody, received[1].Body)
}

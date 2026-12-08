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
	"net/http"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
)

func taskFrequencyToApiModelCloud(f TaskFrequencyApiModel) sonatyperepoCloud.FrequencyXO {
	return sonatyperepoCloud.FrequencyXO{
		Schedule:       f.Schedule,
		StartDate:      f.StartDate,
		TimeZoneOffset: f.TimeZoneOffset,
		RecurringDays:  f.RecurringDays,
		CronExpression: f.CronExpression,
	}
}

func taskApiModelFromCloud(api *sonatyperepoCloud.TaskXO) *TaskApiModel {
	if api == nil {
		return nil
	}
	m := &TaskApiModel{
		Id:                    api.Id,
		Name:                  api.Name,
		Type:                  api.Type,
		Enabled:               api.Enabled,
		AlertEmail:            api.AlertEmail,
		NotificationCondition: api.NotificationCondition,
		Schedule:              api.Schedule,
		TimeZoneOffset:        api.TimeZoneOffset,
		RecurringDays:         api.RecurringDays,
		CronExpression:        api.CronExpression,
		Properties:            api.Properties,
	}
	if api.StartDate != nil {
		unix := api.StartDate.Unix()
		m.StartDate = &unix
	}
	return m
}

// Compile-time check that the Cloud adapter implements the whole interface.
var _ TaskService = (*taskServiceCloud)(nil)

// taskServiceCloud implements TaskService against the Sonatype Nexus Repository Cloud API client. The Cloud
// Tasks API has the same operations and the same task, create and frequency fields as V397, so
// this adapter maps fields directly, like taskServiceV397. Two differences matter here:
//   - The update body has no type, so TaskUpdateApiModel.Type is never sent on Cloud. The model
//     layer does not set it on update anyway.
//   - The task type is passed through unchanged. The Cloud client models it as a free-form
//     string, not a list of the types Cloud offers, so this adapter does not check it; whether
//     Cloud accepts a type is up to the API.
type taskServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

func (s *taskServiceCloud) ListTasks(ctx context.Context) ([]TaskApiModel, *http.Response, error) {
	apiResponse, httpResponse, err := s.client.TasksAPI.ListTasks(ctx).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	tasks := make([]TaskApiModel, 0, len(apiResponse.Items))
	for i := range apiResponse.Items {
		tasks = append(tasks, *taskApiModelFromCloud(&apiResponse.Items[i]))
	}
	return tasks, httpResponse, nil
}

func (s *taskServiceCloud) GetTaskById(ctx context.Context, id string) (*TaskApiModel, *http.Response, error) {
	apiResponse, httpResponse, err := s.client.TasksAPI.GetTasks(ctx, id).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	return taskApiModelFromCloud(apiResponse), httpResponse, nil
}

func (s *taskServiceCloud) CreateTask(ctx context.Context, plan *TaskCreateApiModel) (*TaskApiModel, *http.Response, error) {
	body := sonatyperepoCloud.TaskTemplateXO{
		Name:                  plan.Name,
		Enabled:               plan.Enabled,
		Frequency:             taskFrequencyToApiModelCloud(plan.Frequency),
		AlertEmail:            plan.AlertEmail,
		NotificationCondition: plan.NotificationCondition,
		Type:                  plan.Type,
		Properties:            plan.Properties,
	}
	apiResponse, httpResponse, err := s.client.TasksAPI.CreateTasks(ctx).TaskTemplateXO(body).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	return taskApiModelFromCloud(apiResponse), httpResponse, nil
}

// UpdateTask sends every field of plan except Type: the Cloud update body (UpdateTaskTemplateXO)
// has no type field.
func (s *taskServiceCloud) UpdateTask(ctx context.Context, id string, plan *TaskUpdateApiModel) (*http.Response, error) {
	body := sonatyperepoCloud.UpdateTaskTemplateXO{
		Name:                  plan.Name,
		Enabled:               plan.Enabled,
		Frequency:             taskFrequencyToApiModelCloud(plan.Frequency),
		AlertEmail:            plan.AlertEmail,
		NotificationCondition: plan.NotificationCondition,
		Properties:            plan.Properties,
	}
	return s.client.TasksAPI.UpdateTasks(ctx, id).UpdateTaskTemplateXO(body).Execute()
}

func (s *taskServiceCloud) DeleteTaskById(ctx context.Context, id string) (*http.Response, error) {
	return s.client.TasksAPI.DeleteTasks(ctx, id).Execute()
}

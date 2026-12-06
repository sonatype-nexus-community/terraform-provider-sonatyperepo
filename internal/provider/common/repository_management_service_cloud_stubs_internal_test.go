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
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCloudNotYetImplemented(t *testing.T) {
	tests := []struct {
		format         string
		repositoryType string
		expected       string
	}{
		{"Alpine", "group", "Alpine group repositories are not yet implemented for Nexus Repository Cloud"},
		{"Maven", "proxy", "Maven proxy repositories are not yet implemented for Nexus Repository Cloud"},
		{"Git LFS", "hosted", "Git LFS hosted repositories are not yet implemented for Nexus Repository Cloud"},
	}
	for _, tc := range tests {
		t.Run(tc.expected, func(t *testing.T) {
			err := cloudNotYetImplemented(tc.format, tc.repositoryType)
			assert.EqualError(t, err, tc.expected)
			assert.ErrorIs(t, err, errCloudNotYetImplemented)
		})
	}
}

// cloudMethodTestArgument returns the zero value of t, except that a request with group
// attributes gets one member name. The Cloud API requires group.memberNames, so a group request
// without one is rejected before it is sent and could never show that a method reaches the API.
func cloudMethodTestArgument(t reflect.Type) reflect.Value {
	v := reflect.New(t).Elem()
	if t.Kind() != reflect.Struct {
		return v
	}
	group := v.FieldByName("Group")
	if !group.IsValid() || group.Kind() != reflect.Struct {
		return v
	}
	if members := group.FieldByName("MemberNames"); members.IsValid() && members.Type() == reflect.TypeOf([]string(nil)) {
		members.Set(reflect.ValueOf([]string{"example-member"}))
	}
	return v
}

// TestRepositoryManagementServiceCloudMethods calls every RepositoryManagementService method on
// the Cloud adapter against a fake server that answers 404. A method that is not implemented yet
// must fail with errCloudNotYetImplemented, return nothing else and send no request. Every other
// method must reach the API and hand back its response. It needs no change as formats are
// implemented; mustBeImplemented only stops the methods implemented so far from regressing.
func TestRepositoryManagementServiceCloudMethods(t *testing.T) {
	mustBeImplemented := map[string]bool{
		"DeleteRepository":             true,
		"ListRepositories":             true,
		"CreateDockerGroupRepository":  true,
		"GetDockerGroupRepository":     true,
		"UpdateDockerGroupRepository":  true,
		"CreateDockerHostedRepository": true,
		"GetDockerHostedRepository":    true,
		"UpdateDockerHostedRepository": true,
		"CreateDockerProxyRepository":  true,
		"GetDockerProxyRepository":     true,
		"UpdateDockerProxyRepository":  true,
		"CreateMavenHostedRepository":  true,
		"GetMavenHostedRepository":     true,
		"UpdateMavenHostedRepository":  true,
		"CreateOciGroupRepository":     true,
		"GetOciGroupRepository":        true,
		"UpdateOciGroupRepository":     true,
		"CreateOciHostedRepository":    true,
		"GetOciHostedRepository":       true,
		"UpdateOciHostedRepository":    true,
		"CreateOciProxyRepository":     true,
		"GetOciProxyRepository":        true,
		"UpdateOciProxyRepository":     true,
	}

	serviceType := reflect.TypeOf((*RepositoryManagementService)(nil)).Elem()
	contextType := reflect.TypeOf((*context.Context)(nil)).Elem()
	httpResponseType := reflect.TypeOf((*http.Response)(nil))

	for name := range mustBeImplemented {
		_, ok := serviceType.MethodByName(name)
		require.True(t, ok, "%s is not a RepositoryManagementService method", name)
	}

	for i := 0; i < serviceType.NumMethod(); i++ {
		method := serviceType.Method(i)
		t.Run(method.Name, func(t *testing.T) {
			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusNotFound, `{}`
			})

			args := make([]reflect.Value, method.Type.NumIn())
			for j := range args {
				if in := method.Type.In(j); in == contextType {
					args[j] = reflect.ValueOf(context.Background())
				} else {
					args[j] = cloudMethodTestArgument(in)
				}
			}
			results := reflect.ValueOf(service).MethodByName(method.Name).Call(args)

			err, _ := results[len(results)-1].Interface().(error)
			require.Error(t, err)

			if errors.Is(err, errCloudNotYetImplemented) {
				assert.False(t, mustBeImplemented[method.Name], "%s must not be a stub", method.Name)
				for _, result := range results[:len(results)-1] {
					assert.True(t, result.IsNil(), "a stub returns nothing but its error")
				}
				assert.Empty(t, fake.received(), "a stub must not call the API")
				return
			}

			assert.NotEmpty(t, fake.received(), "an implemented method must call the API")
			for _, result := range results {
				if result.Type() == httpResponseType {
					require.False(t, result.IsNil(), "an implemented method returns the HTTP response")
					assert.Equal(t, http.StatusNotFound, result.Interface().(*http.Response).StatusCode)
				}
			}
		})
	}
}

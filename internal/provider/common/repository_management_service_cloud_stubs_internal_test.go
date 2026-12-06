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

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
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

// emptyRequestValue returns the zero value of t with every nil slice in it, including those of
// nested structs, set to an empty slice. That is the shape of request the model layer builds: it
// always sets lists such as a group's member names, even when they are empty. The V382 types
// leave a nil list out of the request body, and the Cloud types reject a group body without
// memberNames before it is sent, so a plain zero value would never reach the API.
func emptyRequestValue(t reflect.Type) reflect.Value {
	v := reflect.New(t).Elem()
	setEmptySlices(v)
	return v
}

// setEmptySlices sets every settable nil slice in v, including those of nested structs, to an
// empty slice. Pointers are left nil.
func setEmptySlices(v reflect.Value) {
	switch v.Kind() {
	case reflect.Slice:
		if v.IsNil() && v.CanSet() {
			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			setEmptySlices(v.Field(i))
		}
	}
}

func TestEmptyRequestValue(t *testing.T) {
	request := emptyRequestValue(reflect.TypeOf(sonatyperepoV382.ConanGroupRepositoryApiRequest{})).Interface().(sonatyperepoV382.ConanGroupRepositoryApiRequest)
	assert.NotNil(t, request.Group.MemberNames)
	assert.Empty(t, request.Group.MemberNames)
	assert.Nil(t, request.Group.WritableMember, "pointers stay nil")
	assert.Empty(t, request.Name)

	firewallMode := emptyRequestValue(reflect.TypeOf((*FirewallMode)(nil)))
	assert.True(t, firewallMode.IsNil(), "pointers stay nil")
}

// TestRepositoryManagementServiceCloudMethods calls every RepositoryManagementService method on
// the Cloud adapter against a fake server that answers 404, with empty requests (see
// emptyRequestValue). A method that is not implemented yet must fail with
// errCloudNotYetImplemented, return nothing else and send no request. Every other method must
// reach the API and hand back its response. It needs no change as formats are implemented;
// mustBeImplemented only stops the methods implemented so far from regressing.
func TestRepositoryManagementServiceCloudMethods(t *testing.T) {
	mustBeImplemented := map[string]bool{
		"DeleteRepository":              true,
		"ListRepositories":              true,
		"CreateComposerProxyRepository": true,
		"GetComposerProxyRepository":    true,
		"UpdateComposerProxyRepository": true,
		"CreateConanGroupRepository":    true,
		"GetConanGroupRepository":       true,
		"UpdateConanGroupRepository":    true,
		"CreateConanHostedRepository":   true,
		"GetConanHostedRepository":      true,
		"UpdateConanHostedRepository":   true,
		"CreateConanProxyRepository":    true,
		"GetConanProxyRepository":       true,
		"UpdateConanProxyRepository":    true,
		"CreateCondaProxyRepository":    true,
		"GetCondaProxyRepository":       true,
		"UpdateCondaProxyRepository":    true,
		"CreateGitlfsHostedRepository":  true,
		"GetGitlfsHostedRepository":     true,
		"UpdateGitlfsHostedRepository":  true,
		"CreateGoGroupRepository":       true,
		"GetGoGroupRepository":          true,
		"UpdateGoGroupRepository":       true,
		"CreateGoHostedRepository":      true,
		"GetGoHostedRepository":         true,
		"UpdateGoHostedRepository":      true,
		"CreateGoProxyRepository":       true,
		"GetGoProxyRepository":          true,
		"UpdateGoProxyRepository":       true,
		"CreateHelmGroupRepository":     true,
		"GetHelmGroupRepository":        true,
		"UpdateHelmGroupRepository":     true,
		"CreateHelmHostedRepository":    true,
		"GetHelmHostedRepository":       true,
		"UpdateHelmHostedRepository":    true,
		"CreateHelmProxyRepository":     true,
		"GetHelmProxyRepository":        true,
		"UpdateHelmProxyRepository":     true,
		"CreateMavenHostedRepository":   true,
		"GetMavenHostedRepository":      true,
		"UpdateMavenHostedRepository":   true,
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
					args[j] = emptyRequestValue(in)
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

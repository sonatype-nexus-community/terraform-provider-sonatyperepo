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
	"regexp"
	"strings"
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
		{"Alpine", "group", "Alpine group repositories are not yet implemented for Sonatype Nexus Repository Cloud"},
		{"Maven", "proxy", "Maven proxy repositories are not yet implemented for Sonatype Nexus Repository Cloud"},
		{"Git LFS", "hosted", "Git LFS hosted repositories are not yet implemented for Sonatype Nexus Repository Cloud"},
	}
	for _, tc := range tests {
		t.Run(tc.expected, func(t *testing.T) {
			err := cloudNotYetImplemented(tc.format, tc.repositoryType)
			assert.EqualError(t, err, tc.expected)
			assert.ErrorIs(t, err, errCloudNotYetImplemented)
		})
	}
}

// TestRepositoryManagementServiceCloudMethods calls every RepositoryManagementService method on
// the Cloud adapter, with zero arguments (see cloudTestArgument), against a fake server
// that answers 404. A method that is not implemented yet must fail with
// errCloudNotYetImplemented, return nothing else and send no request. Every other method must
// reach the API and hand back its response. It needs no change as formats are implemented;
// mustBeImplemented and implementedFormats only stop the methods implemented so far from
// regressing.
func TestRepositoryManagementServiceCloudMethods(t *testing.T) {
	mustBeImplemented := map[string]bool{
		"DeleteRepository": true,
		"ListRepositories": true,
	}

	// implementedFormats are the formats whose every group, hosted and proxy method is
	// implemented for Sonatype Nexus Repository Cloud, named as in the RepositoryManagementService methods.
	implementedFormats := []string{
		"Alpine", "Ansiblegalaxy", "Apt", "Cargo", "Cocoapods",
		"Composer", "Conan", "Conda", "Docker", "Gitlfs", "Go", "Helm", "Huggingface", "Maven",
		"Npm", "Nuget", "Oci", "P2", "Pub", "Pypi", "R", "Raw", "Rubygems", "Swift", "Terraform", "Yum",
	}
	formatMethod := regexp.MustCompile(`^(?:Create|Get|Update)(` + strings.Join(implementedFormats, "|") + `)(?:Group|Hosted|Proxy)Repository$`)

	serviceType := reflect.TypeOf((*RepositoryManagementService)(nil)).Elem()
	contextType := reflect.TypeOf((*context.Context)(nil)).Elem()
	httpResponseType := reflect.TypeOf((*http.Response)(nil))

	for name := range mustBeImplemented {
		_, ok := serviceType.MethodByName(name)
		require.True(t, ok, "%s is not a RepositoryManagementService method", name)
	}
	formatsFound := map[string]bool{}
	for i := 0; i < serviceType.NumMethod(); i++ {
		if match := formatMethod.FindStringSubmatch(serviceType.Method(i).Name); match != nil {
			mustBeImplemented[match[0]] = true
			formatsFound[match[1]] = true
		}
	}
	for _, format := range implementedFormats {
		require.True(t, formatsFound[format], "%s is not a format RepositoryManagementService has methods for", format)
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
					args[j] = cloudTestArgument(in)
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

// TestRepositoryManagementServiceCloudGetWithoutBody calls every Get<Format><Type>Repository
// method of the Cloud adapter against a fake server that answers 200 with no body, for which the
// Cloud client returns no repository and no error. Each must fail with
// errCloudNoRepositoryInResponse rather than dereference the missing repository, return no
// repository or firewall mode, and hand back the response.
func TestRepositoryManagementServiceCloudGetWithoutBody(t *testing.T) {
	getMethod := regexp.MustCompile(`^Get[A-Za-z0-9]+(?:Group|Hosted|Proxy)Repository$`)
	serviceType := reflect.TypeOf((*RepositoryManagementService)(nil)).Elem()
	contextType := reflect.TypeOf((*context.Context)(nil)).Elem()
	httpResponseType := reflect.TypeOf((*http.Response)(nil))

	tested := 0
	for i := 0; i < serviceType.NumMethod(); i++ {
		method := serviceType.Method(i)
		if !getMethod.MatchString(method.Name) {
			continue
		}
		tested++
		t.Run(method.Name, func(t *testing.T) {
			require.Equal(t, 2, method.Type.NumIn())
			require.Equal(t, contextType, method.Type.In(0))
			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, ``
			})

			results := reflect.ValueOf(service).MethodByName(method.Name).Call([]reflect.Value{
				reflect.ValueOf(context.Background()), reflect.ValueOf("example"),
			})

			err, _ := results[len(results)-1].Interface().(error)
			require.ErrorIs(t, err, errCloudNoRepositoryInResponse)
			assert.Len(t, fake.received(), 1, "the method calls the API once")
			for _, result := range results[:len(results)-1] {
				if result.Type() == httpResponseType {
					require.False(t, result.IsNil(), "the HTTP response is handed back")
					assert.Equal(t, http.StatusOK, result.Interface().(*http.Response).StatusCode)
					continue
				}
				assert.True(t, result.IsNil(), "no repository or firewall mode is returned")
			}
		})
	}
	assert.NotZero(t, tested, "no Get method found")
}

// cloudTestArgument returns the zero value of t, except that every slice reachable without
// following a pointer is empty rather than nil. The model layer builds request bodies that way
// (group.memberNames is always sent, for example), and the Cloud client rejects a body that
// lacks a required list before any request is made.
func cloudTestArgument(t reflect.Type) reflect.Value {
	v := reflect.New(t).Elem()
	setEmptySlices(v)
	return v
}

func setEmptySlices(v reflect.Value) {
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if field := v.Field(i); field.CanSet() {
				setEmptySlices(field)
			}
		}
	case reflect.Slice:
		if v.IsNil() {
			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
		}
	}
}

func TestCloudTestArgument(t *testing.T) {
	type nested struct {
		Names []string
	}
	type body struct {
		Name     string
		Group    nested
		Optional *nested
		Labels   []string
		hidden   []string
	}

	got := cloudTestArgument(reflect.TypeOf(body{})).Interface().(body)

	assert.Empty(t, got.Name)
	assert.Equal(t, []string{}, got.Group.Names, "a nested slice is empty, not nil")
	assert.Equal(t, []string{}, got.Labels, "a top-level slice is empty, not nil")
	assert.Nil(t, got.Optional, "pointers stay nil")
	assert.Nil(t, got.hidden, "unexported fields are left alone")
	assert.Nil(t, cloudTestArgument(reflect.TypeOf((*FirewallMode)(nil))).Interface(), "a pointer argument stays nil")
	assert.Empty(t, cloudTestArgument(reflect.TypeOf("")).Interface(), "a string argument stays empty")
}

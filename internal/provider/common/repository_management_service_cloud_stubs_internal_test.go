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

// TestRepositoryManagementServiceCloudMethods calls every RepositoryManagementService method on
// the Cloud adapter against a fake server that answers 404. A method that is not implemented yet
// must fail with errCloudNotYetImplemented, return nothing else and send no request. Every other
// method must reach the API and hand back its response. It needs no change as formats are
// implemented; mustBeImplemented only stops the methods implemented so far from regressing.
func TestRepositoryManagementServiceCloudMethods(t *testing.T) {
	mustBeImplemented := map[string]bool{
		"DeleteRepository":            true,
		"ListRepositories":            true,
		"CreateMavenHostedRepository": true,
		"GetMavenHostedRepository":    true,
		"UpdateMavenHostedRepository": true,

		// Alpine, Ansible Galaxy, APT, Cargo and CocoaPods: every type the interface declares.
		"CreateAlpineGroupRepository":         true,
		"GetAlpineGroupRepository":            true,
		"UpdateAlpineGroupRepository":         true,
		"CreateAlpineHostedRepository":        true,
		"GetAlpineHostedRepository":           true,
		"UpdateAlpineHostedRepository":        true,
		"CreateAlpineProxyRepository":         true,
		"GetAlpineProxyRepository":            true,
		"UpdateAlpineProxyRepository":         true,
		"CreateAnsiblegalaxyGroupRepository":  true,
		"GetAnsiblegalaxyGroupRepository":     true,
		"UpdateAnsiblegalaxyGroupRepository":  true,
		"CreateAnsiblegalaxyHostedRepository": true,
		"GetAnsiblegalaxyHostedRepository":    true,
		"UpdateAnsiblegalaxyHostedRepository": true,
		"CreateAnsiblegalaxyProxyRepository":  true,
		"GetAnsiblegalaxyProxyRepository":     true,
		"UpdateAnsiblegalaxyProxyRepository":  true,
		"CreateAptHostedRepository":           true,
		"GetAptHostedRepository":              true,
		"UpdateAptHostedRepository":           true,
		"CreateAptProxyRepository":            true,
		"GetAptProxyRepository":               true,
		"UpdateAptProxyRepository":            true,
		"CreateCargoGroupRepository":          true,
		"GetCargoGroupRepository":             true,
		"UpdateCargoGroupRepository":          true,
		"CreateCargoHostedRepository":         true,
		"GetCargoHostedRepository":            true,
		"UpdateCargoHostedRepository":         true,
		"CreateCargoProxyRepository":          true,
		"GetCargoProxyRepository":             true,
		"UpdateCargoProxyRepository":          true,
		"CreateCocoapodsProxyRepository":      true,
		"GetCocoapodsProxyRepository":         true,
		"UpdateCocoapodsProxyRepository":      true,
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

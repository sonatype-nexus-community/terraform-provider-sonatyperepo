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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	// CLOUD_ABSENT_BLOB_STORE_NAME is the BlobStoreName of every V382 storage attribute read from
	// Sonatype Nexus Repository Cloud. The Cloud API has no blob store API, and its repositories have no
	// storage.blobStoreName at all; see cloudReadBridge. The empty string is used because it can
	// never be mistaken for a real blob store (Nexus Repository always reports the blob store a
	// repository uses, and a blob store name cannot be empty), and because it is what a null
	// blob_store_name in Terraform state becomes through types.String.ValueString(), so a null
	// value round-trips unchanged. Use IsAbsentBlobStoreName rather than comparing to it directly.
	CLOUD_ABSENT_BLOB_STORE_NAME string = ""

	// blobStoreNameJSONKey is the JSON key of the blob store name on the V382 storage attribute types.
	blobStoreNameJSONKey = "blobStoreName"
)

// errCloudNotYetImplemented is wrapped by every RepositoryManagementService method the Cloud
// adapter does not implement yet, so callers and tests can recognise it with errors.Is.
var errCloudNotYetImplemented = errors.New("not yet implemented for Sonatype Nexus Repository Cloud")

// errCloudNoRepositoryInResponse is the error of a Get method of the Cloud adapter whose request
// succeeded with a response that has no body (see cloudRepositoryRead).
var errCloudNoRepositoryInResponse = errors.New("the response from Sonatype Nexus Repository Cloud has no repository in its body")

// cloudRepositoryRead passes through what a Cloud client repository Get call returned, except that
// a call that succeeded without a repository fails with errCloudNoRepositoryInResponse. The Cloud
// client returns no repository and no error for a successful response with no body, which the Get
// methods would otherwise dereference (for example to read the firewall mode of a proxy). Every
// Get method wraps its call in it: apiCloud, httpResponse, err := cloudRepositoryRead(...Execute()).
func cloudRepositoryRead[T any](apiCloud *T, httpResponse *http.Response, err error) (*T, *http.Response, error) {
	if err == nil && apiCloud == nil {
		return nil, httpResponse, errCloudNoRepositoryInResponse
	}
	return apiCloud, httpResponse, err
}

// Compile-time check that the Cloud adapter implements the whole interface. Methods that are
// not implemented yet live in the repository_management_service_cloud_*_stubs.go files, one per
// format, which are deleted as each format is implemented.
var _ RepositoryManagementService = (*repositoryManagementServiceCloud)(nil)

// repositoryManagementServiceCloud implements RepositoryManagementService against the Sonatype Nexus
// Repository Cloud API client. Like the V395 and V397 adapters, it bridges to and from V382
// shapes via JSON, because the internal/provider/model package's mapping methods are written in
// terms of V382 types. Cloud differs from every on-premise generation in two ways that matter
// here:
//   - The Cloud API has no blob stores. Repository responses have no storage.blobStoreName,
//     which the V382 types require, so reads must go through cloudReadBridge, never jsonBridge.
//   - Some attributes are absent from Cloud's API (for example maven.contentDisposition). Writes
//     go through cloudWriteBridge, which drops them; reads leave the V382 field at its zero value.
//
// Per-format methods live in their own repository_management_service_cloud_<format>.go files;
// see repository_management_service_cloud_maven.go for the pattern.
type repositoryManagementServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

func (s *repositoryManagementServiceCloud) DeleteRepository(ctx context.Context, repositoryName string) (*http.Response, error) {
	return s.client.RepositoryManagementAPI.DeleteRepositories(ctx, repositoryName).Execute()
}

func (s *repositoryManagementServiceCloud) ListRepositories(ctx context.Context) ([]sonatyperepoV382.RepositoryXO, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.RepositoryManagementAPI.GetAllRepositories(ctx).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result []sonatyperepoV382.RepositoryXO
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return result, httpResponse, nil
}

// cloudNotYetImplemented returns the error for a repository format and type the Cloud adapter
// does not implement yet, for example "Alpine group repositories are not yet implemented for
// Sonatype Nexus Repository Cloud".
func cloudNotYetImplemented(format string, repositoryType string) error {
	return fmt.Errorf("%s %s repositories are %w", format, repositoryType, errCloudNotYetImplemented)
}

// IsAbsentBlobStoreName reports whether blobStoreName, as found on a V382 storage attribute
// returned by RepositoryManagementService, means the repository has no blob store name: it
// was read from Sonatype Nexus Repository Cloud, whose API has no blob stores. The model layer should map
// such a value to a null blob_store_name rather than store it. On-premise reads never match,
// because Nexus Repository always reports the blob store a repository uses.
func IsAbsentBlobStoreName(blobStoreName string) bool {
	return blobStoreName == CLOUD_ABSENT_BLOB_STORE_NAME
}

// cloudReadBridge converts a Cloud API client response into the equivalent V382 type, like
// jsonBridge, but first sets blobStoreName to CLOUD_ABSENT_BLOB_STORE_NAME in every JSON object
// whose V382 type declares it. The V382 storage attribute types (StorageAttributes,
// HostedStorageAttributes, DockerHostedStorageAttributes) list blobStoreName as a required
// property and reject a body without it ("no value given for required property
// blobStoreName"); Cloud never sends it. The key is set even if a response does carry a value:
// the Cloud API has no blob stores, so a repository read from it never names one. Use it for
// repository responses only.
func cloudReadBridge(src, dst any) error {
	b, err := json.Marshal(src)
	if err != nil {
		return err
	}
	dstType := reflect.TypeOf(dst)
	marked, err := setAbsentBlobStoreNames(b, dstType)
	if err != nil {
		return err
	}
	pruned, err := pruneUnknownJSONFields(marked, dstType)
	if err != nil {
		return err
	}
	return json.Unmarshal(pruned, dst)
}

// cloudWriteBridge converts a V382 request into the equivalent Cloud API client request type.
// It is jsonBridge, which already drops every field the Cloud type does not declare, including
// storage.blobStoreName and maven.contentDisposition, so neither is ever sent to Cloud. Cloud
// adapters use it, rather than jsonBridge, so that any later Cloud-only write fix has one home.
//
// One such fix is applied first: a list the Cloud type requires but the V382 request leaves out
// because it is empty is sent as an empty list (see setMissingRequiredLists). Without it, a group
// repository with no member_names fails before anything is sent, because the V382 types omit an
// empty group.memberNames and the Cloud types reject a group without one ("no value given for
// required property memberNames").
func cloudWriteBridge(src, dst any) error {
	b, err := json.Marshal(src)
	if err != nil {
		return err
	}
	filled, err := setMissingRequiredLists(b, reflect.TypeOf(dst))
	if err != nil {
		return err
	}
	return jsonBridge(filled, dst)
}

// setMissingRequiredLists adds an empty list for every list field that the destination struct
// type (t) requires but the JSON object leaves out, at every nesting level. The generated Cloud
// types mark a required property by leaving omitempty off its json tag. It walks the JSON the
// same way setAbsentBlobStoreNames does; types it can't reason about (maps, interfaces, scalars)
// are passed through unchanged, and keys t does not declare are left for jsonBridge to prune.
func setMissingRequiredLists(raw json.RawMessage, t reflect.Type) (json.RawMessage, error) {
	t = indirect(t)
	if t == nil {
		return raw, nil
	}

	// A JSON null stays null, so a missing optional object is not turned into one.
	if trimmed := bytes.TrimSpace(raw); string(trimmed) == "null" {
		return raw, nil
	}

	if elemType, ok := nullableElemType(t); ok {
		return setMissingRequiredLists(raw, elemType)
	}

	switch t.Kind() {
	case reflect.Struct:
		return setMissingRequiredListsInStruct(raw, t)
	case reflect.Slice, reflect.Array:
		var arr []json.RawMessage
		if err := json.Unmarshal(raw, &arr); err != nil {
			return raw, nil
		}
		for i, v := range arr {
			filled, err := setMissingRequiredLists(v, t.Elem())
			if err != nil {
				return nil, err
			}
			arr[i] = filled
		}
		return json.Marshal(arr)
	default:
		return raw, nil
	}
}

// setMissingRequiredListsInStruct applies setMissingRequiredLists to every field of a JSON object
// that t declares, then adds an empty list for each required list field of t (embedded fields
// aside: the generated Cloud types embed none) the object is missing. Not a JSON object is left
// for the real unmarshal to accept or reject.
func setMissingRequiredListsInStruct(raw json.RawMessage, t reflect.Type) (json.RawMessage, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return raw, nil
	}
	known := jsonFieldTypes(t)
	for key, val := range obj {
		fieldType, ok := known[key]
		if !ok {
			continue
		}
		filled, err := setMissingRequiredLists(val, fieldType)
		if err != nil {
			return nil, err
		}
		obj[key] = filled
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Anonymous || !f.IsExported() || f.Type.Kind() != reflect.Slice || strings.Contains(f.Tag.Get("json"), ",omitempty") {
			continue
		}
		name, ok := jsonFieldName(f)
		if !ok {
			continue
		}
		if _, exists := obj[name]; !exists {
			obj[name] = json.RawMessage("[]")
		}
	}
	return json.Marshal(obj)
}

// setAbsentBlobStoreNames sets blobStoreName to CLOUD_ABSENT_BLOB_STORE_NAME in every JSON
// object whose destination struct type (t) declares that key, at every nesting level. It walks
// the JSON the same way pruneUnknownJSONFields does; types it can't reason about (maps,
// interfaces, scalars) are passed through unchanged.
func setAbsentBlobStoreNames(raw json.RawMessage, t reflect.Type) (json.RawMessage, error) {
	t = indirect(t)
	if t == nil {
		return raw, nil
	}

	// A JSON null stays null, so a missing optional object is not turned into one.
	if trimmed := bytes.TrimSpace(raw); string(trimmed) == "null" {
		return raw, nil
	}

	if elemType, ok := nullableElemType(t); ok {
		return setAbsentBlobStoreNames(raw, elemType)
	}

	switch t.Kind() {
	case reflect.Struct:
		return setAbsentBlobStoreNamesInStruct(raw, t)
	case reflect.Slice, reflect.Array:
		var arr []json.RawMessage
		if err := json.Unmarshal(raw, &arr); err != nil {
			return raw, nil
		}
		for i, v := range arr {
			marked, err := setAbsentBlobStoreNames(v, t.Elem())
			if err != nil {
				return nil, err
			}
			arr[i] = marked
		}
		return json.Marshal(arr)
	default:
		return raw, nil
	}
}

// setAbsentBlobStoreNamesInStruct applies setAbsentBlobStoreNames to every field of a JSON
// object that t declares, then sets blobStoreName if t declares it. Not a JSON object is left
// for the real unmarshal to accept or reject.
func setAbsentBlobStoreNamesInStruct(raw json.RawMessage, t reflect.Type) (json.RawMessage, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return raw, nil
	}
	known := jsonFieldTypes(t)
	for key, val := range obj {
		fieldType, ok := known[key]
		if !ok {
			continue
		}
		marked, err := setAbsentBlobStoreNames(val, fieldType)
		if err != nil {
			return nil, err
		}
		obj[key] = marked
	}
	if _, ok := known[blobStoreNameJSONKey]; ok {
		absent, err := json.Marshal(CLOUD_ABSENT_BLOB_STORE_NAME)
		if err != nil {
			return nil, err
		}
		obj[blobStoreNameJSONKey] = absent
	}
	return json.Marshal(obj)
}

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
	"fmt"
	"net/http"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
)

// errCloudClusterStatusUnsupported is returned by statusServiceCloud.ClusterNodeCount. The Sonatype Nexus
// Repository Cloud API has no cluster status checks endpoint, so there is no node count to read.
// Provider bootstrap does not ask for one in Cloud mode and assumes a single node (see
// SonatypeDataSourceData.ClusterNodeCount).
var errCloudClusterStatusUnsupported = fmt.Errorf("cluster status checks are %w", errCloudUnsupported)

// Compile-time check that the Cloud adapter implements the whole interface.
var _ StatusService = (*statusServiceCloud)(nil)

// statusServiceCloud implements StatusService against the Sonatype Nexus Repository Cloud API client. It
// differs from the on-premise adapters in two ways:
//   - ClusterNodeCount always fails with errCloudClusterStatusUnsupported and
//     cloudUnsupportedResponse, without calling the API: Cloud has no cluster status checks
//     endpoint.
//   - IsWritable calls the same writable status endpoint, but on Cloud it is a liveness check
//     only: it answers 200 while the service is answering requests, and does not check that
//     the server can read or write.
type statusServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

func (s *statusServiceCloud) ClusterNodeCount(_ context.Context) (int, *http.Response, error) {
	return 0, cloudUnsupportedResponse(), errCloudClusterStatusUnsupported
}

func (s *statusServiceCloud) IsWritable(ctx context.Context) (*http.Response, error) {
	return s.client.StatusAPI.ListStatusWritable(ctx).Execute()
}

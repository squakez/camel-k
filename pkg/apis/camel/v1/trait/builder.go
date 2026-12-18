/*
Licensed to the Apache Software Foundation (ASF) under one or more
contributor license agreements.  See the NOTICE file distributed with
this work for additional information regarding copyright ownership.
The ASF licenses this file to You under the Apache License, Version 2.0
(the "License"); you may not use this file except in compliance with
the License.  You may obtain a copy of the License at

   http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package trait

// No longer in use.
//
// +camel-k:trait=builder.
// +camel-k:internal.

//nolint:godoclint
type DeprecatedBuilderTrait struct {
	PlatformBaseTrait       `json:",inline" property:",squash"`
	DeprecatedVerbose       *bool             `json:"verbose,omitempty" property:"verbose"`
	Properties              []string          `json:"properties,omitempty" property:"properties"`
	DeprecatedStrategy      string            `json:"strategy,omitempty" property:"strategy"`
	BaseImage               string            `json:"baseImage,omitempty" property:"base-image"`
	IncrementalImageBuild   *bool             `json:"incrementalImageBuild,omitempty" property:"incremental-image-build"`
	DeprecatedOrderStrategy string            `json:"orderStrategy,omitempty" property:"order-strategy"`
	DeprecatedRequestCPU    string            `json:"requestCPU,omitempty" property:"request-cpu"`
	DeprecatedRequestMemory string            `json:"requestMemory,omitempty" property:"request-memory"`
	DeprecatedLimitCPU      string            `json:"limitCPU,omitempty" property:"limit-cpu"`
	DeprecatedLimitMemory   string            `json:"limitMemory,omitempty" property:"limit-memory"`
	DeprecatedMavenProfiles []string          `json:"mavenProfiles,omitempty" property:"maven-profiles"`
	DeprecatedTasks         []string          `json:"tasks,omitempty" property:"tasks"`
	DeprecatedTasksFilter   string            `json:"tasksFilter,omitempty" property:"tasks-filter"`
	TasksRequestCPU         []string          `json:"tasksRequestCPU,omitempty" property:"tasks-request-cpu"`
	TasksRequestMemory      []string          `json:"tasksRequestMemory,omitempty" property:"tasks-request-memory"`
	TasksLimitCPU           []string          `json:"tasksLimitCPU,omitempty" property:"tasks-limit-cpu"`
	TasksLimitMemory        []string          `json:"tasksLimitMemory,omitempty" property:"tasks-limit-memory"`
	NodeSelector            map[string]string `json:"nodeSelector,omitempty" property:"node-selector"`
	Annotations             map[string]string `json:"annotations,omitempty" property:"annotations"`
	ImagePlatforms          []string          `json:"platforms,omitempty" property:"platforms"`
}

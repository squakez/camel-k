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
// +camel-k:trait=master.
// +camel-k:internal.
//
//nolint:godoclint
type DeprecatedMasterTrait struct {
	Trait                       `json:",inline" property:",squash"`
	Auto                        *bool   `json:"auto,omitempty" property:"auto"`
	IncludeDelegateDependencies *bool   `json:"includeDelegateDependencies,omitempty" property:"include-delegate-dependencies"`
	ResourceName                *string `json:"resourceName,omitempty" property:"resource-name"`
	ResourceType                *string `json:"resourceType,omitempty" property:"resource-type"`
	LabelKey                    *string `json:"labelKey,omitempty" property:"label-key"`
	LabelValue                  *string `json:"labelValue,omitempty" property:"label-value"`
}

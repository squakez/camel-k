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
// +camel-k:trait=knative.
// +camel-k:internal.
//
//nolint:godoclint
type DeprecatedKnativeTrait struct {
	Trait                `json:",inline" property:",squash"`
	Configuration        string   `json:"config,omitempty" property:"configuration"`
	ChannelSources       []string `json:"channelSources,omitempty" property:"channel-sources"`
	ChannelSinks         []string `json:"channelSinks,omitempty" property:"channel-sinks"`
	EndpointSources      []string `json:"endpointSources,omitempty" property:"endpoint-sources"`
	EndpointSinks        []string `json:"endpointSinks,omitempty" property:"endpoint-sinks"`
	EventSources         []string `json:"eventSources,omitempty" property:"event-sources"`
	EventSinks           []string `json:"eventSinks,omitempty" property:"event-sinks"`
	FilterSourceChannels *bool    `json:"filterSourceChannels,omitempty" property:"filter-source-channels"`
	SinkBinding          *bool    `json:"sinkBinding,omitempty" property:"sink-binding"`
	Auto                 *bool    `json:"auto,omitempty" property:"auto"`
	NamespaceLabel       *bool    `json:"namespaceLabel,omitempty" property:"namespace-label"`
	Filters              []string `json:"filters,omitempty" property:"filters"`
	FilterEventType      *bool    `json:"filterEventType,omitempty" property:"filter-event-type"`
}

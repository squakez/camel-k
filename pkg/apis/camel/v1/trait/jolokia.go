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
// +camel-k:trait=jolokia.
// +camel-k:internal.
//
//nolint:godoclint
type DeprecatedJolokiaTrait struct {
	Trait                      `json:",inline" property:",squash"`
	CaCert                     *string  `json:"CACert,omitempty" property:"ca-cert"`
	ClientPrincipal            []string `json:"clientPrincipal,omitempty" property:"client-principal"`
	DiscoveryEnabled           *bool    `json:"discoveryEnabled,omitempty" property:"discovery-enabled"`
	ExtendedClientCheck        *bool    `json:"extendedClientCheck,omitempty" property:"extended-client-check"`
	Host                       *string  `json:"host,omitempty" property:"host"`
	Password                   *string  `json:"password,omitempty" property:"password"`
	Port                       int32    `json:"port,omitempty" property:"port"`
	Protocol                   *string  `json:"protocol,omitempty" property:"protocol"`
	User                       *string  `json:"user,omitempty" property:"user"`
	UseSslClientAuthentication *bool    `json:"useSSLClientAuthentication,omitempty" property:"use-ssl-client-authentication"`
	Options                    []string `json:"options,omitempty" property:"options"`
}

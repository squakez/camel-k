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
// +camel-k:trait=route.
// +camel-k:internal.
//
//nolint:godoclint
type DeprecatedRouteTrait struct {
	Trait                             `json:",inline" property:",squash"`
	Annotations                       map[string]string `json:"annotations,omitempty" property:"annotations"`
	Host                              string            `json:"host,omitempty" property:"host"`
	TLSTermination                    string            `json:"tlsTermination,omitempty" property:"tls-termination"`
	TLSCertificate                    string            `json:"tlsCertificate,omitempty" property:"tls-certificate"`
	TLSCertificateSecret              string            `json:"tlsCertificateSecret,omitempty" property:"tls-certificate-secret"`
	TLSKey                            string            `json:"tlsKey,omitempty" property:"tls-key"`
	TLSKeySecret                      string            `json:"tlsKeySecret,omitempty" property:"tls-key-secret"`
	TLSCACertificate                  string            `json:"tlsCACertificate,omitempty" property:"tls-ca-certificate"`
	TLSCACertificateSecret            string            `json:"tlsCACertificateSecret,omitempty" property:"tls-ca-certificate-secret"`
	TLSDestinationCACertificate       string            `json:"tlsDestinationCACertificate,omitempty" property:"tls-destination-ca-certificate"`
	TLSDestinationCACertificateSecret string            `json:"tlsDestinationCACertificateSecret,omitempty" property:"tls-destination-ca-certificate-secret"`
	TLSInsecureEdgeTerminationPolicy  string            `json:"tlsInsecureEdgeTerminationPolicy,omitempty" property:"tls-insecure-edge-termination-policy"`
}

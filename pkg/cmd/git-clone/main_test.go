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

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseGitConfigValid(t *testing.T) {
	content := `{
		"url": "https://github.com/apache/camel-k.git",
		"branch": "main",
		"username": "custom-user"
	}`

	spec, err := parseGitConfig(content)
	require.NoError(t, err)
	assert.Equal(t, "https://github.com/apache/camel-k.git", spec.URL)
	assert.Equal(t, "main", spec.Branch)
	assert.Equal(t, "custom-user", spec.Username)
}

func TestParseGitConfigMissingURL(t *testing.T) {
	content := `{"branch": "main"}`

	_, err := parseGitConfig(content)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "URL is required")
}

func TestParseGitConfigInvalidJSON(t *testing.T) {
	_, err := parseGitConfig("invalid json")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "error parsing Git config JSON")
}

func TestParseGitConfigEmpty(t *testing.T) {
	_, err := parseGitConfig("   ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "CONF cannot be empty")
}

func TestCloneInvalidTargetDir(t *testing.T) {
	content := `{"url": "https://github.com/apache/camel-k.git"}`

	err := clone(content, "", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid target directory")
}

func TestCloneInvalidConfig(t *testing.T) {
	err := clone("{}", "/tmp/target", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "URL is required")
}

func TestSanitizePath(t *testing.T) {
	path, err := sanitizePath("  /valid/path  ")
	require.NoError(t, err)
	assert.Equal(t, "/valid/path", path)

	_, err = sanitizePath("   ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path cannot be empty")

	_, err = sanitizePath("/path/\x00/null")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path contains null byte")
}

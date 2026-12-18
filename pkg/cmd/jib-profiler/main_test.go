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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInjectProfileNoProfiles(t *testing.T) {
	input := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>sample</artifactId>
  <version>1.0.0</version>
</project>`

	result, err := injectProfile(input)
	require.NoError(t, err)
	assert.Contains(t, result, "<profiles>")
	assert.Contains(t, result, "</profiles>")
	assert.Contains(t, result, "<id>jib</id>")
	assert.Contains(t, result, "<artifactId>jib-maven-plugin</artifactId>")
	assert.True(t, strings.HasSuffix(strings.TrimSpace(result), "</project>"))
}

func TestInjectProfileExistingProfiles(t *testing.T) {
	input := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>sample</artifactId>
  <version>1.0.0</version>
  <profiles>
    <profile>
      <id>existing</id>
    </profile>
  </profiles>
</project>`

	result, err := injectProfile(input)
	require.NoError(t, err)
	assert.Contains(t, result, "<id>existing</id>")
	assert.Contains(t, result, "<id>jib</id>")
	assert.Equal(t, 1, strings.Count(result, "<profiles>"))
	assert.Equal(t, 1, strings.Count(result, "</profiles>"))
}

func TestInjectProfileDuplicateProfileID(t *testing.T) {
	input := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>sample</artifactId>
  <version>1.0.0</version>
  <profiles>
    <profile>
      <id>jib</id>
    </profile>
  </profiles>
</project>`

	_, err := injectProfile(input)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `profile with id "jib" already exists`)
}

func TestInjectProfileInvalidPOM(t *testing.T) {
	input := `<invalid>
  <test>no project tag</test>
</invalid>`

	_, err := injectProfile(input)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no </project> element found")
}

func TestProcessPOMSuccess(t *testing.T) {
	tmpDir := t.TempDir()
	pomPath := filepath.Join(tmpDir, "pom.xml")

	initialContent := `<project>
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>sample</artifactId>
</project>`

	err := os.WriteFile(pomPath, []byte(initialContent), 0644)
	require.NoError(t, err)

	err = processPOM(pomPath)
	require.NoError(t, err)

	updatedContent, err := os.ReadFile(pomPath)
	require.NoError(t, err)

	assert.Contains(t, string(updatedContent), "<id>jib</id>")
	assert.Contains(t, string(updatedContent), "<profiles>")
}

func TestProcessPOMDuplicateProfileID(t *testing.T) {
	tmpDir := t.TempDir()
	pomPath := filepath.Join(tmpDir, "pom.xml")

	initialContent := `<project>
  <modelVersion>4.0.0</modelVersion>
  <profiles>
    <profile>
      <id>jib</id>
    </profile>
  </profiles>
</project>`

	err := os.WriteFile(pomPath, []byte(initialContent), 0644)
	require.NoError(t, err)

	err = processPOM(pomPath)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `profile with id "jib" already exists`)
}

func TestProcessPOMNotFound(t *testing.T) {
	err := processPOM("/non/existent/path/pom.xml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "POM file not found")
}

func TestProcessPOMEmptyPath(t *testing.T) {
	err := processPOM("   ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path cannot be empty")
}

func TestProcessPOMNullByteInPath(t *testing.T) {
	err := processPOM("pom\x00.xml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path contains null byte")
}

func TestProcessPOMDirectoryPath(t *testing.T) {
	tmpDir := t.TempDir()
	err := processPOM(tmpDir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "is not a regular file")
}

func TestProcessPOMInvalidUTF8(t *testing.T) {
	tmpDir := t.TempDir()
	pomPath := filepath.Join(tmpDir, "pom.xml")

	invalidUTF8 := []byte{0xff, 0xfe, 0xfd}
	err := os.WriteFile(pomPath, invalidUTF8, 0644)
	require.NoError(t, err)

	err = processPOM(pomPath)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not valid UTF-8")
}

func TestProcessPOMNullByteInContent(t *testing.T) {
	tmpDir := t.TempDir()
	pomPath := filepath.Join(tmpDir, "pom.xml")

	contentWithNull := []byte("<project>\x00</project>")
	err := os.WriteFile(pomPath, contentWithNull, 0644)
	require.NoError(t, err)

	err = processPOM(pomPath)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "contains null byte")
}

func TestProcessDefaultPOM(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		_ = os.Chdir(origDir)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	initialContent := `<project>
	 <modelVersion>4.0.0</modelVersion>
	 <groupId>com.example</groupId>
	 <artifactId>sample</artifactId>
</project>`
	err = os.WriteFile("pom.xml", []byte(initialContent), 0644)
	require.NoError(t, err)

	err = processPOM(defaultPOMFile)
	require.NoError(t, err)

	updatedContent, err := os.ReadFile("pom.xml")
	require.NoError(t, err)

	assert.Contains(t, string(updatedContent), "<id>jib</id>")
}

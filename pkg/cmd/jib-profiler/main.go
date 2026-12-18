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
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	profileID  = "jib"
	maxPOMSize = 10 * 1024 * 1024 // 10 MB
	jibProfile = `    <profile>
      <id>jib</id>
      <activation>
        <activeByDefault>false</activeByDefault>
      </activation>
      <build>
        <plugins>
          <plugin>
            <groupId>com.google.cloud.tools</groupId>
            <artifactId>jib-maven-plugin</artifactId>
            <version>3.5.1</version>
            <configuration>
              <extraDirectories>
                <paths>
                  <path>
                    <from>${project.build.directory}</from>
                    <into>/deployments</into>
                    <includes>
                      <include>${project.build.finalName}.jar</include>
                    </includes>
                  </path>
                </paths>
                <permissions>
                  <permission>
                    <file>/deployments/${project.build.finalName}.jar</file>
                    <mode>644</mode>
                  </permission>
                </permissions>
              </extraDirectories>
              <container>
                <entrypoint>
                  <arg>java</arg>
                  <arg>-jar</arg>
                  <arg>/deployments/${project.build.finalName}.jar</arg>
                </entrypoint>
              </container>
            </configuration>
          </plugin>
        </plugins>
      </build>
    </profile>`
)

var profileBlockRegex = regexp.MustCompile(`(?s)<profile>.*?</profile>`)

func hasProfileID(content, id string) bool {
	profileBlocks := profileBlockRegex.FindAllString(content, -1)
	idRegex := regexp.MustCompile(`<id>\s*` + regexp.QuoteMeta(id) + `\s*</id>`)
	for _, block := range profileBlocks {
		if idRegex.MatchString(block) {
			return true
		}
	}
	return false
}

func injectProfile(content string) (string, error) {
	if hasProfileID(content, profileID) {
		return "", fmt.Errorf("profile with id %q already exists", profileID)
	}

	if strings.Contains(content, "</profiles>") {
		lines := strings.Split(content, "\n")
		var result []string
		inserted := false
		for _, line := range lines {
			if !inserted && strings.Contains(line, "</profiles>") {
				result = append(result, jibProfile)
				inserted = true
			}
			result = append(result, line)
		}
		return strings.Join(result, "\n"), nil
	}

	if strings.Contains(content, "</project>") {
		lines := strings.Split(content, "\n")
		var result []string
		inserted := false
		for _, line := range lines {
			if !inserted && strings.Contains(line, "</project>") {
				result = append(result, "  <profiles>")
				result = append(result, jibProfile)
				result = append(result, "  </profiles>")
				inserted = true
			}
			result = append(result, line)
		}
		return strings.Join(result, "\n"), nil
	}

	return "", fmt.Errorf("no </project> element found in POM")
}

func sanitizePath(pomPath string) (string, os.FileInfo, error) {
	trimmed := strings.TrimSpace(pomPath)
	if trimmed == "" {
		return "", nil, fmt.Errorf("invalid POM file path: path cannot be empty")
	}

	if strings.ContainsRune(trimmed, 0) {
		return "", nil, fmt.Errorf("invalid POM file path: path contains null byte")
	}

	cleaned := filepath.Clean(trimmed)

	info, err := os.Stat(cleaned)
	if err != nil {
		return "", nil, fmt.Errorf("POM file not found: %w", err)
	}

	if !info.Mode().IsRegular() {
		return "", nil, fmt.Errorf("invalid POM file: %s is not a regular file", cleaned)
	}

	if info.Size() > maxPOMSize {
		return "", nil, fmt.Errorf("POM file exceeds maximum allowed size of %d bytes", maxPOMSize)
	}

	return cleaned, info, nil
}

func sanitizeContent(data []byte) (string, error) {
	if !utf8.Valid(data) {
		return "", fmt.Errorf("invalid POM content: not valid UTF-8")
	}

	if bytes.ContainsRune(data, 0) {
		return "", fmt.Errorf("invalid POM content: contains null byte")
	}

	return string(data), nil
}

func processPOM(pomPath string) error {
	cleanedPath, info, err := sanitizePath(pomPath)
	if err != nil {
		return err
	}

	data, err := os.ReadFile(cleanedPath)
	if err != nil {
		return fmt.Errorf("error reading POM file: %w", err)
	}

	content, err := sanitizeContent(data)
	if err != nil {
		return err
	}

	updated, err := injectProfile(content)
	if err != nil {
		return err
	}

	perm := info.Mode().Perm() & 0666
	if perm == 0 {
		perm = 0644
	}

	if err := os.WriteFile(cleanedPath, []byte(updated), perm); err != nil {
		return fmt.Errorf("error writing POM file: %w", err)
	}

	return nil
}

const defaultPOMFile = "pom.xml"

func main() {
	if err := processPOM(defaultPOMFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Updated %s\n", defaultPOMFile)
}

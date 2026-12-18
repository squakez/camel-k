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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	v1 "github.com/apache/camel-k/v2/pkg/apis/camel/v1"
	gitops "github.com/apache/camel-k/v2/pkg/util/gitops"
)

func sanitizePath(p string) (string, error) {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return "", fmt.Errorf("path cannot be empty")
	}
	if strings.ContainsRune(trimmed, 0) {
		return "", fmt.Errorf("path contains null byte")
	}
	return filepath.Clean(trimmed), nil
}

func parseGitConfig(confJSON string) (v1.GitConfigSpec, error) {
	trimmed := strings.TrimSpace(confJSON)
	if trimmed == "" {
		return v1.GitConfigSpec{}, fmt.Errorf("CONF cannot be empty")
	}

	var gitConf v1.GitConfigSpec
	if err := json.Unmarshal([]byte(trimmed), &gitConf); err != nil {
		return v1.GitConfigSpec{}, fmt.Errorf("error parsing Git config JSON: %w", err)
	}

	if gitConf.URL == "" {
		return v1.GitConfigSpec{}, fmt.Errorf("invalid Git config: URL is required")
	}

	return gitConf, nil
}

func clone(confJSON, targetDir, token string) error {
	gitConf, err := parseGitConfig(confJSON)
	if err != nil {
		return err
	}

	cleanedDir, err := sanitizePath(targetDir)
	if err != nil {
		return fmt.Errorf("invalid target directory: %w", err)
	}

	username := gitConf.Username
	if username == "" {
		username = gitops.DefaultGitUsername
	}

	if _, err := gitops.CloneGitProject(gitConf, cleanedDir, username, token); err != nil {
		return fmt.Errorf("error cloning Git project: %w", err)
	}

	return nil
}

func main() {
	conf := os.Getenv("CONF")
	dir := os.Getenv("DIR")
	token := os.Getenv("TOKEN")

	if strings.TrimSpace(conf) == "" || strings.TrimSpace(dir) == "" {
		fmt.Fprintf(os.Stderr, "Error: CONF and DIR environment variables are required\n")
		os.Exit(1)
	}

	if err := clone(conf, dir, token); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Cloned repository into %s\n", dir)
}

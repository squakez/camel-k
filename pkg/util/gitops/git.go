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

package util

import (
	"errors"

	v1 "github.com/apache/camel-k/v2/pkg/apis/camel/v1"
	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
)

// CloneGitProject is in charge to clone the project from a given Git repo configuration,
// authenticating with the given username and secretToken.
// If no secretToken is provided, then, it is assumed the project is public.
func CloneGitProject(gitConf v1.GitConfigSpec, dir, username, secretToken string) (*git.Repository, error) {
	depth := 1
	if gitConf.Commit != "" {
		// only the commit checkout requires full git project history
		depth = 0
	}
	gitCloneOptions := &git.CloneOptions{
		URL:   gitConf.URL,
		Depth: depth,
	}

	if gitConf.Branch != "" {
		if gitConf.Tag != "" {
			return nil, errors.New("illegal arguments: cannot specify both git branch and tag")
		}
		if gitConf.Commit != "" {
			return nil, errors.New("illegal arguments: cannot specify both git branch and commit")
		}
		gitCloneOptions.ReferenceName = plumbing.NewBranchReferenceName(gitConf.Branch)
		gitCloneOptions.SingleBranch = true
	} else if gitConf.Tag != "" {
		if gitConf.Commit != "" {
			return nil, errors.New("illegal arguments: cannot specify both git tag and commit")
		}
		gitCloneOptions.ReferenceName = plumbing.NewTagReferenceName(gitConf.Tag)
		gitCloneOptions.SingleBranch = true
	}

	if secretToken != "" {
		gitCloneOptions.Auth = &http.BasicAuth{
			Username: username,
			Password: secretToken,
		}
	}

	repo, err := git.PlainClone(dir, false, gitCloneOptions)
	if err != nil {
		return nil, err
	}

	if gitConf.Commit != "" {
		worktree, err := repo.Worktree()
		if err != nil {
			return nil, err
		}
		commitHash := plumbing.NewHash(gitConf.Commit)
		err = worktree.Checkout(&git.CheckoutOptions{
			Hash: commitHash,
		})
		if err != nil {
			return nil, err
		}
	}

	return repo, nil
}

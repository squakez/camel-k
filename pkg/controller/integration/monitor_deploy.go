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

package integration

import (
	"context"

	v1 "github.com/apache/camel-k/v2/pkg/apis/camel/v1"
	"github.com/apache/camel-k/v2/pkg/apis/camel/v1alpha1"
	"github.com/apache/camel-k/v2/pkg/trait"
	"github.com/apache/camel-k/v2/pkg/util/kubernetes"
	"k8s.io/utils/ptr"
)

// NewIntegrationDeployMonitor creates a new build monitoring action to handle the deploy status.
func NewIntegrationDeployMonitor() Action {
	return &integrationDeployMonitor{}
}

type integrationDeployMonitor struct {
	baseAction
}

func (action *integrationDeployMonitor) Name() string {
	return "deployMonitor"
}

func (action *integrationDeployMonitor) CanHandle(it *v1.Integration) bool {
	// TODO, we could add an "out of sync" condition to let the user know a new build is
	// available (but it was not picked to run yet)
	return hasNewBuildRef(it) || hasAuto(it)
}

func (action *integrationDeployMonitor) Handle(ctx context.Context, it *v1.Integration) (*v1.Integration, error) {
	// When in "auto" mode, we pick the latest available build
	ref := it.Status.Build.Ref
	if it.Spec.Deploy.Ref != "" {
		// If the user specify the specific ref, this is always priority
		ref = it.Spec.Deploy.Ref
	}
	// If no ref, then, we're likely in a initialization phase, then, we can skip
	if ref == "" {
		return it, nil
	}

	// We must pick the container image built (if success) and set it in the Integration status
	refBuild, err := kubernetes.GetIntegrationBuild(ctx, action.client, ref, it.Namespace)
	if err != nil {
		return nil, err
	}
	if refBuild.Status.Phase != v1alpha1.IntegrationBuildPhaseSucceeded {
		// The build is not yet ready, requeue and check again at next reconciliation cycle
		// TODO maybe we can add a condition and also set some special phase for deploy to inform
		// the previous version is running while the new one is not complete
		return it, nil
	}
	// TODO maybe we can also make a cross check and verify that the owner of that IntegrationBuild
	// is indeed this Integration and avoid potential wrong references by the user to another Build

	containerImage := refBuild.Spec.BuildTask.ImageDestination + "@" + *refBuild.Status.ImageSha
	it.Status.Image = containerImage
	it.Status.Deploy = v1.IntegrationStatusDeployment{
		Ref:   ref,
		Phase: "Deploying",
	}

	_, err = trait.Apply(ctx, action.client, it, nil)
	if err != nil {
		it.Status.Deploy = v1.IntegrationStatusDeployment{
			Ref:   ref,
			Phase: "Failed",
		}

		// TODO, to remove phase
		it.Status.Phase = v1.IntegrationPhaseError
		return it, err
	}

	it.Status.Deploy = v1.IntegrationStatusDeployment{
		Ref:   ref,
		Phase: "Running",
	}

	// TODO CamelMonitor condition

	return it, nil
}

func hasNewBuildRef(it *v1.Integration) bool {
	return it.Spec.Deploy != nil && it.Spec.Deploy.Ref != it.Status.Deploy.Ref
}

func hasAuto(it *v1.Integration) bool {
	return it.Spec.Deploy != nil && ptr.Deref(it.Spec.Deploy.Auto, false)
}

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

	corev1 "k8s.io/api/core/v1"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/apache/camel-k/v2/pkg/apis/camel/v1"
	"github.com/apache/camel-k/v2/pkg/apis/camel/v1alpha1"
	"github.com/apache/camel-k/v2/pkg/client"
	"github.com/apache/camel-k/v2/pkg/platform"
	"github.com/apache/camel-k/v2/pkg/util/kubernetes"
)

// NewIntegrationBuildMonitor creates a new build monitoring action to handle the build status.
func NewIntegrationBuildMonitor() Action {
	return &integrationBuildMonitor{}
}

type integrationBuildMonitor struct {
	baseAction
}

func (action *integrationBuildMonitor) Name() string {
	return "buildMonitor"
}

func (action *integrationBuildMonitor) CanHandle(it *v1.Integration) bool {
	return true
}

func (action *integrationBuildMonitor) Handle(ctx context.Context, it *v1.Integration) (*v1.Integration, error) {
	// Calculate Integration hash and verify if it matches against the latest build hash.
	newItHash, err := it.BuildHash()
	if err != nil {
		return it, err
	}
	buildName := getBuildName(it.Name, newItHash)

	if newItHash != it.Status.Build.Hash {
		return action.handleNewBuild(ctx, it, buildName, newItHash)
	}

	// No need to check if the status of the build was previously set
	if it.Status.Build.Phase != v1.IntegrationStatusBuildPhaseRunning {
		return it, nil
	}

	return action.handleBuildRunning(ctx, it, buildName, newItHash)
}

func (action *integrationBuildMonitor) handleNewBuild(ctx context.Context, it *v1.Integration, buildName, hash string) (*v1.Integration, error) {
	// Check if the previous one is still running and delete in such case
	err := cancelPendingBuild(ctx, action.client, &it.Status.Build, it.Namespace)
	if err != nil {
		return nil, err
	}

	if err := action.createBuild(ctx, it, buildName); err != nil {
		return nil, err
	}

	it.Status.Build = v1.IntegrationStatusBuild{
		Hash:  hash,
		Ref:   buildName,
		Phase: v1.IntegrationStatusBuildPhaseRunning,
	}

	return it, nil
}

// createBuild is in charge to create both the IntegrationBuild resource and all the configmaps required and
// generated from Integration.
func (action *integrationBuildMonitor) createBuild(ctx context.Context, it *v1.Integration, buildName string) error {
	// TODO get IntegrationPlatform profile
	platformConf := platform.GetPlatform(nil)

	// TODO same for resources (build time resources and maybe kamelets)

	// Sources are generated as their names are needed by the build. However they are created after the build
	// in order to set controller. The build status is kept on hold in order to avoid kicking off a new build
	// while the sources are not yet created.
	sources := action.generateBuildSources(ctx, it, buildName)
	build, err := action.generateBuild(ctx, it, buildName, sources, &platformConf)
	if err != nil {
		return err
	}
	// Set the Integration instance as the owner and controller
	if err := controllerutil.SetControllerReference(it, build, action.client.GetScheme()); err != nil {
		return err
	}
	// Set status on hold
	build.Status.Phase = v1alpha1.IntegrationBuildPhasePendingSources
	if err := action.client.Create(ctx, build); err != nil {
		return err
	}
	// Now we can update the controller reference with the build resource reference
	if err := controllerutil.SetControllerReference(build, sources, action.client.GetScheme()); err != nil {
		return err
	}
	if err := action.client.Create(ctx, sources); err != nil {
		return err
	}

	// Set status ready for reconciliation
	build.Status.Phase = v1alpha1.IntegrationBuildPhaseNone
	if err := action.client.Update(ctx, build); err != nil {
		return err
	}

	return nil
}

func (action *integrationBuildMonitor) generateBuild(
	ctx context.Context, it *v1.Integration, buildName string, sources *corev1.ConfigMap, platformConf *platform.Platform) (*v1alpha1.IntegrationBuild, error) {
	labels := kubernetes.FilterCamelCreatorLabels(it.Labels)

	return &v1alpha1.IntegrationBuild{
		APIVersion: v1alpha1.SchemeGroupVersion.String(),
		Kind:       v1alpha1.IntegrationBuildKind,
		Namespace:  it.Namespace,
		Name:       buildName,
		Labels:     labels,
		Spec: v1alpha1.IntegrationBuildSpec{
			// TODO
			SecurityContextRunAsUser: nil,
			ExportTask:               exportTask(platformConf, it, sources),
			GitCloneTask:             gitCloneTask(),
			// TODO use hash instead of latest
			BuildTask: *buildTask(platformConf, it.Name, it.Namespace, "latest"),
			MavenConf: mavenConf(),
		},
	}, nil
}

func exportTask(platformConf *platform.Platform, it *v1.Integration, sources *corev1.ConfigMap) *v1alpha1.CamelJBangExporterTaskConf {
	sourceList := []string{sources.Name}
	exportTask := v1alpha1.CamelJBangExporterTaskConf{
		Sources:         sourceList,
		RuntimeProvider: runtimeProvider(it.Spec.Camel, string(platformConf.BuildRuntimeProvider)),
		RuntimeVersion:  ptr.To(runtimeVersion(it.Spec.Camel, platformConf.BuildRuntimeVersion)),
		// TODO
	}

	return &exportTask
}

func runtimeProvider(camelSpec *v1.IntegrationSpecCamel, defaultVal string) string {
	if camelSpec != nil && camelSpec.RuntimeProvider != nil {
		return *camelSpec.RuntimeProvider
	}

	return defaultVal
}

func runtimeVersion(camelSpec *v1.IntegrationSpecCamel, defaultVal string) string {
	if camelSpec != nil && camelSpec.RuntimeVersion != nil {
		return *camelSpec.RuntimeVersion
	}

	return defaultVal
}

func gitCloneTask() *v1alpha1.GitCloneTaskConf {
	// TODO
	return nil
}

func buildTask(platformConf *platform.Platform, itName, itNamespace, buildVersion string) *v1alpha1.MavenJIBBuilderTaskConf {
	buildTask := &v1alpha1.MavenJIBBuilderTaskConf{
		ImageDestination:        getImageName(&platformConf.Registry, itName, itNamespace),
		ImageDestinationVersion: buildVersion,
		ImageBaseSource:         platformConf.BuildBaseImage,
		// TODO
	}
	return buildTask
}

func getImageName(registry *v1.RegistrySpec, itName, itNamespace string) string {
	organization := registry.Organization
	if organization == "" {
		organization = itNamespace
	}

	return registry.Address + "/" + organization + "/" + itName
}

func mavenConf() *v1alpha1.MavenConf {
	// TODO
	return nil
}

func (action *integrationBuildMonitor) generateBuildSources(
	ctx context.Context, it *v1.Integration, buildName string) *corev1.ConfigMap {

	sources := it.OriginalSourcesOnly()
	// We create a single configmap for all sources.
	// If needed for any reason, we can split and create a cm for each source instead.
	data := make(map[string]string)

	if len(sources) > 0 {
		for _, s := range sources {
			data[s.Name] = s.Content
		}
	}

	if it.Spec.Camel != nil && len(it.Spec.Camel.Properties) > 0 {
		userProperties := getApplicationProperties(it.Spec.Camel.Properties)
		data["application.properties"] = userProperties
	}

	return &corev1.ConfigMap{
		Kind:       "ConfigMap",
		APIVersion: "v1",
		Name:       buildName + "-sources",
		Namespace:  it.Namespace,
		Data:       data,
	}
}

func (action *integrationBuildMonitor) handleBuildRunning(
	ctx context.Context, it *v1.Integration, buildName, hash string) (*v1.Integration, error) {
	build, err := kubernetes.GetIntegrationBuild(ctx, action.client, buildName, it.Namespace)
	if err != nil {
		return nil, err
	}

	switch build.Status.Phase {
	case v1alpha1.IntegrationBuildPhaseBuilding, v1alpha1.IntegrationBuildPhaseNone:
		// Build still running
		it.Status.Build = v1.IntegrationStatusBuild{
			Hash:  hash,
			Ref:   buildName,
			Phase: v1.IntegrationStatusBuildPhaseRunning,
		}
	case v1alpha1.IntegrationBuildPhaseSucceeded:
		// Build succeeded
		it.Status.Build = v1.IntegrationStatusBuild{
			Hash:  hash,
			Ref:   buildName,
			Phase: v1.IntegrationStatusBuildPhaseSuceeded,
		}
	case v1alpha1.IntegrationBuildPhaseError, v1alpha1.IntegrationBuildPhaseFailed:
		// Build failed
		it.Status.Build = v1.IntegrationStatusBuild{
			Hash:  hash,
			Ref:   buildName,
			Phase: v1.IntegrationStatusBuildPhaseFailed,
		}
	}

	return it, nil
}

func getBuildName(name, hash string) string {
	return name + "-" + hash
}

// cancelPendingBuild discover any IntegrationBuild pending and delete it before creating a new one.
// NOTE: if a build was complete, then any deletion will be done by the retention policy.
func cancelPendingBuild(context context.Context, client client.Client, previous *v1.IntegrationStatusBuild, namespace string) error {
	if previous.Phase != v1.IntegrationStatusBuildPhaseSuceeded {
		build, err := kubernetes.GetIntegrationBuild(context, client, previous.Ref, namespace)
		if err != nil {
			// Nothing found, continue
			if k8serrors.IsNotFound(err) {
				return nil
			}
			return err
		}

		if build.Status.Phase == v1alpha1.IntegrationBuildPhaseBuilding {
			if err = kubernetes.DeleteIntegrationBuild(context, client, build); err != nil {
				return err
			}

			// Reset previous for consistency
			previous = &v1.IntegrationStatusBuild{}
		}
	}

	return nil
}

// Returns the content of a properties file, generated from properties configuration in Integration Camel spec.
func getApplicationProperties(props []string) string {
	fileContent := ""
	for _, prop := range props {
		fileContent += prop + "\n"
	}

	return fileContent
}

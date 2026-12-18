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

package integrationbuild

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	camelv1 "github.com/apache/camel-k/v2/pkg/apis/camel/v1"
	"github.com/apache/camel-k/v2/pkg/apis/camel/v1alpha1"
	"github.com/apache/camel-k/v2/pkg/platform"
	batchv1 "k8s.io/api/batch/v1"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

const (
	// TODO, parametrize both images with at least an env var conf
	defaultExportImage = "apache/camel-jbang:4.24.0"
	defaultBuildImage  = "maven:3.9.11-eclipse-temurin-21"

	workspaceVolume = "workspace"
	workspaceDir    = "/workspace"
	projectDir      = "/workspace/project"
	inputVolume     = "input"
	inputDir        = "/input"
	resourceVolume  = "resources"
	// This is required as the export wants a relative dir for resources
	// and we export from workspace working dir
	resourceDirRel          = "resources"
	resourceDirAbsolute     = workspaceDir + "/" + resourceDirRel
	registryVolume          = "registry"
	registryDir             = "/.docker"
	mavenVolume             = "maven"
	mavenDir                = "/maven"
	defaultSettings         = mavenDir + "/settings.xml"
	defaultSettingsSecurity = mavenDir + "/settings-security.xml"
)

// NewInitializeAction returns a action that initializes the IntegrationBuild pipeline.
func NewInitializeAction() Action {
	return &initializeAction{}
}

type initializeAction struct {
	baseAction
}

func (action *initializeAction) Name() string {
	return "initialize"
}

func (action *initializeAction) CanHandle(ib *v1alpha1.IntegrationBuild) bool {
	return ib.Status.Phase == v1alpha1.IntegrationBuildPhaseNone
}

func (action *initializeAction) Handle(ctx context.Context, ib *v1alpha1.IntegrationBuild) (*v1alpha1.IntegrationBuild, error) {
	action.L.Info("Initializing IntegrationBuild")
	target := ib.DeepCopy()

	job, err := toJob(target)
	if err != nil {
		return target, fmt.Errorf("cannot transform IntegrationBuild to a Job: %w", err)
	}
	if err := action.client.Create(ctx, job); err != nil {
		target.Status = v1alpha1.IntegrationBuildStatus{
			Phase: v1alpha1.IntegrationBuildPhaseError,
		}
		return target, fmt.Errorf("cannot create IntegrationBuild Job: %w", err)
	}

	target.Status.Phase = v1alpha1.IntegrationBuildPhaseBuilding
	target.Status.AddCondition("BuildStarted", metav1.ConditionTrue, "JobCreated", "Job named "+job.Name+" ready to build")

	return target, nil
}

// toJob converts the IntegrationBuild into a Job running the build pipeline.
func toJob(ib *v1alpha1.IntegrationBuild) (*batchv1.Job, error) {
	// TODO strengthen security
	var securityContext *v1.PodSecurityContext
	if ib.Spec.SecurityContextRunAsUser != nil {
		securityContext = &v1.PodSecurityContext{
			RunAsUser: ptr.To(int64(*ib.Spec.SecurityContextRunAsUser)),
		}
	}

	generateProjectContainer, err := exportOrClone(ib)
	if err != nil {
		return nil, err
	}

	integrationName := getNameFromOwner(ib)

	return &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      getJobName(ib.Name),
			Namespace: ib.Namespace,
			Labels: map[string]string{
				// Required to cache the job
				camelv1.IntegrationLabel: integrationName,
			},
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: v1alpha1.SchemeGroupVersion.String(),
					Kind:       v1alpha1.IntegrationBuildKind,
					Name:       ib.Name,
					UID:        ib.UID,
					Controller: ptr.To(true),
				},
			},
		},
		Spec: batchv1.JobSpec{
			BackoffLimit: ptr.To(int32(0)),
			Template: v1.PodTemplateSpec{
				// TODO add annotations
				Labels: map[string]string{
					// Required to cache the Pod
					camelv1.IntegrationLabel: integrationName,
				},
				Spec: v1.PodSpec{
					AutomountServiceAccountToken: ptr.To(false),
					SecurityContext:              securityContext,
					RestartPolicy:                v1.RestartPolicyNever,
					InitContainers:               generateProjectContainer,
					Containers:                   []v1.Container{*buildContainer(ib.Spec.MavenConf, &ib.Spec.BuildTask)},
					Volumes:                      volumes(ib),
					// TODO add resource limits
					// TODO add infra configuration, node selectors, affinities, tolerations
				},
			},
		},
	}, nil
}

func getNameFromOwner(ib *v1alpha1.IntegrationBuild) string {
	if ib.OwnerReferences == nil {
		// it should never happen but for testing purposes when we submit
		// IntegrationBuild manually for example
		return "orphaned"
	}

	// We assume the only owner is an Integration
	return ib.OwnerReferences[0].Name
}

func workspaceEnv() []v1.EnvVar {
	return []v1.EnvVar{{Name: "HOME", Value: workspaceDir}}
}

// Return either a Camel JBang export container task or a Git clone task. If none or more than a single is provided,
// then, it returns an error
func exportOrClone(ib *v1alpha1.IntegrationBuild) ([]v1.Container, error) {
	if ib.Spec.ExportTask == nil && ib.Spec.GitCloneTask == nil {
		return nil, errors.New("no export or clone tasks configured. You need exactly one.")
	}
	if ib.Spec.ExportTask != nil && ib.Spec.GitCloneTask != nil {
		return nil, errors.New("both export and clone tasks configured. You need exactly one.")
	}

	if ib.Spec.GitCloneTask != nil {
		ib.Status.AddCondition("SourceType", metav1.ConditionTrue, "GitClone", "Project will be cloned from a Git repo")
		gitClone, err := gitCloneContainer(ib.Spec.GitCloneTask)
		if err != nil {
			return nil, err
		}
		// In this case we need also to inject a Jib profile to make it compatible with
		// the following building phase (which assume it contains a jib profile)
		jibProfiler := jibProfileContainer()

		return []v1.Container{*gitClone, *jibProfiler}, nil
	}

	// no other possible combinations
	ib.Status.AddCondition("SourceType", metav1.ConditionTrue, "CamelExport", "Project will be exported from sources")

	// TODO we may need to generate Keystores
	return []v1.Container{*exportContainer(ib.Spec.MavenConf, ib.Spec.ExportTask)}, nil
}

// creates a Camel Export container task from configuration.
func exportContainer(mavenConf *v1alpha1.MavenConf, conf *v1alpha1.CamelJBangExporterTaskConf) *v1.Container {
	image := defaultExportImage
	if conf.ImageTask != nil {
		image = *conf.ImageTask
	}

	args := []string{"export", inputDir, "--dir", projectDir, "--runtime", conf.RuntimeProvider}

	if conf.RuntimeVersion != nil {
		exportParam := runtimeVersionParam(conf.RuntimeProvider)
		args = append(args, exportParam, *conf.RuntimeVersion)
	}
	// Only required by Spring Boot (if provided)
	if conf.CoreVersion != nil {
		args = append(args, "--camel-version", *conf.CoreVersion)
	}
	if conf.GAV != nil {
		args = append(args, "--gav", *conf.GAV)
	}

	volumeMounts := []v1.VolumeMount{
		{Name: workspaceVolume, MountPath: workspaceDir},
		{Name: inputVolume, MountPath: inputDir},
	}

	if mavenConf != nil {
		if mavenConf.SettingsSecret != nil {
			args = append(args, "--maven-settings", defaultSettings)
		}
		if mavenConf.SettingsSecret != nil {
			args = append(args, "--maven-settings-security", defaultSettingsSecurity)
		}
		volumeMounts = append(volumeMounts, v1.VolumeMount{
			Name: mavenVolume, MountPath: mavenDir,
		})
	}

	for _, dep := range conf.Dependencies {
		args = append(args, "--dep", dep)
	}

	if conf.Resources != nil {
		args = append(args, "--resource-dir", resourceDirRel)
		volumeMounts = append(volumeMounts, v1.VolumeMount{
			Name: resourceVolume, MountPath: resourceDirAbsolute,
		})
	}

	return &v1.Container{
		Name:         "camel-export",
		Image:        image,
		WorkingDir:   workspaceDir,
		Env:          workspaceEnv(),
		Args:         args,
		VolumeMounts: volumeMounts,
	}
}

// runtimeVersionParam returns the proper export parameter which is different depending on the runtime provider.
func runtimeVersionParam(runtimeProvider string) string {
	switch strings.ToLower(runtimeProvider) {
	case "quarkus":
		return "--quarkus-version"
	case "main":
		return "--camel-version"
	case "spring-boot":
		return "--spring-boot-version"
	}

	return ""
}

// creates a Git Clone container task from configuration.
func gitCloneContainer(conf *v1alpha1.GitCloneTaskConf) (*v1.Container, error) {
	image := platform.OperatorImage
	// git-clone is a cmd available in the same operator image
	commands := []string{"git-clone"}

	confJSON, err := json.Marshal(conf.Git)
	if err != nil {
		return nil, fmt.Errorf("error marshaling git config: %w", err)
	}
	// the git-clone command expect the configuration in environment variables
	envVars := []v1.EnvVar{
		{Name: "CONF", Value: string(confJSON)},
		{Name: "DIR", Value: projectDir},
	}
	// TODO: maybe it is more secure to store as a file instead.
	// In such case we must change the git-clone implementation.
	if conf.Git.Secret != "" {
		envVars = append(envVars, v1.EnvVar{Name: "TOKEN", ValueFrom: &v1.EnvVarSource{
			SecretKeyRef: &v1.SecretKeySelector{
				LocalObjectReference: v1.LocalObjectReference{Name: conf.Git.Secret},
			},
		}})
	}

	return &v1.Container{
		Name:       "git-clone",
		Image:      image,
		WorkingDir: workspaceDir,
		Env:        envVars,
		Command:    commands,
		VolumeMounts: []v1.VolumeMount{
			{Name: workspaceVolume, MountPath: workspaceDir},
		},
	}, nil
}

// creates a Jib profiler container task.
func jibProfileContainer() *v1.Container {
	image := platform.OperatorImage
	// jib-profiler is a cmd available in the same operator image.
	// it assumes the pom.xml exist in the directory where it runs.
	commands := []string{"jib-profiler"}

	return &v1.Container{
		Name:       "jib-profiler",
		Image:      image,
		WorkingDir: projectDir,
		Command:    commands,
		VolumeMounts: []v1.VolumeMount{
			{Name: workspaceVolume, MountPath: workspaceDir},
		},
	}
}

// creates a Maven build container task from configuration.
func buildContainer(mavenConf *v1alpha1.MavenConf, conf *v1alpha1.MavenJIBBuilderTaskConf) *v1.Container {
	image := defaultBuildImage
	if conf.ImageTask != nil {
		image = *conf.ImageTask
	}

	args := []string{
		"package",
		"jib:build",
		"-Pjib",
		"-DskipTests",
		"--no-transfer-progress",
		fmt.Sprintf("-Djib.to.image=%s:%s", conf.ImageDestination, conf.ImageDestinationVersion),
		"-Djib.from.image=" + conf.ImageBaseSource,
	}
	if conf.ImageContainerUser != nil {
		args = append(args, fmt.Sprintf("-Djib.container.user=%d", *conf.ImageContainerUser))
	}
	args = append(args, "-Djib.disableUpdateChecks=true")
	if conf.AllowInsecureRegistries != nil {
		args = append(args, fmt.Sprintf("-Djib.allowInsecureRegistries=%t", *conf.AllowInsecureRegistries))
	}
	args = append(args, "-Djib.outputPaths.digest=/dev/termination-log")

	volumeMounts := []v1.VolumeMount{
		{Name: workspaceVolume, MountPath: workspaceDir},
	}

	if mavenConf != nil {
		if mavenConf.SettingsSecret != nil {
			args = append(args, "-s", defaultSettings)
		}
		if mavenConf.SettingsSecuritySecret != nil {
			args = append(args, "-Dsettings.security="+defaultSettingsSecurity)
		}
		volumeMounts = append(volumeMounts, v1.VolumeMount{
			Name:      mavenVolume,
			MountPath: mavenDir,
		})
	}

	// TODO image platform -Djib.from.platforms

	if conf.RegistrySecretName != nil {
		volumeMounts = append(volumeMounts, v1.VolumeMount{
			Name:      registryVolume,
			MountPath: registryDir,
		})
	}

	return &v1.Container{
		Name:       "maven-build",
		Image:      image,
		WorkingDir: projectDir,
		Command:    []string{"mvn"},
		Args:       args,
		Env: append(workspaceEnv(), v1.EnvVar{
			Name:  "MAVEN_CONFIG",
			Value: workspaceDir + "/.m2",
		}, v1.EnvVar{
			Name:  "DOCKER_CONFIG",
			Value: "/.docker",
		}),
		VolumeMounts: volumeMounts,
	}
}

func volumes(ib *v1alpha1.IntegrationBuild) []v1.Volume {
	volumes := []v1.Volume{
		{
			Name:         workspaceVolume,
			VolumeSource: v1.VolumeSource{EmptyDir: &v1.EmptyDirVolumeSource{}},
		},
	}

	// Only add if requiring registry auth
	if ib.Spec.BuildTask.RegistrySecretName != nil {
		volumes = append(volumes, v1.Volume{
			Name: registryVolume,
			VolumeSource: v1.VolumeSource{
				Secret: &v1.SecretVolumeSource{
					SecretName: *ib.Spec.BuildTask.RegistrySecretName,
				},
			},
		})
	}

	// Only add sources if the project is going to be exported from sources
	if ib.Spec.ExportTask != nil {
		// We always expect at least one source and we may have some resource
		sources := make([]v1.VolumeProjection, 0, len(ib.Spec.ExportTask.Sources))
		for _, name := range ib.Spec.ExportTask.Sources {
			sources = append(sources, v1.VolumeProjection{
				ConfigMap: &v1.ConfigMapProjection{
					LocalObjectReference: v1.LocalObjectReference{Name: name},
				},
			})
		}

		volumes = append(volumes, v1.Volume{
			Name: inputVolume,
			VolumeSource: v1.VolumeSource{
				Projected: &v1.ProjectedVolumeSource{Sources: sources},
			},
		})

		// We may have some resource which need to be materialized in the build Pod accordingly
		if len(ib.Spec.ExportTask.Resources) > 0 {
			resources := getResources(ib.Spec.ExportTask.Resources)
			volumes = append(volumes, v1.Volume{
				Name: resourceVolume,
				VolumeSource: v1.VolumeSource{
					Projected: &v1.ProjectedVolumeSource{Sources: resources},
				},
			})
		}
	}

	// Only add maven volume if it's configured
	if ib.Spec.MavenConf != nil {
		var mavenVolumes []v1.VolumeProjection
		for _, name := range feedMavenSecrets(ib.Spec.MavenConf) {
			mavenVolumes = append(mavenVolumes, v1.VolumeProjection{
				Secret: &v1.SecretProjection{
					LocalObjectReference: v1.LocalObjectReference{Name: name},
				},
			})
		}

		volumes = append(volumes, v1.Volume{
			Name: mavenVolume,
			VolumeSource: v1.VolumeSource{
				Projected: &v1.ProjectedVolumeSource{Sources: mavenVolumes},
			},
		})
	}

	return volumes
}

func feedMavenSecrets(conf *v1alpha1.MavenConf) []string {
	secrets := conf.CaSecrets
	if conf.SettingsSecret != nil {
		secrets = append(secrets, *conf.SettingsSecret)
	}
	if conf.SettingsSecuritySecret != nil {
		secrets = append(secrets, *conf.SettingsSecuritySecret)
	}

	return secrets
}

// for each secret or configmap returns the related volume projection (syntax ([configmap|secret]:name[/key]))
func getResources(items []string) []v1.VolumeProjection {
	resources := make([]v1.VolumeProjection, 0, len(items))

	for _, item := range items {
		parts := strings.SplitN(item, ":", 2)
		if len(parts) != 2 {
			continue
		}

		resource := strings.SplitN(parts[1], "/", 2)
		name := resource[0]

		switch parts[0] {
		case "configmap":
			projection := v1.VolumeProjection{
				ConfigMap: &v1.ConfigMapProjection{
					LocalObjectReference: v1.LocalObjectReference{
						Name: name,
					},
				},
			}

			if len(resource) == 2 {
				projection.ConfigMap.Items = []v1.KeyToPath{
					{Key: resource[1], Path: resource[1]},
				}
			}

			resources = append(resources, projection)

		case "secret":
			projection := v1.VolumeProjection{
				Secret: &v1.SecretProjection{
					LocalObjectReference: v1.LocalObjectReference{
						Name: name,
					},
				},
			}

			if len(resource) == 2 {
				projection.Secret.Items = []v1.KeyToPath{
					{Key: resource[1], Path: resource[1]},
				}
			}

			resources = append(resources, projection)
		}
	}

	return resources
}

func getJobName(buildName string) string {
	return "build-" + buildName
}

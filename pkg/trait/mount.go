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

import (
	"fmt"
	"path/filepath"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"

	traitv1 "github.com/apache/camel-k/v2/pkg/apis/camel/v1/trait"
	serving "github.com/apache/camel-k/v2/pkg/apis/duck/knative/serving/v1"
	"github.com/apache/camel-k/v2/pkg/util/io"
	utilResource "github.com/apache/camel-k/v2/pkg/util/resource"
)

const (
	mountTraitID    = "mount"
	mountTraitOrder = 1620
)

var (
	BasePath                     = "/etc/camel"
	ConfDPath                    = filepath.Join(BasePath, "conf.d")
	ResourcesDPath               = filepath.Join(BasePath, "resources.d")
	ResourcesConfigmapsMountPath = filepath.Join(ResourcesDPath, "_configmaps")
	ResourcesSecretsMountPath    = filepath.Join(ResourcesDPath, "_secrets")
	ConfigConfigmapsMountPath    = filepath.Join(ConfDPath, "_configmaps")
	ConfigSecretsMountPath       = filepath.Join(ConfDPath, "_secrets")
)

type mountTrait struct {
	BasePlatformTrait
	traitv1.MountTrait `property:",squash"`
}

func newMountTrait() Trait {
	return &mountTrait{
		// Must follow immediately the container and init-containers trait
		BasePlatformTrait: NewBasePlatformTrait(mountTraitID, mountTraitOrder),
	}
}

func (t *mountTrait) Configure(e *Environment) (bool, *TraitCondition, error) {
	// Validate resources and pvcs
	for _, c := range t.Configs {
		if !strings.HasPrefix(c, "configmap:") && !strings.HasPrefix(c, "secret:") {
			return false, nil, fmt.Errorf("unsupported config %s, must be a configmap or secret resource", c)
		}
	}
	for _, r := range t.Resources {
		if !strings.HasPrefix(r, "configmap:") && !strings.HasPrefix(r, "secret:") {
			return false, nil, fmt.Errorf("unsupported resource %s, must be a configmap or secret resource", r)
		}
	}

	// only apply if it exists any deployment associated to the integration
	return e.GetIntegrationPodSpec() != nil, nil, nil
}

func (t *mountTrait) Apply(e *Environment) error {
	container := e.GetIntegrationContainer()
	if container == nil {
		return fmt.Errorf("unable to find integration container: %s", e.Integration.Name)
	}

	var volumes *[]corev1.Volume
	var initContainers *[]corev1.Container
	visited := false

	// Deployment
	if err := e.Resources.VisitDeploymentE(func(deployment *appsv1.Deployment) error {
		volumes = &deployment.Spec.Template.Spec.Volumes
		initContainers = &deployment.Spec.Template.Spec.InitContainers
		visited = true

		return nil
	}); err != nil {
		return err
	}

	// Knative Service
	if err := e.Resources.VisitKnativeServiceE(func(service *serving.Service) error {
		volumes = &service.Spec.Template.Spec.Volumes
		initContainers = &service.Spec.Template.Spec.InitContainers
		visited = true

		return nil
	}); err != nil {
		return err
	}

	// CronJob
	if err := e.Resources.VisitCronJobE(func(cron *batchv1.CronJob) error {
		volumes = &cron.Spec.JobTemplate.Spec.Template.Spec.Volumes
		initContainers = &cron.Spec.JobTemplate.Spec.Template.Spec.InitContainers
		visited = true

		return nil
	}); err != nil {
		return err
	}

	if visited {
		// Volumes declared in the trait config/resource options
		// as this func influences the application.properties
		// must be set as the first one to execute
		err := t.configureVolumesAndMounts(e, volumes, &container.VolumeMounts, initContainers)
		if err != nil {
			return err
		}
		// Volumes declared in the Integration resources (including the application.properties Configmap)
		t.configureCamelVolumesAndMounts(e, volumes, &container.VolumeMounts)
	}

	return nil
}

// configureVolumesAndMounts is in charge to mount volumes and mounts coming from the trait configuration.
// icnts holds the InitContainers which also require to be mounted with the shared volumes.
//
//nolint:gocognit
func (t *mountTrait) configureVolumesAndMounts(
	e *Environment,
	vols *[]corev1.Volume,
	mnts *[]corev1.VolumeMount,
	icnts *[]corev1.Container,
) error {
	for _, c := range t.Configs {
		if conf, parseErr := utilResource.ParseConfig(c); parseErr == nil {
			// Let Camel parse these resources as properties
			destFilePath := t.mountResource(vols, mnts, icnts, conf)
			e.appendCloudPropertiesLocation(destFilePath)
		} else {
			return parseErr
		}
	}
	resources := make([]*utilResource.Config, 0, len(t.Resources))
	for _, r := range t.Resources {
		res, parseErr := utilResource.ParseResource(r)
		if parseErr != nil {
			return parseErr
		}
		resources = append(resources, res)
	}
	if err := t.mountResources(vols, mnts, icnts, resources); err != nil {
		return err
	}
	for _, v := range t.Volumes {
		volume, volumeMount, parseErr := ParseAndCreateVolume(e, v)
		if parseErr != nil {
			return parseErr
		}
		*vols = append(*vols, *volume)
		*mnts = append(*mnts, *volumeMount)
		for i := range *icnts {
			(*icnts)[i].VolumeMounts = append((*icnts)[i].VolumeMounts, *volumeMount)
		}
	}
	for _, v := range t.EmptyDirs {
		volume, volumeMount, parseErr := ParseEmptyDirVolume(v)
		if parseErr != nil {
			return parseErr
		}
		*vols = append(*vols, *volume)
		*mnts = append(*mnts, *volumeMount)
		for i := range *icnts {
			(*icnts)[i].VolumeMounts = append((*icnts)[i].VolumeMounts, *volumeMount)
		}
	}
	// Mount the agent volume if any agent exists
	trait := e.Catalog.GetTrait(jvmTraitID)
	if trait != nil {
		jvm, ok := trait.(*jvmTrait)
		if ok && jvm.hasJavaAgents() {
			volume, volumeMount, parseErr := ParseEmptyDirVolume(fmt.Sprintf("%s:%s", defaultAgentVolume, defaultAgentDir))
			if parseErr != nil {
				return parseErr
			}
			*vols = append(*vols, *volume)
			*mnts = append(*mnts, *volumeMount)
			for i := range *icnts {
				(*icnts)[i].VolumeMounts = append((*icnts)[i].VolumeMounts, *volumeMount)
			}
		}

		// Mount CA cert truststore volume if configured
		if ok && jvm.hasCACerts() {
			mountPath := jvm.getCACertMountPath()

			// EmptyDir volume for truststore output
			trustStoreVolume := corev1.Volume{
				Name:     caCertVolumeName,
				EmptyDir: &corev1.EmptyDirVolumeSource{},
			}
			*vols = append(*vols, trustStoreVolume)

			// Mount truststore to main container
			*mnts = append(*mnts, corev1.VolumeMount{
				Name:      caCertVolumeName,
				MountPath: mountPath,
				ReadOnly:  true,
			})

			// Mount truststore volume to init containers
			for i := range *icnts {
				(*icnts)[i].VolumeMounts = append((*icnts)[i].VolumeMounts,
					corev1.VolumeMount{
						Name:      caCertVolumeName,
						MountPath: mountPath,
					},
				)
			}
		}
	}

	return nil
}

// configureCamelVolumesAndMounts is in charge to mount volumes and mounts coming from Camel configuration.
func (t *mountTrait) configureCamelVolumesAndMounts(e *Environment, vols *[]corev1.Volume, mnts *[]corev1.VolumeMount) {
	// TODO rework this
	// probably we wont to create a configmap after environment application properties
}

// mountResources mounts resources individually by default. When projected volumes are enabled,
// resources targeting the same directory are combined into a single projected volume.
func (t *mountTrait) mountResources(
	vols *[]corev1.Volume,
	mnts *[]corev1.VolumeMount,
	icnts *[]corev1.Container,
	resources []*utilResource.Config,
) error {
	if !t.ProjectedVolumes {
		for _, conf := range resources {
			t.mountResource(vols, mnts, icnts, conf)
		}

		return nil
	}

	groups := make(map[string][]*utilResource.Config)
	var groupOrder []string
	var standalone []*utilResource.Config
	for _, conf := range resources {
		if conf.DestinationPath() == "" {
			standalone = append(standalone, conf)

			continue
		}

		mountPath := conf.DestinationPath()
		if conf.Key() != "" {
			mountPath = filepath.Dir(mountPath)
		}
		mountPath, err := io.SanitizePath(string(filepath.Separator), mountPath)
		if err != nil {
			return fmt.Errorf("invalid projected resource mount path %q: %w", conf.DestinationPath(), err)
		}
		if _, exists := groups[mountPath]; !exists {
			groupOrder = append(groupOrder, mountPath)
		}
		groups[mountPath] = append(groups[mountPath], conf)
	}

	for _, conf := range standalone {
		t.mountResource(vols, mnts, icnts, conf)
	}
	for _, mountPath := range groupOrder {
		group := groups[mountPath]
		if len(group) == 1 {
			t.mountResource(vols, mnts, icnts, group[0])

			continue
		}
		if err := t.mountProjectedResources(vols, mnts, icnts, mountPath, group); err != nil {
			return err
		}
	}

	return nil
}

// mountProjectedResources combines ConfigMap and Secret resources into one projected volume.
// Destination conflicts are validated when the selected keys make their paths explicit.
// Unfiltered sources are passed to Kubernetes without reading their contents.
func (t *mountTrait) mountProjectedResources(
	vols *[]corev1.Volume,
	mnts *[]corev1.VolumeMount,
	icnts *[]corev1.Container,
	mountPath string,
	resources []*utilResource.Config,
) error {
	projections := make([]corev1.VolumeProjection, 0, len(resources))
	seenPaths := make(map[string]string)
	var seenPathOrder []string

	for _, conf := range resources {
		var items []corev1.KeyToPath
		if conf.Key() != "" {
			fileName := filepath.Base(conf.DestinationPath())
			items = []corev1.KeyToPath{{Key: conf.Key(), Path: fileName}}
			for _, existingPath := range seenPathOrder {
				if fileName == existingPath || strings.HasPrefix(fileName, existingPath+"/") || strings.HasPrefix(existingPath, fileName+"/") {
					return fmt.Errorf("projected volume mount path %q conflicts with %q requested by %s (also requested by %s)", fileName, existingPath, seenPaths[existingPath], conf.String())
				}
			}
			seenPaths[fileName] = conf.String()
			seenPathOrder = append(seenPathOrder, fileName)
		}
		// When no key is selected, keep Items nil so Kubernetes projects all keys,
		// including keys added after the Integration has been deployed. Do not GET
		// ConfigMaps or Secrets here: the pod volume references are sufficient.
		switch conf.StorageType() {
		case utilResource.StorageTypeConfigmap:
			projections = append(projections, corev1.VolumeProjection{
				ConfigMap: &corev1.ConfigMapProjection{
					Name:  conf.Name(),
					Items: items,
				},
			})
		case utilResource.StorageTypeSecret:
			projections = append(projections, corev1.VolumeProjection{
				Secret: &corev1.SecretProjection{
					Name:  conf.Name(),
					Items: items,
				},
			})
		default:
			return fmt.Errorf("unsupported projected resource storage type %s", conf.StorageType())
		}
	}

	volumeName, _ := sanitizeVolumeName("projected-"+filepath.Base(mountPath), vols)
	volume := corev1.Volume{
		Name:      volumeName,
		Projected: &corev1.ProjectedVolumeSource{Sources: projections},
	}
	volumeMount := getMount(volumeName, mountPath, "", true)
	*vols = append(*vols, volume)
	*mnts = append(*mnts, *volumeMount)
	for i := range *icnts {
		(*icnts)[i].VolumeMounts = append((*icnts)[i].VolumeMounts, *volumeMount)
	}

	return nil
}

// mountResource add the resource to volumes and mounts and return the final path where the resource is mounted.
func (t *mountTrait) mountResource(vols *[]corev1.Volume, mnts *[]corev1.VolumeMount, icnts *[]corev1.Container, conf *utilResource.Config) string {
	refName, confName := sanitizeVolumeName(conf.Name(), vols)
	dstDir := conf.DestinationPath()
	dstFile := ""
	if conf.DestinationPath() != "" {
		if conf.Key() != "" {
			dstFile = filepath.Base(conf.DestinationPath())
		} else {
			dstFile = conf.Key()
		}
	}
	vol := getVolume(refName, string(conf.StorageType()), confName, conf.Key(), dstFile)
	mntPath := getMountPoint(confName, dstDir, string(conf.StorageType()), string(conf.ContentType()))
	readOnly := (conf.StorageType() != utilResource.StorageTypePVC)

	mnt := getMount(refName, mntPath, dstFile, readOnly)

	*vols = append(*vols, *vol)
	*mnts = append(*mnts, *mnt)

	for i := range *icnts {
		(*icnts)[i].VolumeMounts = append((*icnts)[i].VolumeMounts, *mnt)
	}

	return mnt.MountPath
}

func getMountPoint(resourceName string, mountPoint string, storagetype, resourceType string) string {
	if mountPoint != "" {
		return mountPoint
	}
	if resourceType == "data" {
		defaultResourceMountPoint := ResourcesConfigmapsMountPath
		if storagetype == secretStorageType {
			defaultResourceMountPoint = ResourcesSecretsMountPath
		}

		return filepath.Join(defaultResourceMountPoint, resourceName)
	}
	defaultMountPoint := ConfigConfigmapsMountPath
	if storagetype == secretStorageType {
		defaultMountPoint = ConfigSecretsMountPath
	}

	return filepath.Join(defaultMountPoint, resourceName)
}

package test

import (
	"testing"

	corev1 "k8s.io/api/core/v1"

	"github.com/ghodss/yaml"

	"github.com/openshift/cluster-kube-scheduler-operator/bindata"
	"github.com/openshift/cluster-kube-scheduler-operator/cmd/render"
	"github.com/openshift/library-go/pkg/assets"
)

func TestYamlCorrectness(t *testing.T) {
	readAllYaml("../../manifests/", t)
	readAllYaml("../../bindata/", t)
}

func TestSchedulerPodContainersUseReadOnlyRootFilesystem(t *testing.T) {
	var pod corev1.Pod
	if err := yaml.Unmarshal(bindata.MustAsset("assets/kube-scheduler/pod.yaml"), &pod); err != nil {
		t.Fatalf("failed to decode scheduler pod: %v", err)
	}

	if len(pod.Spec.Containers) == 0 {
		t.Fatal("scheduler pod has no containers")
	}
	for _, container := range append(pod.Spec.InitContainers, pod.Spec.Containers...) {
		if container.SecurityContext == nil || container.SecurityContext.ReadOnlyRootFilesystem == nil || !*container.SecurityContext.ReadOnlyRootFilesystem {
			t.Errorf("container %q does not have readOnlyRootFilesystem enabled", container.Name)
		}
	}
}

func readAllYaml(path string, t *testing.T) {
	manifests, err := assets.New(path, render.TemplateData{}, nil, assets.OnlyYaml)
	if err != nil {
		t.Errorf("Unexpected error reading manifests from %s: %v", path, err)
	}
	t.Logf("Found %d manifests in %s", len(manifests), path)
	for _, m := range manifests {
		contents := make(map[string]interface{})
		t.Logf("Checking %s...", m.Name)
		if err := yaml.Unmarshal(m.Data, &contents); err != nil {
			t.Errorf("Unexpected error unmarshaling %s: %v", m.Name, err)
		}
	}
}

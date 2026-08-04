package pkg

import (
	"fmt"
	"io"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/yaml"
	sigsyaml "sigs.k8s.io/yaml"
)

const (
	SkipAnnotation = "hashnotate/skip"
	hashLength     = 6
)

var workloadKinds = map[string]bool{
	"Deployment":  true,
	"StatefulSet": true,
	"DaemonSet":   true,
}

func Process(reader io.Reader, writer io.Writer) error {
	objects, err := parseManifests(reader)
	if err != nil {
		return fmt.Errorf("parsing manifests: %w", err)
	}

	renames := NewRenames()

	if err := updateConfigMapAndSecrets(objects, renames); err != nil {
		return fmt.Errorf("processing configmaps/secrets: %w", err)
	}
	if err := updateWorkloads(objects, renames); err != nil {
		return fmt.Errorf("updating workload references: %w", err)
	}

	return writeManifests(writer, objects)
}

func parseManifests(reader io.Reader) ([]*unstructured.Unstructured, error) {
	var objects []*unstructured.Unstructured
	decoder := yaml.NewYAMLOrJSONDecoder(reader, 4096)

	for {
		object := &unstructured.Unstructured{}
		err := decoder.Decode(object)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if object.Object == nil {
			continue
		}
		objects = append(objects, object)
	}
	return objects, nil
}

func updateWorkloads(objects []*unstructured.Unstructured, renames *Renames) error {
	for _, object := range objects {
		if !workloadKinds[object.GetKind()] {
			continue
		}
		if err := updateWorkloadReferences(object, renames); err != nil {
			return fmt.Errorf("workload %q: %w", object.GetName(), err)
		}
	}
	return nil
}

func updateConfigMapAndSecrets(objects []*unstructured.Unstructured, renames *Renames) error {
	for _, object := range objects {
		kind := object.GetKind()
		if kind != "ConfigMap" && kind != "Secret" {
			continue
		}
		if shouldSkip(object) {
			continue
		}

		oldName := object.GetName()
		var hash string
		var err error
		if kind == "ConfigMap" {
			configMap, convertErr := toConfigMap(object)
			if convertErr != nil {
				return fmt.Errorf("%s %q: %w", kind, oldName, convertErr)
			}
			hash, err = computeConfigMapHash(configMap)
		} else {
			secret, convertErr := toSecret(object)
			if convertErr != nil {
				return fmt.Errorf("%s %q: %w", kind, oldName, convertErr)
			}
			hash, err = computeSecretHash(secret)
		}
		if err != nil {
			return fmt.Errorf("%s %q: %w", kind, oldName, err)
		}

		newName := oldName + "-" + hash[:hashLength]
		object.SetName(newName)

		namespace := object.GetNamespace()
		if kind == "ConfigMap" {
			renames.AddConfigMap(namespace, oldName, newName)
		} else {
			renames.AddSecret(namespace, oldName, newName)
		}
	}
	return nil
}

// Note: unstructured.NestedSlice deep-copies, so we traverse maps directly.
func updateWorkloadReferences(object *unstructured.Unstructured, renames *Renames) error {
	namespace := object.GetNamespace()

	podSpec, found, err := toPodSpec(object)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	resolveContainerReferences(podSpec.Containers, renames, namespace)
	resolveContainerReferences(podSpec.InitContainers, renames, namespace)
	resolveVolumeReferences(podSpec.Volumes, renames, namespace)

	return setPodSpec(object, podSpec)
}

func shouldSkip(object *unstructured.Unstructured) bool {
	annotations := object.GetAnnotations()
	if annotations == nil {
		return false
	}
	val, ok := annotations[SkipAnnotation]
	return ok && strings.EqualFold(val, "true")
}

func resolveContainerReferences(containers []corev1.Container, renames *Renames, namespace string) {
	for i := range containers {
		container := &containers[i]
		for j := range container.EnvFrom {
			envFrom := &container.EnvFrom[j]
			if envFrom.ConfigMapRef != nil {
				envFrom.ConfigMapRef.Name = renames.ResolveConfigMap(namespace, envFrom.ConfigMapRef.Name)
			}
			if envFrom.SecretRef != nil {
				envFrom.SecretRef.Name = renames.ResolveSecret(namespace, envFrom.SecretRef.Name)
			}
		}
		for j := range container.Env {
			envVar := &container.Env[j]
			if envVar.ValueFrom == nil {
				continue
			}
			if envVar.ValueFrom.ConfigMapKeyRef != nil {
				envVar.ValueFrom.ConfigMapKeyRef.Name = renames.ResolveConfigMap(namespace, envVar.ValueFrom.ConfigMapKeyRef.Name)
			}
			if envVar.ValueFrom.SecretKeyRef != nil {
				envVar.ValueFrom.SecretKeyRef.Name = renames.ResolveSecret(namespace, envVar.ValueFrom.SecretKeyRef.Name)
			}
		}
	}
}

func resolveVolumeReferences(volumes []corev1.Volume, renames *Renames, namespace string) {
	for i := range volumes {
		volume := &volumes[i]
		if volume.ConfigMap != nil {
			volume.ConfigMap.Name = renames.ResolveConfigMap(namespace, volume.ConfigMap.Name)
		}
		if volume.Secret != nil {
			volume.Secret.SecretName = renames.ResolveSecret(namespace, volume.Secret.SecretName)
		}
		if volume.Projected != nil {
			for j := range volume.Projected.Sources {
				source := &volume.Projected.Sources[j]
				if source.ConfigMap != nil {
					source.ConfigMap.Name = renames.ResolveConfigMap(namespace, source.ConfigMap.Name)
				}
				if source.Secret != nil {
					source.Secret.Name = renames.ResolveSecret(namespace, source.Secret.Name)
				}
			}
		}
	}
}

func writeManifests(writer io.Writer, objects []*unstructured.Unstructured) error {
	for i, object := range objects {
		if i > 0 {
			if _, err := fmt.Fprint(writer, "---\n"); err != nil {
				return err
			}
		}
		yamlBytes, err := sigsyaml.Marshal(object.Object)
		if err != nil {
			return err
		}
		if _, err := writer.Write(yamlBytes); err != nil {
			return err
		}
	}
	return nil
}

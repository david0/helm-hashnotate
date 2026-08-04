package pkg

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
)

func toConfigMap(object *unstructured.Unstructured) (*corev1.ConfigMap, error) {
	return fromUnstructured[corev1.ConfigMap](object.Object)
}

func toSecret(object *unstructured.Unstructured) (*corev1.Secret, error) {
	return fromUnstructured[corev1.Secret](object.Object)
}

func toPodSpec(object *unstructured.Unstructured) (*corev1.PodSpec, bool, error) {
	templateSpec, found, err := unstructured.NestedMap(object.Object, "spec", "template", "spec")
	if err != nil {
		return nil, false, fmt.Errorf("reading pod spec: %w", err)
	}
	if !found {
		return nil, false, nil
	}
	podSpec, err := fromUnstructured[corev1.PodSpec](templateSpec)
	if err != nil {
		return nil, false, err
	}
	return podSpec, true, nil
}

func setPodSpec(object *unstructured.Unstructured, podSpec *corev1.PodSpec) error {
	converted, err := runtime.DefaultUnstructuredConverter.ToUnstructured(podSpec)
	if err != nil {
		return fmt.Errorf("converting PodSpec to unstructured: %w", err)
	}
	return unstructured.SetNestedField(object.Object, converted, "spec", "template", "spec")
}

func fromUnstructured[T any](data map[string]interface{}) (*T, error) {
	var obj T
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(data, &obj); err != nil {
		return nil, fmt.Errorf("converting to %T: %w", obj, err)
	}
	return &obj, nil
}

func computeConfigMapHash(configMap *corev1.ConfigMap) (string, error) {
	return computeHash(configMap.Data)
}

func computeSecretHash(secret *corev1.Secret) (string, error) {
	return computeHash(secret.StringData)
}

func computeHash(object any) (string, error) {
	hasher := sha256.New()

	jsonData, err := json.Marshal(object)
	if err != nil {
		return "", fmt.Errorf("marshaling content for hash: %w", err)
	}
	hasher.Write(jsonData)
	return fmt.Sprintf("%x", hasher.Sum(nil)), nil
}

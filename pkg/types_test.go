package pkg

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func newUnstructured(kind, name, namespace string, fields map[string]interface{}) *unstructured.Unstructured {
	object := &unstructured.Unstructured{Object: map[string]interface{}{
		"apiVersion": "v1",
		"kind":       kind,
		"metadata": map[string]interface{}{
			"name":      name,
			"namespace": namespace,
		},
	}}
	for k, v := range fields {
		object.Object[k] = v
	}
	return object
}

func TestToConfigMapData(t *testing.T) {
	object := newUnstructured("ConfigMap", "test-cm", "default", map[string]interface{}{
		"data": map[string]interface{}{
			"key1": "val1",
			"key2": "val2",
		},
	})

	configMap, err := toConfigMap(object)
	if err != nil {
		t.Fatalf("toConfigMap() error: %v", err)
	}
	if len(configMap.Data) != 2 || configMap.Data["key1"] != "val1" {
		t.Errorf("Data = %v, want key1=val1", configMap.Data)
	}
}

func TestToConfigMapBinaryData(t *testing.T) {
	object := newUnstructured("ConfigMap", "test-cm", "default", map[string]interface{}{
		"binaryData": map[string]interface{}{
			"file.bin": "aGVsbG8=",
		},
	})

	configMap, err := toConfigMap(object)
	if err != nil {
		t.Fatalf("toConfigMap() error: %v", err)
	}
	if len(configMap.BinaryData) != 1 {
		t.Errorf("BinaryData = %v, want 1 entry", configMap.BinaryData)
	}
}

func TestToConfigMapEmpty(t *testing.T) {
	object := newUnstructured("ConfigMap", "empty-cm", "default", nil)
	configMap, err := toConfigMap(object)
	if err != nil {
		t.Fatalf("toConfigMap() error: %v", err)
	}
	if len(configMap.Data) != 0 {
		t.Errorf("Data = %v, want empty for empty ConfigMap", configMap.Data)
	}
}

func TestToSecretName(t *testing.T) {
	object := newUnstructured("Secret", "my-secret", "default", nil)
	secret, err := toSecret(object)
	if err != nil {
		t.Fatalf("toSecret() error: %v", err)
	}
	if secret.Name != "my-secret" {
		t.Errorf("Name = %q, want %q", secret.Name, "my-secret")
	}
}

func TestToSecretData(t *testing.T) {
	object := newUnstructured("Secret", "my-secret", "default", map[string]interface{}{
		"data": map[string]interface{}{
			"password": "cGFzc3dvcmQ=",
		},
	})

	secret, err := toSecret(object)
	if err != nil {
		t.Fatalf("toSecret() error: %v", err)
	}
	if len(secret.Data) != 1 {
		t.Errorf("Data = %v, want 1 entry", secret.Data)
	}
}

func TestToSecretStringData(t *testing.T) {
	object := newUnstructured("Secret", "my-secret", "default", map[string]interface{}{
		"stringData": map[string]interface{}{
			"token": "abc123",
		},
	})

	secret, err := toSecret(object)
	if err != nil {
		t.Fatalf("toSecret() error: %v", err)
	}
	if secret.StringData["token"] != "abc123" {
		t.Errorf("StringData = %v, want token=abc123", secret.StringData)
	}
}

func TestToSecretType(t *testing.T) {
	object := newUnstructured("Secret", "tls", "default", map[string]interface{}{
		"type": "kubernetes.io/tls",
	})
	secret, err := toSecret(object)
	if err != nil {
		t.Fatalf("toSecret() error: %v", err)
	}
	if string(secret.Type) != "kubernetes.io/tls" {
		t.Errorf("Type = %q, want %q", secret.Type, "kubernetes.io/tls")
	}
}

func TestToPodSpec(t *testing.T) {
	object := newUnstructured("Deployment", "my-app", "default", nil)
	object.Object["spec"] = map[string]interface{}{
		"template": map[string]interface{}{
			"spec": map[string]interface{}{
				"containers": []interface{}{
					map[string]interface{}{"name": "app", "image": "nginx"},
				},
			},
		},
	}

	podSpec, found, err := toPodSpec(object)
	if err != nil {
		t.Fatalf("toPodSpec() error: %v", err)
	}
	if !found {
		t.Fatal("toPodSpec() found = false, want true")
	}
	if len(podSpec.Containers) != 1 {
		t.Errorf("Containers len = %d, want 1", len(podSpec.Containers))
	}
	if podSpec.Containers[0].Name != "app" {
		t.Errorf("Container name = %q, want %q", podSpec.Containers[0].Name, "app")
	}
}

func TestToPodSpecMissing(t *testing.T) {
	object := newUnstructured("Deployment", "empty", "default", nil)
	podSpec, found, err := toPodSpec(object)
	if err != nil {
		t.Fatalf("toPodSpec() error: %v", err)
	}
	if found {
		t.Errorf("toPodSpec() found = true, want false")
	}
	if podSpec != nil {
		t.Errorf("toPodSpec() = %v, want nil", podSpec)
	}
}

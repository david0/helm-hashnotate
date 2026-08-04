package pkg

import (
	"bytes"
	"strings"
	"testing"
)

const testInput = `apiVersion: v1
kind: ConfigMap
metadata:
  name: my-config
  namespace: default
data:
  key1: value1
  key2: value2
---
apiVersion: v1
kind: Secret
metadata:
  name: my-secret
  namespace: default
data:
  password: cGFzc3dvcmQ=
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
  namespace: default
spec:
  template:
    metadata:
      labels:
        app: my-app
    spec:
      containers:
        - name: app
          image: nginx
          envFrom:
            - configMapRef:
                name: my-config
            - secretRef:
                name: my-secret
          env:
            - name: EXTRA
              valueFrom:
                configMapKeyRef:
                  name: my-config
                  key: key1
      volumes:
        - name: config-vol
          configMap:
            name: my-config
`

func TestProcessRenamesConfigMapAndSecret(t *testing.T) {
	var out bytes.Buffer
	err := Process(strings.NewReader(testInput), &out)
	if err != nil {
		t.Fatalf("Process() error: %v", err)
	}

	output := out.String()

	// ConfigMap and Secret should be renamed with hash suffix
	if strings.Contains(output, "name: my-config\n") {
		t.Error("expected ConfigMap to be renamed, but found original name")
	}
	if strings.Contains(output, "name: my-secret\n") {
		t.Error("expected Secret to be renamed, but found original name")
	}
	// Should contain hashed names (6-char suffix)
	if !strings.Contains(output, "my-config-") {
		t.Error("expected ConfigMap with hash suffix")
	}
	if !strings.Contains(output, "my-secret-") {
		t.Error("expected Secret with hash suffix")
	}
}

func TestProcessUpdatesWorkloadReferences(t *testing.T) {
	var out bytes.Buffer
	err := Process(strings.NewReader(testInput), &out)
	if err != nil {
		t.Fatalf("Process() error: %v", err)
	}

	output := out.String()

	// The deployment should reference the hashed names, not the originals
	// Count occurrences of "my-config" that are NOT followed by "-" (i.e., unhashed)
	// All references should now point to my-config-XXXXXX
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Check that workload references use the hashed name
		if trimmed == "name: my-config" || trimmed == "name: my-secret" {
			// This is acceptable only in the metadata of the resource itself
			// but we already renamed it, so this shouldn't appear
			t.Errorf("found unhashed reference: %s", trimmed)
		}
	}
}

func TestProcessSkipAnnotationOnWorkloadIsIgnored(t *testing.T) {
	input := `apiVersion: v1
kind: ConfigMap
metadata:
  name: my-config
  namespace: default
data:
  key1: value1
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
  namespace: default
  annotations:
    hashnotate/skip: "true"
spec:
  template:
    metadata:
      labels:
        app: my-app
    spec:
      containers:
        - name: app
          image: nginx
          envFrom:
            - configMapRef:
                name: my-config
`

	var out bytes.Buffer
	err := Process(strings.NewReader(input), &out)
	if err != nil {
		t.Fatalf("Process() error: %v", err)
	}

	output := out.String()

	// ConfigMap should be renamed
	cmSection := output[:strings.Index(output, "---")]
	if !strings.Contains(cmSection, "my-config-") {
		t.Error("expected ConfigMap to be renamed")
	}

	// Skip annotation on workloads is ignored — references should still be updated
	deploymentSection := output[strings.Index(output, "kind: Deployment"):]
	if !strings.Contains(deploymentSection, "my-config-") {
		t.Error("expected workload references to be updated even with skip annotation on deployment")
	}
}

func TestProcessSkipAnnotationOnConfigMap(t *testing.T) {
	input := `apiVersion: v1
kind: ConfigMap
metadata:
  name: my-config
  namespace: default
  annotations:
    hashnotate/skip: "true"
data:
  key1: value1
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
  namespace: default
spec:
  template:
    metadata:
      labels:
        app: my-app
    spec:
      containers:
        - name: app
          image: nginx
          envFrom:
            - configMapRef:
                name: my-config
`

	var out bytes.Buffer
	err := Process(strings.NewReader(input), &out)
	if err != nil {
		t.Fatalf("Process() error: %v", err)
	}

	output := out.String()

	// ConfigMap should NOT be renamed (skip annotation)
	cmSection := output[:strings.Index(output, "---")]
	if !strings.Contains(cmSection, "name: my-config") {
		t.Error("expected ConfigMap with skip annotation to keep its original name")
	}
	if strings.Contains(cmSection, "my-config-") {
		t.Error("expected ConfigMap with skip annotation to NOT get hash suffix")
	}

	// Workload reference should also remain unchanged
	deploymentSection := output[strings.Index(output, "kind: Deployment"):]
	if !strings.Contains(deploymentSection, "name: my-config") {
		t.Error("expected workload reference to remain unchanged when ConfigMap is skipped")
	}
}

func TestProcessNoReferences(t *testing.T) {
	input := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
  namespace: default
spec:
  template:
    metadata:
      labels:
        app: my-app
    spec:
      containers:
        - name: app
          image: nginx
`

	var out bytes.Buffer
	err := Process(strings.NewReader(input), &out)
	if err != nil {
		t.Fatalf("Process() error: %v", err)
	}

	output := out.String()
	if strings.Contains(output, "my-app-") {
		t.Error("deployment name should not be modified")
	}
}

func TestProcessDeterministicHash(t *testing.T) {
	var out1, out2 bytes.Buffer
	err := Process(strings.NewReader(testInput), &out1)
	if err != nil {
		t.Fatalf("Process() first run error: %v", err)
	}
	err = Process(strings.NewReader(testInput), &out2)
	if err != nil {
		t.Fatalf("Process() second run error: %v", err)
	}

	if out1.String() != out2.String() {
		t.Error("expected deterministic output, got different results")
	}
}

func TestProcessVolumeSecretRef(t *testing.T) {
	input := `apiVersion: v1
kind: Secret
metadata:
  name: tls-secret
  namespace: default
data:
  tls.crt: Y2VydA==
---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: my-sts
  namespace: default
spec:
  template:
    metadata:
      labels:
        app: my-sts
    spec:
      containers:
        - name: app
          image: nginx
      volumes:
        - name: tls
          secret:
            secretName: tls-secret
`

	var out bytes.Buffer
	err := Process(strings.NewReader(input), &out)
	if err != nil {
		t.Fatalf("Process() error: %v", err)
	}

	output := out.String()

	// Secret should be renamed
	if strings.Contains(output, "name: tls-secret\n") {
		t.Error("expected Secret to be renamed")
	}
	if !strings.Contains(output, "tls-secret-") {
		t.Error("expected Secret with hash suffix")
	}

	// Volume reference should be updated
	stsSection := output[strings.Index(output, "kind: StatefulSet"):]
	if strings.Contains(stsSection, "secretName: tls-secret\n") {
		t.Error("expected volume secretName reference to be updated")
	}
}

func TestProcessMissingSecretNotInManifest(t *testing.T) {
	// Simulates sealed-secrets scenario: workload references a secret not in the manifest
	input := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
  namespace: default
spec:
  template:
    metadata:
      labels:
        app: my-app
    spec:
      containers:
        - name: app
          image: nginx
          envFrom:
            - secretRef:
                name: sealed-secret
`

	var out bytes.Buffer
	err := Process(strings.NewReader(input), &out)
	if err != nil {
		t.Fatalf("Process() error: %v", err)
	}

	output := out.String()

	// Reference should remain unchanged since the secret is not in the manifest
	if !strings.Contains(output, "name: sealed-secret") {
		t.Error("expected reference to missing secret to remain unchanged")
	}
}

func TestProcessContentChangeProducedDifferentName(t *testing.T) {
	input1 := `apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
  namespace: default
data:
  url: postgres://localhost/db1
`
	input2 := `apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
  namespace: default
data:
  url: postgres://localhost/db2
`

	var out1, out2 bytes.Buffer
	Process(strings.NewReader(input1), &out1)
	Process(strings.NewReader(input2), &out2)

	if out1.String() == out2.String() {
		t.Error("expected different content to produce different names")
	}

	// Both should have the same base name with different suffixes
	if !strings.Contains(out1.String(), "app-config-") {
		t.Error("expected hash suffix in output 1")
	}
	if !strings.Contains(out2.String(), "app-config-") {
		t.Error("expected hash suffix in output 2")
	}
}

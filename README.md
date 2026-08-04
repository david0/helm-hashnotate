# helm-hashnotate

A Helm post-renderer plugin that appends content hashes to configmap and Secret names, automatically triggering rolling restarts when config content changes. This is the same approach used by kustomize's `configMapGenerator`.



## Installation

```bash
git clone https://github.com/david0/helm-hashnotate
cd helm-hashnotate
go build
helm plugin install .
```

## Usage

Use as a Helm post-renderer:

```bash
helm install my-release ./my-chart --post-renderer hashnotate
helm upgrade my-release ./my-chart --post-renderer hashnotate
```

Or pipe rendered manifests directly:

```bash
helm template my-release ./my-chart | ./helm-hashnotate
```

<details>
<summary>Usage with Helm 3</summary>


### Usage

```bash
helm install my-release ./my-chart --post-renderer ./helm-hashnotate
helm upgrade my-release ./my-chart --post-renderer ./helm-hashnotate
```

Or pipe rendered manifests directly:

```bash
helm template my-release ./my-chart | ./helm-hashnotate
```

</details>

## How It Works

The plugin reads rendered Kubernetes manifests from stdin and:

1. Computes a SHA256 hash of each ConfigMap and Secret's data
2. Appends a 6-character hash suffix to the resource name (e.g., `my-config` → `my-config-a3f2b1`)
3. Updates all references in Deployments, StatefulSets, and DaemonSets

When config content changes, the name changes, and Kubernetes naturally performs a rolling restart. In contrast to controllers like [Reloader](https://github.com/stakater/Reloader), this approach avoids race conditions where a ConfigMap/Secret change triggers a redeployment before the Deployment/StatefulSet referencing it has been updated by helm.

## Skipping Resources

To prevent hash-renaming for a specific configmap/secret, you can add the annotation `hashnotate/skip: true`

## Example

Given a chart with:

```yaml
# configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
data:
  DATABASE_URL: "postgres://localhost/mydb"
---
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
spec:
  selector:
    matchLabels:
      app: my-app
  template:
    metadata:
      labels:
        app: my-app
    spec:
      containers:
        - name: app
          image: my-app:latest
          envFrom:
            - configMapRef:
                name: app-config
```

After running through helm-hashnotate:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config-e3b0c4
data:
  DATABASE_URL: "postgres://localhost/mydb"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
spec:
  selector:
    matchLabels:
      app: my-app
  template:
    metadata:
      labels:
        app: my-app
    spec:
      containers:
        - name: app
          image: my-app:latest
          envFrom:
            - configMapRef:
                name: app-config-e3b0c4
```

When `DATABASE_URL` changes, the hash suffix changes, and Kubernetes performs a rolling restart.

# go-k8s-health-reporter

A command-line tool written in Go that connects to a Kubernetes cluster and prints a health report of all pods across all namespaces.

## Features

- Lists pods grouped by namespace with counts for running, failing, and pending states
- Detects container-level failures that the pod phase alone misses: `CrashLoopBackOff`, `OOMKilled`, `ImagePullBackOff`, `ErrImagePull`, `CreateContainerConfigError`
- Checks init containers separately so stalled init stages are reported correctly
- Works both locally (reads `~/.kube/config`) and when deployed as a pod inside a cluster (uses the mounted service account token automatically)

## Sample Output

```
Cluster Health Report
Generated: 2026-07-02 14:30:00 UTC

NAMESPACE     TOTAL   RUNNING   FAILING   PENDING
────────────────────────────────────────────────────
default       3       2         1         0
kube-system   6       6         0         0

FAILING PODS
────────────────────────────────────────────────────
default   memory-hog   OOMKilled   4 restarts
```

## Prerequisites

- Go 1.22+
- A running Kubernetes cluster (e.g. [minikube](https://minikube.sigs.k8s.io/))
- `~/.kube/config` configured for the target cluster

## Installation

```bash
git clone https://github.com/FerRiosCosta/go-k8s-health-reporter.git
cd go-k8s-health-reporter
go build -o health-reporter .
```

## Usage

```bash
./health-reporter
```

Or

```bash
go run ./main.go
```

The binary reads `$HOME/.kube/config` by default. No flags are required.

## Testing with a Failing Pod

A `memory-hog.yaml` manifest is included to simulate an OOM-killed pod:

```bash
kubectl apply -f memory-hog.yaml
# wait a moment for the pod to be OOM-killed and enter CrashLoopBackOff
./health-reporter
```

The pod requests more memory than its limit allows, causing the OOM killer to fire immediately and the pod to cycle into `CrashLoopBackOff`.

## Project Structure

```
main.go                        # Entry point
internal/
  kubernetes/
    client.go                  # KubeClient interface + real client-go implementation
    fake/                      # Fake client for unit tests
  reporter/
    reporter.go                # Generates the report from pod data
    inspector.go               # Inspects individual pod and container states
    printer.go                 # Formats and writes the report to an io.Writer
    types.go                   # PodStatus, NamespaceSummary, Report types
memory-hog.yaml                # Test manifest: pod that OOMKills immediately
```

## Dependencies

| Module | Purpose |
|---|---|
| `k8s.io/client-go` | Kubernetes API client |
| `k8s.io/api` | Kubernetes API types |
| `k8s.io/apimachinery` | Kubernetes object metadata and utilities |

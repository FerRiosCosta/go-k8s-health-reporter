// internal/reporter/reporter.go
package reporter

import (
	"context"
	"fmt"
	"time"

	k8s "github.com/FerRiosCosta/go-k8s-health-reporter/internal/kubernetes"
)

// Reporter builds health reports from Kubernetes data.
// It depends on the KubeClient interface — never on a concrete
// client-go type — so it works with both real and fake clients.
type Reporter struct {
	kube k8s.KubeClient
}

// New creates a Reporter with the given KubeClient injected.
func New(kube k8s.KubeClient) *Reporter {
	return &Reporter{kube: kube}
}

// Generate fetches all pods from the cluster and builds a health report.
func (r *Reporter) Generate(ctx context.Context) (*Report, error) {
	// Fetch all pods across all namespaces.
	// Passing "" to ListPods returns pods from every namespace.
	pods, err := r.kube.ListPods(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("fetch pods: %w", err)
	}

	report := &Report{
		GeneratedAt: time.Now().UTC(),
	}

	// Group pods by namespace using a map.
	summaries := make(map[string]*NamespaceSummary)

	for _, pod := range pods.Items {
		// getOrCreate avoids the boilerplate of checking if the
		// namespace key exists before writing to the map.
		summary := getOrCreate(summaries, pod.Namespace)
		summary.Total++

		// inspectPod is defined in inspector.go — same package,
		// no import needed.
		status := inspectPod(&pod)

		switch {
		case status.IsFailing:
			summary.Failing++
			report.Failing = append(report.Failing, status)
		case status.IsPending:
			summary.Pending++
			report.Pending = append(report.Pending, status)
		default:
			summary.Running++
		}
	}

	for _, summary := range summaries {
		report.Namespaces = append(report.Namespaces, *summary)
	}

	return report, nil
}

// getOrCreate returns the existing NamespaceSummary for the given namespace
// or creates a new one and registers it in the map.
// Extracted into its own function to keep Generate() readable.
func getOrCreate(m map[string]*NamespaceSummary, namespace string) *NamespaceSummary {
	if s, ok := m[namespace]; ok {
		return s
	}
	s := &NamespaceSummary{Namespace: namespace}
	m[namespace] = s
	return s
}

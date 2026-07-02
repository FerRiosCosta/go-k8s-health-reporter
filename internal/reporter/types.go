// internal/reporter/types.go
package reporter

import "time"

// PodStatus represents the health state of a single pod.
type PodStatus struct {
	Namespace string
	Name      string
	Phase     string // Running, Pending, Failed, Succeeded
	Reason    string // CrashLoopBackOff, OOMKilled, etc. — more specific than Phase
	Restarts  int32  // total restarts across all containers
	IsFailing bool   // true if the pod is in a non-running problem state
	IsPending bool   // true if the pod is waiting to be scheduled or started
}

// NamespaceSummary holds the pod counts for a single namespace.
type NamespaceSummary struct {
	Namespace string
	Total     int
	Running   int
	Failing   int
	Pending   int
}

// Report is the complete cluster health picture.
type Report struct {
	GeneratedAt time.Time
	Namespaces  []NamespaceSummary
	Failing     []PodStatus
	Pending     []PodStatus
}

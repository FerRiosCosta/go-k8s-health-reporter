// internal/reporter/inspector.go
package reporter

import corev1 "k8s.io/api/core/v1"

// inspectPod examines a pod's status and returns a detailed PodStatus.
// It checks container states first — a pod can be in "Running" phase
// while individual containers are in CrashLoopBackOff or OOMKilled.
func inspectPod(pod *corev1.Pod) PodStatus {
	status := PodStatus{
		Namespace: pod.Namespace,
		Name:      pod.Name,
		Phase:     string(pod.Status.Phase),
	}

	// Check init containers first, if one is stuck, main containers
	// will never start and ContainerStatuses will be empty.
	for _, cs := range pod.Status.InitContainerStatuses {
		status.Restarts += cs.RestartCount
		if cs.State.Waiting != nil {
			switch cs.State.Waiting.Reason {
			case "CrashLoopBackOff", "OOMKilled", "ImagePullBackOff",
				"ErrImagePull", "CreateContainerConfigError":
				status.Reason = "init: " + cs.State.Waiting.Reason
				status.IsFailing = true
				return status
			}
		}
	}

	// Sum restart counts and check container states.
	// Must check containers before pod phase — a pod can be "Running"
	// while a container inside it is waiting to restart.
	for _, cs := range pod.Status.ContainerStatuses {
		status.Restarts += cs.RestartCount

		if cs.State.Waiting != nil {
			switch cs.State.Waiting.Reason {
			case "CrashLoopBackOff", "OOMKilled", "ImagePullBackOff",
				"ErrImagePull", "CreateContainerConfigError":
				status.Reason = cs.State.Waiting.Reason
				status.IsFailing = true
				return status
			}
		}

		if cs.State.Terminated != nil {
			reason := cs.State.Terminated.Reason
			if reason == "OOMKilled" || cs.State.Terminated.ExitCode != 0 {
				status.Reason = reason
				status.IsFailing = true
				return status
			}
		}
	}

	// Check pod-level phase for broader failure states.
	switch pod.Status.Phase {
	case corev1.PodFailed:
		status.Reason = pod.Status.Reason
		status.IsFailing = true
	case corev1.PodPending:
		status.Reason = pendingReason(pod)
		status.IsPending = true
	}

	return status
}

// pendingReason extracts why a pod is pending from its conditions.
// The PodScheduled condition contains the human-readable scheduling
// failure message — e.g. "0/1 nodes are available: 1 Insufficient memory."
func pendingReason(pod *corev1.Pod) string {
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodScheduled &&
			condition.Status == corev1.ConditionFalse {
			return condition.Message
		}
	}
	return string(pod.Status.Phase)
}

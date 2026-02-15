package detector

import (
	"time"

	corev1 "k8s.io/api/core/v1"
)

// ErrorType represents different types of pod errors
type ErrorType string

const (
	CreateContainerError ErrorType = "CreateContainerError"
	ImagePullBackOff     ErrorType = "ImagePullBackOff"
	CrashLoopBackOff     ErrorType = "CrashLoopBackOff"
	OOMKilled            ErrorType = "OOMKilled"
	ErrImagePull         ErrorType = "ErrImagePull"
	Unknown              ErrorType = "Unknown"
)

// PodIssue represents a detected issue with a pod
type PodIssue struct {
	Pod          *corev1.Pod
	ErrorType    ErrorType
	Reason       string
	Message      string
	RestartCount int32
	Age          time.Duration
	Container    string
}

// Detector detects issues in pods
type Detector struct{}

// NewDetector creates a new detector
func NewDetector() *Detector {
	return &Detector{}
}

// DetectIssues analyzes a pod and returns any detected issues
func (d *Detector) DetectIssues(pod *corev1.Pod) []PodIssue {
	var issues []PodIssue

	// Check pod status
	for _, containerStatus := range pod.Status.ContainerStatuses {
		issue := d.checkContainerStatus(pod, &containerStatus)
		if issue != nil {
			issues = append(issues, *issue)
		}
	}

	// Check init container status
	for _, containerStatus := range pod.Status.InitContainerStatuses {
		issue := d.checkContainerStatus(pod, &containerStatus)
		if issue != nil {
			issues = append(issues, *issue)
		}
	}

	return issues
}

func (d *Detector) checkContainerStatus(pod *corev1.Pod, cs *corev1.ContainerStatus) *PodIssue {
	// Check waiting state
	if cs.State.Waiting != nil {
		errorType := classifyWaitingReason(cs.State.Waiting.Reason)
		if errorType != Unknown {
			return &PodIssue{
				Pod:          pod,
				ErrorType:    errorType,
				Reason:       cs.State.Waiting.Reason,
				Message:      cs.State.Waiting.Message,
				RestartCount: cs.RestartCount,
				Age:          time.Since(pod.CreationTimestamp.Time),
				Container:    cs.Name,
			}
		}
	}

	// Check terminated state
	if cs.State.Terminated != nil {
		if cs.State.Terminated.Reason == "OOMKilled" {
			return &PodIssue{
				Pod:          pod,
				ErrorType:    OOMKilled,
				Reason:       cs.State.Terminated.Reason,
				Message:      cs.State.Terminated.Message,
				RestartCount: cs.RestartCount,
				Age:          time.Since(pod.CreationTimestamp.Time),
				Container:    cs.Name,
			}
		}
	}

	// Check for crash loop
	if cs.RestartCount > 0 && cs.State.Waiting != nil {
		if cs.State.Waiting.Reason == "CrashLoopBackOff" {
			return &PodIssue{
				Pod:          pod,
				ErrorType:    CrashLoopBackOff,
				Reason:       cs.State.Waiting.Reason,
				Message:      cs.State.Waiting.Message,
				RestartCount: cs.RestartCount,
				Age:          time.Since(pod.CreationTimestamp.Time),
				Container:    cs.Name,
			}
		}
	}

	return nil
}

func classifyWaitingReason(reason string) ErrorType {
	switch reason {
	case "CreateContainerError", "CreateContainerConfigError":
		return CreateContainerError
	case "ImagePullBackOff":
		return ImagePullBackOff
	case "ErrImagePull":
		return ErrImagePull
	case "CrashLoopBackOff":
		return CrashLoopBackOff
	default:
		return Unknown
	}
}

// MatchesRule checks if a pod issue matches the given detector configuration
func (issue *PodIssue) MatchesRule(errorType string, minAge time.Duration, minRestarts int32) bool {
	if errorType != "" && string(issue.ErrorType) != errorType {
		return false
	}

	if minAge > 0 && issue.Age < minAge {
		return false
	}

	if minRestarts > 0 && issue.RestartCount < minRestarts {
		return false
	}

	return true
}

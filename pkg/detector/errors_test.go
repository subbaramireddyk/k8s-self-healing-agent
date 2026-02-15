package detector

import (
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestDetectIssues_CrashLoopBackOff(t *testing.T) {
	detector := NewDetector()

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pod",
			Namespace: "default",
			CreationTimestamp: metav1.Time{
				Time: time.Now().Add(-10 * time.Minute),
			},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "test-container",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "CrashLoopBackOff",
							Message: "Back-off restarting failed container",
						},
					},
					RestartCount: 5,
				},
			},
		},
	}

	issues := detector.DetectIssues(pod)

	if len(issues) != 1 {
		t.Fatalf("Expected 1 issue, got %d", len(issues))
	}

	issue := issues[0]
	if issue.ErrorType != CrashLoopBackOff {
		t.Errorf("Expected error type CrashLoopBackOff, got %v", issue.ErrorType)
	}

	if issue.RestartCount != 5 {
		t.Errorf("Expected restart count 5, got %d", issue.RestartCount)
	}

	if issue.Container != "test-container" {
		t.Errorf("Expected container name test-container, got %s", issue.Container)
	}
}

func TestDetectIssues_ImagePullBackOff(t *testing.T) {
	detector := NewDetector()

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "image-pull-pod",
			Namespace: "default",
			CreationTimestamp: metav1.Time{
				Time: time.Now().Add(-5 * time.Minute),
			},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "app",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "ImagePullBackOff",
							Message: "Back-off pulling image",
						},
					},
					RestartCount: 0,
				},
			},
		},
	}

	issues := detector.DetectIssues(pod)

	if len(issues) != 1 {
		t.Fatalf("Expected 1 issue, got %d", len(issues))
	}

	if issues[0].ErrorType != ImagePullBackOff {
		t.Errorf("Expected ImagePullBackOff, got %v", issues[0].ErrorType)
	}
}

func TestDetectIssues_OOMKilled(t *testing.T) {
	detector := NewDetector()

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "oom-pod",
			Namespace: "default",
			CreationTimestamp: metav1.Time{
				Time: time.Now().Add(-3 * time.Minute),
			},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "memory-hog",
					State: corev1.ContainerState{
						Terminated: &corev1.ContainerStateTerminated{
							Reason:  "OOMKilled",
							Message: "Container killed due to OOM",
						},
					},
					RestartCount: 2,
				},
			},
		},
	}

	issues := detector.DetectIssues(pod)

	if len(issues) != 1 {
		t.Fatalf("Expected 1 issue, got %d", len(issues))
	}

	if issues[0].ErrorType != OOMKilled {
		t.Errorf("Expected OOMKilled, got %v", issues[0].ErrorType)
	}
}

func TestDetectIssues_CreateContainerError(t *testing.T) {
	detector := NewDetector()

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "config-error-pod",
			Namespace: "default",
			CreationTimestamp: metav1.Time{
				Time: time.Now().Add(-15 * time.Minute),
			},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "app",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "CreateContainerConfigError",
							Message: "Error creating container config",
						},
					},
					RestartCount: 3,
				},
			},
		},
	}

	issues := detector.DetectIssues(pod)

	if len(issues) != 1 {
		t.Fatalf("Expected 1 issue, got %d", len(issues))
	}

	if issues[0].ErrorType != CreateContainerError {
		t.Errorf("Expected CreateContainerError, got %v", issues[0].ErrorType)
	}
}

func TestDetectIssues_HealthyPod(t *testing.T) {
	detector := NewDetector()

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "healthy-pod",
			Namespace: "default",
			CreationTimestamp: metav1.Time{
				Time: time.Now().Add(-30 * time.Minute),
			},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "app",
					State: corev1.ContainerState{
						Running: &corev1.ContainerStateRunning{
							StartedAt: metav1.Time{Time: time.Now().Add(-30 * time.Minute)},
						},
					},
					RestartCount: 0,
				},
			},
		},
	}

	issues := detector.DetectIssues(pod)

	if len(issues) != 0 {
		t.Errorf("Expected no issues for healthy pod, got %d", len(issues))
	}
}

func TestMatchesRule(t *testing.T) {
	issue := PodIssue{
		ErrorType:    CrashLoopBackOff,
		RestartCount: 5,
		Age:          10 * time.Minute,
	}

	tests := []struct {
		name        string
		errorType   string
		minAge      time.Duration
		minRestarts int32
		expected    bool
	}{
		{
			name:        "exact match",
			errorType:   "CrashLoopBackOff",
			minAge:      5 * time.Minute,
			minRestarts: 3,
			expected:    true,
		},
		{
			name:        "age too young",
			errorType:   "CrashLoopBackOff",
			minAge:      15 * time.Minute,
			minRestarts: 3,
			expected:    false,
		},
		{
			name:        "restart count too low",
			errorType:   "CrashLoopBackOff",
			minAge:      5 * time.Minute,
			minRestarts: 10,
			expected:    false,
		},
		{
			name:        "wrong error type",
			errorType:   "ImagePullBackOff",
			minAge:      5 * time.Minute,
			minRestarts: 3,
			expected:    false,
		},
		{
			name:        "empty error type matches all",
			errorType:   "",
			minAge:      5 * time.Minute,
			minRestarts: 3,
			expected:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := issue.MatchesRule(tt.errorType, tt.minAge, tt.minRestarts)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestClassifyWaitingReason(t *testing.T) {
	tests := []struct {
		reason   string
		expected ErrorType
	}{
		{"CreateContainerError", CreateContainerError},
		{"CreateContainerConfigError", CreateContainerError},
		{"ImagePullBackOff", ImagePullBackOff},
		{"ErrImagePull", ErrImagePull},
		{"CrashLoopBackOff", CrashLoopBackOff},
		{"SomeUnknownError", Unknown},
	}

	for _, tt := range tests {
		t.Run(tt.reason, func(t *testing.T) {
			result := classifyWaitingReason(tt.reason)
			if result != tt.expected {
				t.Errorf("Expected %v for reason %s, got %v", tt.expected, tt.reason, result)
			}
		})
	}
}

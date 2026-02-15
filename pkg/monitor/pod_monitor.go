package monitor

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/detector"
)

// PodMonitor monitors pod health
type PodMonitor struct {
	clientset         *kubernetes.Clientset
	logger            *zap.Logger
	detector          *detector.Detector
	namespaces        []string
	excludeNamespaces []string
}

// NewPodMonitor creates a new pod monitor
func NewPodMonitor(clientset *kubernetes.Clientset, logger *zap.Logger, namespaces, excludeNamespaces []string) *PodMonitor {
	return &PodMonitor{
		clientset:         clientset,
		logger:            logger,
		detector:          detector.NewDetector(),
		namespaces:        namespaces,
		excludeNamespaces: excludeNamespaces,
	}
}

// CheckPods checks all pods in configured namespaces
func (m *PodMonitor) CheckPods(ctx context.Context) ([]detector.PodIssue, error) {
	var allIssues []detector.PodIssue

	namespaces := m.namespaces
	if len(namespaces) == 0 {
		// Get all namespaces
		nsList, err := m.clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to list namespaces: %w", err)
		}
		for _, ns := range nsList.Items {
			namespaces = append(namespaces, ns.Name)
		}
	}

	for _, ns := range namespaces {
		if m.isExcluded(ns) {
			m.logger.Debug("Skipping excluded namespace", zap.String("namespace", ns))
			continue
		}

		issues, err := m.checkNamespace(ctx, ns)
		if err != nil {
			m.logger.Error("Failed to check namespace",
				zap.String("namespace", ns),
				zap.Error(err))
			continue
		}

		allIssues = append(allIssues, issues...)
	}

	return allIssues, nil
}

func (m *PodMonitor) checkNamespace(ctx context.Context, namespace string) ([]detector.PodIssue, error) {
	pods, err := m.clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods in namespace %s: %w", namespace, err)
	}

	var issues []detector.PodIssue
	for i := range pods.Items {
		pod := &pods.Items[i]
		podIssues := m.detector.DetectIssues(pod)
		if len(podIssues) > 0 {
			m.logger.Info("Detected issues in pod",
				zap.String("namespace", pod.Namespace),
				zap.String("pod", pod.Name),
				zap.Int("issueCount", len(podIssues)))
			issues = append(issues, podIssues...)
		}
	}

	return issues, nil
}

func (m *PodMonitor) isExcluded(namespace string) bool {
	for _, excluded := range m.excludeNamespaces {
		if namespace == excluded {
			return true
		}
	}
	return false
}

// GetPod retrieves a specific pod
func (m *PodMonitor) GetPod(ctx context.Context, namespace, name string) (*corev1.Pod, error) {
	pod, err := m.clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get pod %s/%s: %w", namespace, name, err)
	}
	return pod, nil
}

// WatchPods watches for pod events
func (m *PodMonitor) WatchPods(ctx context.Context) error {
	// This is a placeholder for future watch implementation
	// For now, we'll use polling via CheckPods
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			_, err := m.CheckPods(ctx)
			if err != nil {
				m.logger.Error("Failed to check pods", zap.Error(err))
			}
		}
	}
}

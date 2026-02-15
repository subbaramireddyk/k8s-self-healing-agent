package actions

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/config"
	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/detector"
)

// ActionType represents the type of remediation action
type ActionType string

const (
	ActionDelete  ActionType = "delete"
	ActionRestart ActionType = "restart"
	ActionScale   ActionType = "scale"
	ActionAlert   ActionType = "alert"
)

// ActionResult represents the result of an action
type ActionResult struct {
	Success   bool
	Action    ActionType
	Pod       *corev1.Pod
	Message   string
	Timestamp time.Time
	Error     error
}

// Executor executes remediation actions
type Executor struct {
	clientset *kubernetes.Clientset
	logger    *zap.Logger
	dryRun    bool
}

// NewExecutor creates a new action executor
func NewExecutor(clientset *kubernetes.Clientset, logger *zap.Logger, dryRun bool) *Executor {
	return &Executor{
		clientset: clientset,
		logger:    logger,
		dryRun:    dryRun,
	}
}

// Execute executes an action based on the rule
func (e *Executor) Execute(ctx context.Context, issue detector.PodIssue, action config.ActionConfig) (*ActionResult, error) {
	result := &ActionResult{
		Pod:       issue.Pod,
		Timestamp: time.Now(),
	}

	switch ActionType(action.Type) {
	case ActionDelete:
		result.Action = ActionDelete
		err := e.deletePod(ctx, issue.Pod)
		if err != nil {
			result.Error = err
			result.Message = fmt.Sprintf("Failed to delete pod: %v", err)
		} else {
			result.Success = true
			result.Message = "Pod deleted successfully"
		}

	case ActionRestart:
		result.Action = ActionRestart
		err := e.restartPod(ctx, issue.Pod)
		if err != nil {
			result.Error = err
			result.Message = fmt.Sprintf("Failed to restart pod: %v", err)
		} else {
			result.Success = true
			result.Message = "Pod restarted successfully"
		}

	case ActionScale:
		result.Action = ActionScale
		err := e.scalePod(ctx, issue.Pod, action.ScaleReplicas)
		if err != nil {
			result.Error = err
			result.Message = fmt.Sprintf("Failed to scale: %v", err)
		} else {
			result.Success = true
			result.Message = fmt.Sprintf("Scaled to %d replicas", action.ScaleReplicas)
		}

	case ActionAlert:
		result.Action = ActionAlert
		result.Success = true
		result.Message = "Alert-only action, no remediation performed"

	default:
		return nil, fmt.Errorf("unknown action type: %s", action.Type)
	}

	e.logger.Info("Action executed",
		zap.String("action", string(result.Action)),
		zap.String("pod", issue.Pod.Name),
		zap.String("namespace", issue.Pod.Namespace),
		zap.Bool("success", result.Success),
		zap.String("message", result.Message),
		zap.Bool("dryRun", e.dryRun))

	return result, nil
}

func (e *Executor) deletePod(ctx context.Context, pod *corev1.Pod) error {
	if e.dryRun {
		e.logger.Info("[DRY RUN] Would delete pod",
			zap.String("pod", pod.Name),
			zap.String("namespace", pod.Namespace))
		return nil
	}

	deleteOptions := metav1.DeleteOptions{
		GracePeriodSeconds: new(int64), // Immediate deletion
	}
	*deleteOptions.GracePeriodSeconds = 0

	err := e.clientset.CoreV1().Pods(pod.Namespace).Delete(ctx, pod.Name, deleteOptions)
	if err != nil {
		return fmt.Errorf("failed to delete pod: %w", err)
	}

	e.logger.Info("Pod deleted",
		zap.String("pod", pod.Name),
		zap.String("namespace", pod.Namespace))

	return nil
}

func (e *Executor) restartPod(ctx context.Context, pod *corev1.Pod) error {
	// Restart is effectively a delete (controller will recreate)
	return e.deletePod(ctx, pod)
}

func (e *Executor) scalePod(ctx context.Context, pod *corev1.Pod, replicas int32) error {
	if e.dryRun {
		e.logger.Info("[DRY RUN] Would scale deployment",
			zap.String("pod", pod.Name),
			zap.String("namespace", pod.Namespace),
			zap.Int32("replicas", replicas))
		return nil
	}

	// Find the owning deployment/replicaset
	for _, owner := range pod.OwnerReferences {
		if owner.Kind == "ReplicaSet" {
			// Get the ReplicaSet to find the Deployment
			rs, err := e.clientset.AppsV1().ReplicaSets(pod.Namespace).Get(ctx, owner.Name, metav1.GetOptions{})
			if err != nil {
				return fmt.Errorf("failed to get replicaset: %w", err)
			}

			// Find the Deployment
			for _, rsOwner := range rs.OwnerReferences {
				if rsOwner.Kind == "Deployment" {
					deployment, err := e.clientset.AppsV1().Deployments(pod.Namespace).Get(ctx, rsOwner.Name, metav1.GetOptions{})
					if err != nil {
						return fmt.Errorf("failed to get deployment: %w", err)
					}

					// Scale the deployment
					deployment.Spec.Replicas = &replicas
					_, err = e.clientset.AppsV1().Deployments(pod.Namespace).Update(ctx, deployment, metav1.UpdateOptions{})
					if err != nil {
						return fmt.Errorf("failed to scale deployment: %w", err)
					}

					e.logger.Info("Deployment scaled",
						zap.String("deployment", deployment.Name),
						zap.String("namespace", pod.Namespace),
						zap.Int32("replicas", replicas))

					return nil
				}
			}
		}
	}

	return fmt.Errorf("could not find deployment for pod")
}

package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/actions"
	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/detector"
)

// SlackNotifier sends notifications to Slack
type SlackNotifier struct {
	webhookURL      string
	approvalTimeout time.Duration
	logger          *zap.Logger
}

// NewSlackNotifier creates a new Slack notifier
func NewSlackNotifier(webhookURL string, approvalTimeout time.Duration, logger *zap.Logger) *SlackNotifier {
	return &SlackNotifier{
		webhookURL:      webhookURL,
		approvalTimeout: approvalTimeout,
		logger:          logger,
	}
}

// SendAlert sends an alert to Slack
func (s *SlackNotifier) SendAlert(ctx context.Context, issue detector.PodIssue, severity string) error {
	message := s.createAlertMessage(issue, severity)
	return s.sendMessage(ctx, message)
}

// SendApprovalRequest sends an approval request to Slack
func (s *SlackNotifier) SendApprovalRequest(ctx context.Context, issue detector.PodIssue, actionType string) (bool, error) {
	message := s.createApprovalMessage(issue, actionType)
	if err := s.sendMessage(ctx, message); err != nil {
		return false, err
	}

	// For MVP, auto-approve
	s.logger.Info("Approval request sent to Slack (auto-approved for MVP)",
		zap.String("pod", issue.Pod.Name),
		zap.String("action", actionType))

	return true, nil
}

// SendActionResult sends action result to Slack
func (s *SlackNotifier) SendActionResult(ctx context.Context, result *actions.ActionResult) error {
	message := s.createResultMessage(result)
	return s.sendMessage(ctx, message)
}

func (s *SlackNotifier) createAlertMessage(issue detector.PodIssue, severity string) map[string]interface{} {
	var color string
	switch severity {
	case "critical":
		color = "#FF0000"
	case "high":
		color = "#FFA500"
	default:
		color = "#36A64F"
	}

	return map[string]interface{}{
		"text": "🚨 Pod Issue Detected",
		"attachments": []map[string]interface{}{
			{
				"color": color,
				"fields": []map[string]interface{}{
					{"title": "Pod", "value": issue.Pod.Name, "short": true},
					{"title": "Namespace", "value": issue.Pod.Namespace, "short": true},
					{"title": "Error Type", "value": string(issue.ErrorType), "short": true},
					{"title": "Container", "value": issue.Container, "short": true},
					{"title": "Restart Count", "value": fmt.Sprintf("%d", issue.RestartCount), "short": true},
					{"title": "Age", "value": issue.Age.String(), "short": true},
					{"title": "Severity", "value": severity, "short": true},
					{"title": "Reason", "value": issue.Reason, "short": false},
					{"title": "Message", "value": issue.Message, "short": false},
				},
			},
		},
	}
}

func (s *SlackNotifier) createApprovalMessage(issue detector.PodIssue, actionType string) map[string]interface{} {
	return map[string]interface{}{
		"text": "⚠️ Approval Required",
		"attachments": []map[string]interface{}{
			{
				"color": "#FFA500",
				"fields": []map[string]interface{}{
					{"title": "Action", "value": actionType, "short": true},
					{"title": "Pod", "value": issue.Pod.Name, "short": true},
					{"title": "Namespace", "value": issue.Pod.Namespace, "short": true},
					{"title": "Error Type", "value": string(issue.ErrorType), "short": true},
				},
				"actions": []map[string]interface{}{
					{
						"type":  "button",
						"text":  "✅ Approve",
						"value": "approve",
						"style": "primary",
					},
					{
						"type":  "button",
						"text":  "❌ Deny",
						"value": "deny",
						"style": "danger",
					},
				},
			},
		},
	}
}

func (s *SlackNotifier) createResultMessage(result *actions.ActionResult) map[string]interface{} {
	status := "✅ Success"
	color := "#36A64F"
	if !result.Success {
		status = "❌ Failed"
		color = "#FF0000"
	}

	return map[string]interface{}{
		"text": fmt.Sprintf("%s Action Executed", status),
		"attachments": []map[string]interface{}{
			{
				"color": color,
				"fields": []map[string]interface{}{
					{"title": "Action", "value": string(result.Action), "short": true},
					{"title": "Pod", "value": result.Pod.Name, "short": true},
					{"title": "Namespace", "value": result.Pod.Namespace, "short": true},
					{"title": "Timestamp", "value": result.Timestamp.Format(time.RFC3339), "short": true},
					{"title": "Message", "value": result.Message, "short": false},
				},
			},
		},
	}
}

func (s *SlackNotifier) sendMessage(ctx context.Context, message map[string]interface{}) error {
	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.webhookURL, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Slack webhook returned status %d", resp.StatusCode)
	}

	return nil
}

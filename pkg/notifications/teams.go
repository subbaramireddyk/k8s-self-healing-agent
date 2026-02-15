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

// TeamsNotifier sends notifications to Microsoft Teams
type TeamsNotifier struct {
	webhookURL      string
	approvalTimeout time.Duration
	logger          *zap.Logger
}

// NewTeamsNotifier creates a new Teams notifier
func NewTeamsNotifier(webhookURL string, approvalTimeout time.Duration, logger *zap.Logger) *TeamsNotifier {
	return &TeamsNotifier{
		webhookURL:      webhookURL,
		approvalTimeout: approvalTimeout,
		logger:          logger,
	}
}

// SendAlert sends an alert to Teams
func (t *TeamsNotifier) SendAlert(ctx context.Context, issue detector.PodIssue, severity string) error {
	card := t.createAlertCard(issue, severity)
	return t.sendCard(ctx, card)
}

// SendApprovalRequest sends an approval request to Teams
func (t *TeamsNotifier) SendApprovalRequest(ctx context.Context, issue detector.PodIssue, actionType string) (bool, error) {
	card := t.createApprovalCard(issue, actionType)
	if err := t.sendCard(ctx, card); err != nil {
		return false, err
	}

	// For MVP, we'll return true to approve automatically
	// In production, this would wait for user response via webhook
	t.logger.Info("Approval request sent to Teams (auto-approved for MVP)",
		zap.String("pod", issue.Pod.Name),
		zap.String("action", actionType))

	return true, nil
}

// SendActionResult sends action result to Teams
func (t *TeamsNotifier) SendActionResult(ctx context.Context, result *actions.ActionResult) error {
	card := t.createResultCard(result)
	return t.sendCard(ctx, card)
}

func (t *TeamsNotifier) createAlertCard(issue detector.PodIssue, severity string) map[string]interface{} {
	return map[string]interface{}{
		"type": "message",
		"attachments": []map[string]interface{}{
			{
				"contentType": "application/vnd.microsoft.card.adaptive",
				"content": map[string]interface{}{
					"type": "AdaptiveCard",
					"body": []map[string]interface{}{
						{
							"type":   "TextBlock",
							"size":   "Large",
							"weight": "Bolder",
							"text":   "🚨 Pod Issue Detected",
						},
						{
							"type": "FactSet",
							"facts": []map[string]string{
								{"title": "Pod", "value": issue.Pod.Name},
								{"title": "Namespace", "value": issue.Pod.Namespace},
								{"title": "Error Type", "value": string(issue.ErrorType)},
								{"title": "Container", "value": issue.Container},
								{"title": "Restart Count", "value": fmt.Sprintf("%d", issue.RestartCount)},
								{"title": "Age", "value": issue.Age.String()},
								{"title": "Severity", "value": severity},
							},
						},
						{
							"type": "TextBlock",
							"text": fmt.Sprintf("**Reason:** %s", issue.Reason),
							"wrap": true,
						},
						{
							"type": "TextBlock",
							"text": fmt.Sprintf("**Message:** %s", issue.Message),
							"wrap": true,
						},
					},
					"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
					"version": "1.4",
				},
			},
		},
	}
}

func (t *TeamsNotifier) createApprovalCard(issue detector.PodIssue, actionType string) map[string]interface{} {
	return map[string]interface{}{
		"type": "message",
		"attachments": []map[string]interface{}{
			{
				"contentType": "application/vnd.microsoft.card.adaptive",
				"content": map[string]interface{}{
					"type": "AdaptiveCard",
					"body": []map[string]interface{}{
						{
							"type":   "TextBlock",
							"size":   "Large",
							"weight": "Bolder",
							"text":   "⚠️ Approval Required",
						},
						{
							"type": "TextBlock",
							"text": fmt.Sprintf("Action: **%s**", actionType),
							"wrap": true,
						},
						{
							"type": "FactSet",
							"facts": []map[string]string{
								{"title": "Pod", "value": issue.Pod.Name},
								{"title": "Namespace", "value": issue.Pod.Namespace},
								{"title": "Error Type", "value": string(issue.ErrorType)},
								{"title": "Restart Count", "value": fmt.Sprintf("%d", issue.RestartCount)},
							},
						},
					},
					"actions": []map[string]interface{}{
						{
							"type":  "Action.Submit",
							"title": "✅ Approve",
							"data": map[string]string{
								"action":    "approve",
								"pod":       issue.Pod.Name,
								"namespace": issue.Pod.Namespace,
							},
						},
						{
							"type":  "Action.Submit",
							"title": "❌ Deny",
							"data": map[string]string{
								"action":    "deny",
								"pod":       issue.Pod.Name,
								"namespace": issue.Pod.Namespace,
							},
						},
					},
					"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
					"version": "1.4",
				},
			},
		},
	}
}

func (t *TeamsNotifier) createResultCard(result *actions.ActionResult) map[string]interface{} {
	status := "✅ Success"
	if !result.Success {
		status = "❌ Failed"
	}

	return map[string]interface{}{
		"type": "message",
		"attachments": []map[string]interface{}{
			{
				"contentType": "application/vnd.microsoft.card.adaptive",
				"content": map[string]interface{}{
					"type": "AdaptiveCard",
					"body": []map[string]interface{}{
						{
							"type":   "TextBlock",
							"size":   "Large",
							"weight": "Bolder",
							"text":   fmt.Sprintf("%s Action Executed", status),
						},
						{
							"type": "FactSet",
							"facts": []map[string]string{
								{"title": "Action", "value": string(result.Action)},
								{"title": "Pod", "value": result.Pod.Name},
								{"title": "Namespace", "value": result.Pod.Namespace},
								{"title": "Timestamp", "value": result.Timestamp.Format(time.RFC3339)},
							},
						},
						{
							"type": "TextBlock",
							"text": fmt.Sprintf("**Message:** %s", result.Message),
							"wrap": true,
						},
					},
					"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
					"version": "1.4",
				},
			},
		},
	}
}

func (t *TeamsNotifier) sendCard(ctx context.Context, card map[string]interface{}) error {
	payload, err := json.Marshal(card)
	if err != nil {
		return fmt.Errorf("failed to marshal card: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", t.webhookURL, bytes.NewBuffer(payload))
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
		return fmt.Errorf("Teams webhook returned status %d", resp.StatusCode)
	}

	return nil
}

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/actions"
	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/config"
	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/detector"
	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/k8s"
	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/monitor"
	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/notifications"
)

var (
	configPath = flag.String("config", "", "Path to configuration file")
	version    = "dev"
)

func main() {
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid configuration: %v\n", err)
		os.Exit(1)
	}

	// Setup logger
	logger, err := setupLogger(cfg.Logging)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to setup logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting K8s Self-Healing Agent",
		zap.String("version", version),
		zap.String("mode", cfg.Agent.Mode),
		zap.Bool("dryRun", cfg.Agent.DryRun))

	// Create Kubernetes client
	k8sClient, err := k8s.NewClient(cfg.Kubernetes.InCluster, cfg.Kubernetes.Kubeconfig)
	if err != nil {
		logger.Fatal("Failed to create Kubernetes client", zap.Error(err))
	}

	// Health check
	ctx := context.Background()
	if err := k8sClient.HealthCheck(ctx); err != nil {
		logger.Fatal("Kubernetes health check failed", zap.Error(err))
	}
	logger.Info("Connected to Kubernetes cluster")

	// Create monitor
	podMonitor := monitor.NewPodMonitor(
		k8sClient.Clientset,
		logger,
		cfg.Agent.Namespaces,
		cfg.Agent.ExcludeNamespaces,
	)

	// Create action executor
	executor := actions.NewExecutor(k8sClient.Clientset, logger, cfg.Agent.DryRun)

	// Create notifiers
	var teamsNotifier *notifications.TeamsNotifier
	var slackNotifier *notifications.SlackNotifier

	if cfg.Notifications.Teams.Enabled {
		teamsNotifier = notifications.NewTeamsNotifier(
			cfg.Notifications.Teams.WebhookURL,
			cfg.Notifications.Teams.ApprovalTimeout,
			logger,
		)
		logger.Info("Teams notifications enabled")
	}

	if cfg.Notifications.Slack.Enabled {
		slackNotifier = notifications.NewSlackNotifier(
			cfg.Notifications.Slack.WebhookURL,
			cfg.Notifications.Slack.ApprovalTimeout,
			logger,
		)
		logger.Info("Slack notifications enabled")
	}

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Received shutdown signal, stopping...")
		cancel()
	}()

	// Start main loop
	logger.Info("Starting monitoring loop",
		zap.Duration("interval", cfg.Agent.CheckInterval))

	ticker := time.NewTicker(cfg.Agent.CheckInterval)
	defer ticker.Stop()

	// Run immediately on startup
	processIssues(ctx, cfg, podMonitor, executor, teamsNotifier, slackNotifier, logger)

	for {
		select {
		case <-ctx.Done():
			logger.Info("Shutting down gracefully")
			return
		case <-ticker.C:
			processIssues(ctx, cfg, podMonitor, executor, teamsNotifier, slackNotifier, logger)
		}
	}
}

func processIssues(
	ctx context.Context,
	cfg *config.Config,
	podMonitor *monitor.PodMonitor,
	executor *actions.Executor,
	teamsNotifier *notifications.TeamsNotifier,
	slackNotifier *notifications.SlackNotifier,
	logger *zap.Logger,
) {
	// Check all pods
	issues, err := podMonitor.CheckPods(ctx)
	if err != nil {
		logger.Error("Failed to check pods", zap.Error(err))
		return
	}

	if len(issues) == 0 {
		logger.Debug("No issues detected")
		return
	}

	logger.Info("Issues detected", zap.Int("count", len(issues)))

	// Process each issue
	for _, issue := range issues {
		// Find matching rule
		rule := findMatchingRule(cfg.Rules, issue)
		if rule == nil {
			logger.Debug("No matching rule for issue",
				zap.String("pod", issue.Pod.Name),
				zap.String("errorType", string(issue.ErrorType)))
			continue
		}

		if !rule.Enabled {
			logger.Debug("Rule disabled, skipping",
				zap.String("rule", rule.Name))
			continue
		}

		logger.Info("Processing issue with rule",
			zap.String("pod", issue.Pod.Name),
			zap.String("rule", rule.Name),
			zap.String("action", rule.Action.Type))

		// Send notification
		if teamsNotifier != nil {
			if err := teamsNotifier.SendAlert(ctx, issue, rule.Notification.Severity); err != nil {
				logger.Error("Failed to send Teams alert", zap.Error(err))
			}
		}

		if slackNotifier != nil {
			if err := slackNotifier.SendAlert(ctx, issue, rule.Notification.Severity); err != nil {
				logger.Error("Failed to send Slack alert", zap.Error(err))
			}
		}

		// Handle approval if required
		approved := true
		if rule.Action.RequireApproval && cfg.Agent.Mode == "manual" {
			if teamsNotifier != nil {
				approved, err = teamsNotifier.SendApprovalRequest(ctx, issue, rule.Action.Type)
				if err != nil {
					logger.Error("Failed to send Teams approval request", zap.Error(err))
					continue
				}
			} else if slackNotifier != nil {
				approved, err = slackNotifier.SendApprovalRequest(ctx, issue, rule.Action.Type)
				if err != nil {
					logger.Error("Failed to send Slack approval request", zap.Error(err))
					continue
				}
			}
		}

		if !approved {
			logger.Info("Action not approved, skipping",
				zap.String("pod", issue.Pod.Name),
				zap.String("action", rule.Action.Type))
			continue
		}

		// Execute action (unless alert-only)
		if rule.Action.Type != "alert" {
			result, err := executor.Execute(ctx, issue, rule.Action)
			if err != nil {
				logger.Error("Failed to execute action",
					zap.String("pod", issue.Pod.Name),
					zap.Error(err))
				continue
			}

			// Send result notification
			if teamsNotifier != nil {
				if err := teamsNotifier.SendActionResult(ctx, result); err != nil {
					logger.Error("Failed to send Teams result", zap.Error(err))
				}
			}

			if slackNotifier != nil {
				if err := slackNotifier.SendActionResult(ctx, result); err != nil {
					logger.Error("Failed to send Slack result", zap.Error(err))
				}
			}
		}
	}
}

func findMatchingRule(rules []config.Rule, issue detector.PodIssue) *config.Rule {
	for i := range rules {
		rule := &rules[i]
		if issue.MatchesRule(
			rule.Detector.ErrorType,
			rule.Detector.MinAge,
			rule.Detector.MinRestarts,
		) {
			return rule
		}
	}
	return nil
}

func setupLogger(cfg config.LoggingConfig) (*zap.Logger, error) {
	var zapConfig zap.Config

	if cfg.Format == "json" {
		zapConfig = zap.NewProductionConfig()
	} else {
		zapConfig = zap.NewDevelopmentConfig()
		zapConfig.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	// Set log level
	level := zapcore.InfoLevel
	switch cfg.Level {
	case "debug":
		level = zapcore.DebugLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	}
	zapConfig.Level = zap.NewAtomicLevelAt(level)

	return zapConfig.Build()
}

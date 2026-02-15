package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Agent         AgentConfig         `mapstructure:"agent"`
	Notifications NotificationsConfig `mapstructure:"notifications"`
	Kubernetes    KubernetesConfig    `mapstructure:"kubernetes"`
	Logging       LoggingConfig       `mapstructure:"logging"`
	Rules         []Rule              `mapstructure:"rules"`
}

// AgentConfig contains agent-specific configuration
type AgentConfig struct {
	Mode              string        `mapstructure:"mode"` // "autonomous" or "manual"
	CheckInterval     time.Duration `mapstructure:"checkInterval"`
	Namespaces        []string      `mapstructure:"namespaces"`
	ExcludeNamespaces []string      `mapstructure:"excludeNamespaces"`
	DryRun            bool          `mapstructure:"dryRun"`
}

// NotificationsConfig contains notification settings
type NotificationsConfig struct {
	Teams TeamsConfig `mapstructure:"teams"`
	Slack SlackConfig `mapstructure:"slack"`
	Email EmailConfig `mapstructure:"email"`
}

// TeamsConfig contains Microsoft Teams settings
type TeamsConfig struct {
	Enabled         bool          `mapstructure:"enabled"`
	WebhookURL      string        `mapstructure:"webhookURL"`
	ApprovalTimeout time.Duration `mapstructure:"approvalTimeout"`
}

// SlackConfig contains Slack settings
type SlackConfig struct {
	Enabled         bool          `mapstructure:"enabled"`
	WebhookURL      string        `mapstructure:"webhookURL"`
	Token           string        `mapstructure:"token"`
	Channel         string        `mapstructure:"channel"`
	ApprovalTimeout time.Duration `mapstructure:"approvalTimeout"`
}

// EmailConfig contains email notification settings
type EmailConfig struct {
	Enabled    bool     `mapstructure:"enabled"`
	SMTPServer string   `mapstructure:"smtpServer"`
	SMTPPort   int      `mapstructure:"smtpPort"`
	From       string   `mapstructure:"from"`
	To         []string `mapstructure:"to"`
	Username   string   `mapstructure:"username"`
	Password   string   `mapstructure:"password"`
}

// KubernetesConfig contains Kubernetes client settings
type KubernetesConfig struct {
	InCluster  bool   `mapstructure:"inCluster"`
	Kubeconfig string `mapstructure:"kubeconfig"`
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level  string `mapstructure:"level"`  // debug, info, warn, error
	Format string `mapstructure:"format"` // json, console
}

// Rule represents a remediation rule
type Rule struct {
	Name         string             `mapstructure:"name"`
	Enabled      bool               `mapstructure:"enabled"`
	Detector     DetectorConfig     `mapstructure:"detector"`
	Action       ActionConfig       `mapstructure:"action"`
	Notification NotificationConfig `mapstructure:"notification"`
}

// DetectorConfig contains detector settings
type DetectorConfig struct {
	ErrorType   string        `mapstructure:"errorType"`
	MinAge      time.Duration `mapstructure:"minAge"`
	MinRestarts int32         `mapstructure:"minRestarts"`
}

// ActionConfig contains action settings
type ActionConfig struct {
	Type            string `mapstructure:"type"` // delete, restart, scale, alert
	RequireApproval bool   `mapstructure:"requireApproval"`
	ScaleReplicas   int32  `mapstructure:"scaleReplicas,omitempty"`
}

// NotificationConfig contains notification settings for a rule
type NotificationConfig struct {
	Severity string `mapstructure:"severity"` // low, medium, high, critical
}

// Load loads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// Set defaults
	v.SetDefault("agent.mode", "manual")
	v.SetDefault("agent.checkInterval", "30s")
	v.SetDefault("agent.namespaces", []string{"default"})
	v.SetDefault("agent.excludeNamespaces", []string{"kube-system"})
	v.SetDefault("agent.dryRun", false)
	v.SetDefault("notifications.teams.approvalTimeout", "15m")
	v.SetDefault("notifications.slack.approvalTimeout", "15m")
	v.SetDefault("kubernetes.inCluster", true)
	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.format", "json")

	// Read config file
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath("/etc/k8s-healing-agent/")
		v.AddConfigPath("$HOME/.k8s-healing-agent")
		v.AddConfigPath("./config")
		v.AddConfigPath(".")
	}

	// Read environment variables
	v.SetEnvPrefix("K8S_HEAL")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Allow environment variable overrides
	_ = v.BindEnv("notifications.teams.webhookURL", "TEAMS_WEBHOOK_URL")
	_ = v.BindEnv("notifications.slack.webhookURL", "SLACK_WEBHOOK_URL")
	_ = v.BindEnv("notifications.slack.token", "SLACK_TOKEN")
	_ = v.BindEnv("notifications.email.password", "EMAIL_PASSWORD")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Config file not found, use defaults
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Load rules from separate file if exists
	rulesPath := os.Getenv("K8S_HEAL_RULES_PATH")
	if rulesPath == "" {
		rulesPath = "./config/rules.yaml"
	}

	if _, err := os.Stat(rulesPath); err == nil {
		rulesViper := viper.New()
		rulesViper.SetConfigFile(rulesPath)
		if err := rulesViper.ReadInConfig(); err == nil {
			var rulesConfig struct {
				Rules []Rule `mapstructure:"rules"`
			}
			if err := rulesViper.Unmarshal(&rulesConfig); err == nil {
				config.Rules = rulesConfig.Rules
			}
		}
	}

	return &config, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Agent.Mode != "autonomous" && c.Agent.Mode != "manual" {
		return fmt.Errorf("invalid agent mode: %s (must be 'autonomous' or 'manual')", c.Agent.Mode)
	}

	if c.Agent.CheckInterval < time.Second {
		return fmt.Errorf("checkInterval must be at least 1 second")
	}

	// Validate notification configuration
	if c.Notifications.Teams.Enabled && c.Notifications.Teams.WebhookURL == "" {
		return fmt.Errorf("Teams webhook URL is required when Teams notifications are enabled")
	}

	if c.Notifications.Slack.Enabled && c.Notifications.Slack.WebhookURL == "" {
		return fmt.Errorf("Slack webhook URL is required when Slack notifications are enabled")
	}

	// Validate rules
	for i, rule := range c.Rules {
		if rule.Name == "" {
			return fmt.Errorf("rule at index %d has no name", i)
		}
		if rule.Action.Type != "delete" && rule.Action.Type != "restart" &&
			rule.Action.Type != "scale" && rule.Action.Type != "alert" {
			return fmt.Errorf("invalid action type for rule %s: %s", rule.Name, rule.Action.Type)
		}
	}

	return nil
}

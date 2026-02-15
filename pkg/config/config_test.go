package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	// Create a temporary config file
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	configContent := `
agent:
  mode: manual
  checkInterval: 1m
  namespaces:
    - default
  excludeNamespaces:
    - kube-system
  dryRun: false

notifications:
  teams:
    enabled: true
    webhookURL: https://example.com/webhook
    approvalTimeout: 15m

kubernetes:
  inCluster: true

logging:
  level: info
  format: json
`

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}
	tmpFile.Close()

	cfg, err := Load(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Verify agent config
	if cfg.Agent.Mode != "manual" {
		t.Errorf("Expected mode 'manual', got '%s'", cfg.Agent.Mode)
	}

	if cfg.Agent.CheckInterval != time.Minute {
		t.Errorf("Expected check interval 1m, got %v", cfg.Agent.CheckInterval)
	}

	if len(cfg.Agent.Namespaces) != 1 || cfg.Agent.Namespaces[0] != "default" {
		t.Errorf("Expected namespaces [default], got %v", cfg.Agent.Namespaces)
	}

	if len(cfg.Agent.ExcludeNamespaces) != 1 || cfg.Agent.ExcludeNamespaces[0] != "kube-system" {
		t.Errorf("Expected excludeNamespaces [kube-system], got %v", cfg.Agent.ExcludeNamespaces)
	}

	// Verify notifications config
	if !cfg.Notifications.Teams.Enabled {
		t.Error("Expected Teams notifications to be enabled")
	}

	if cfg.Notifications.Teams.WebhookURL != "https://example.com/webhook" {
		t.Errorf("Expected webhook URL 'https://example.com/webhook', got '%s'", cfg.Notifications.Teams.WebhookURL)
	}

	// Verify kubernetes config
	if !cfg.Kubernetes.InCluster {
		t.Error("Expected inCluster to be true")
	}

	// Verify logging config
	if cfg.Logging.Level != "info" {
		t.Errorf("Expected log level 'info', got '%s'", cfg.Logging.Level)
	}

	if cfg.Logging.Format != "json" {
		t.Errorf("Expected log format 'json', got '%s'", cfg.Logging.Format)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: Config{
				Agent: AgentConfig{
					Mode:          "manual",
					CheckInterval: 30 * time.Second,
				},
			},
			wantErr: false,
		},
		{
			name: "invalid mode",
			config: Config{
				Agent: AgentConfig{
					Mode:          "invalid",
					CheckInterval: 30 * time.Second,
				},
			},
			wantErr: true,
			errMsg:  "invalid agent mode",
		},
		{
			name: "invalid check interval",
			config: Config{
				Agent: AgentConfig{
					Mode:          "manual",
					CheckInterval: 500 * time.Millisecond,
				},
			},
			wantErr: true,
			errMsg:  "checkInterval must be at least 1 second",
		},
		{
			name: "teams enabled without webhook",
			config: Config{
				Agent: AgentConfig{
					Mode:          "manual",
					CheckInterval: 30 * time.Second,
				},
				Notifications: NotificationsConfig{
					Teams: TeamsConfig{
						Enabled:    true,
						WebhookURL: "",
					},
				},
			},
			wantErr: true,
			errMsg:  "Teams webhook URL is required",
		},
		{
			name: "invalid action type",
			config: Config{
				Agent: AgentConfig{
					Mode:          "manual",
					CheckInterval: 30 * time.Second,
				},
				Rules: []Rule{
					{
						Name: "test-rule",
						Action: ActionConfig{
							Type: "invalid",
						},
					},
				},
			},
			wantErr: true,
			errMsg:  "invalid action type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errMsg != "" {
				if !contains(err.Error(), tt.errMsg) {
					t.Errorf("Error message '%s' does not contain '%s'", err.Error(), tt.errMsg)
				}
			}
		})
	}
}

func TestEnvironmentVariableOverride(t *testing.T) {
	// Set environment variable
	os.Setenv("TEAMS_WEBHOOK_URL", "https://env-webhook.example.com")
	defer os.Unsetenv("TEAMS_WEBHOOK_URL")

	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	configContent := `
agent:
  mode: manual
  checkInterval: 1m

notifications:
  teams:
    enabled: true
    webhookURL: ${TEAMS_WEBHOOK_URL}
`

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}
	tmpFile.Close()

	cfg, err := Load(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.Notifications.Teams.WebhookURL != "https://env-webhook.example.com" {
		t.Errorf("Expected webhook URL from environment variable, got '%s'", cfg.Notifications.Teams.WebhookURL)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || 
		(len(s) > 0 && len(substr) > 0 && stringContains(s, substr)))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

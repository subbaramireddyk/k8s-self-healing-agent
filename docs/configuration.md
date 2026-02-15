# Configuration Guide

## Overview

The K8s Self-Healing Agent uses YAML-based configuration with environment variable support for sensitive data.

## Configuration Files

### Main Configuration: `config.yaml`

Location options (in order of precedence):
1. Path specified via `--config` flag
2. `/etc/k8s-healing-agent/config.yaml`
3. `$HOME/.k8s-healing-agent/config.yaml`
4. `./config/config.yaml`
5. `./config.yaml`

### Rules Configuration: `rules.yaml`

Location: Specified via `K8S_HEAL_RULES_PATH` environment variable or `./config/rules.yaml`

## Agent Configuration

### Basic Settings

```yaml
agent:
  mode: manual              # Options: manual, autonomous
  checkInterval: 30s        # How often to check pods
  namespaces:               # Namespaces to monitor (empty = all)
    - default
    - production
  excludeNamespaces:        # Namespaces to exclude
    - kube-system
    - kube-public
    - kube-node-lease
  dryRun: false            # If true, log actions but don't execute
```

#### Mode Options

- **`manual`**: Requires approval before executing actions (except alert-only)
- **`autonomous`**: Automatically executes actions based on rules

#### Check Interval

- Format: Go duration string (e.g., `30s`, `1m`, `5m30s`)
- Minimum: `1s`
- Recommended: `30s` to `2m` depending on cluster size
- Lower values = more API calls, higher CPU usage

#### Namespace Filtering

- **Empty `namespaces`**: Monitor all namespaces
- **Specified `namespaces`**: Only monitor listed namespaces
- **`excludeNamespaces`**: Explicitly exclude namespaces (takes precedence)

## Notification Configuration

### Microsoft Teams

```yaml
notifications:
  teams:
    enabled: true
    webhookURL: ${TEAMS_WEBHOOK_URL}  # Environment variable
    approvalTimeout: 15m
```

**Setup**:
1. Go to Teams channel → Connectors → Incoming Webhook
2. Create new webhook, copy URL
3. Set `TEAMS_WEBHOOK_URL` environment variable or update config

**Features**:
- Adaptive cards with rich formatting
- Color-coded severity
- Interactive approval buttons (future)
- Detailed issue information

### Slack

```yaml
notifications:
  slack:
    enabled: true
    webhookURL: ${SLACK_WEBHOOK_URL}
    token: ${SLACK_TOKEN}
    channel: "#k8s-alerts"
    approvalTimeout: 15m
```

**Setup**:
1. Create Slack App at api.slack.com/apps
2. Enable Incoming Webhooks
3. Add webhook to workspace
4. Copy webhook URL
5. Set `SLACK_WEBHOOK_URL` environment variable

**Features**:
- Block kit formatting
- Interactive buttons (future)
- Channel-specific routing
- Thread replies

### Email (Future)

```yaml
notifications:
  email:
    enabled: true
    smtpServer: smtp.gmail.com
    smtpPort: 587
    from: k8s-healing@example.com
    to:
      - ops-team@example.com
      - oncall@example.com
    username: ${EMAIL_USERNAME}
    password: ${EMAIL_PASSWORD}
```

## Kubernetes Configuration

```yaml
kubernetes:
  inCluster: true           # Use in-cluster config
  kubeconfig: ""           # Path to kubeconfig (if inCluster=false)
```

### In-Cluster Mode

- Use when running inside Kubernetes
- Automatically uses service account credentials
- No kubeconfig needed

### Out-of-Cluster Mode

- Use for local development
- Requires kubeconfig file
- Specify path or use default (`~/.kube/config`)

## Logging Configuration

```yaml
logging:
  level: info              # Options: debug, info, warn, error
  format: json            # Options: json, console
```

### Log Levels

- **`debug`**: Verbose logging, all operations
- **`info`**: Normal operations, actions taken
- **`warn`**: Warning conditions, degraded state
- **`error`**: Error conditions only

### Log Formats

- **`json`**: Structured JSON (production)
- **`console`**: Human-readable (development)

## Rules Configuration

### Rule Structure

```yaml
rules:
  - name: unique-rule-name
    enabled: true
    detector:
      errorType: CrashLoopBackOff
      minAge: 5m
      minRestarts: 3
    action:
      type: delete
      requireApproval: true
      scaleReplicas: 0        # Only for type: scale
    notification:
      severity: high
```

### Detector Configuration

#### Error Types

- `CreateContainerError`: Container creation failures
- `ImagePullBackOff`: Image pull failures
- `CrashLoopBackOff`: Repeated crashes
- `OOMKilled`: Out of memory
- `ErrImagePull`: Initial image pull error

#### Filters

- **`minAge`**: Minimum pod age before action
  - Format: Go duration (`5m`, `1h`, etc.)
  - Use case: Avoid acting on newly created pods
  
- **`minRestarts`**: Minimum restart count
  - Type: Integer
  - Use case: Only act on repeatedly failing pods

### Action Configuration

#### Action Types

| Type | Description | Use Case |
|------|-------------|----------|
| `delete` | Delete the pod | Config errors, stuck pods |
| `restart` | Delete pod (recreated by controller) | CrashLoopBackOff |
| `scale` | Scale deployment | Emergency mitigation |
| `alert` | Notification only | Information gathering |

#### Approval Requirements

- **`requireApproval: true`**: Always request approval (manual mode only)
- **`requireApproval: false`**: Execute immediately

#### Scale Action

```yaml
action:
  type: scale
  scaleReplicas: 0        # Target replica count
  requireApproval: true
```

### Notification Configuration

#### Severity Levels

- `critical`: Red/urgent
- `high`: Orange/important
- `medium`: Yellow/normal
- `low`: Green/informational

## Example Configurations

### Production Configuration

```yaml
agent:
  mode: manual
  checkInterval: 1m
  namespaces:
    - production
    - staging
  excludeNamespaces:
    - kube-system
    - kube-public
  dryRun: false

notifications:
  teams:
    enabled: true
    webhookURL: ${TEAMS_WEBHOOK_URL}
    approvalTimeout: 30m
  slack:
    enabled: true
    webhookURL: ${SLACK_WEBHOOK_URL}
    channel: "#prod-alerts"
    approvalTimeout: 30m

kubernetes:
  inCluster: true

logging:
  level: info
  format: json
```

### Development Configuration

```yaml
agent:
  mode: manual
  checkInterval: 30s
  namespaces:
    - default
  excludeNamespaces:
    - kube-system
  dryRun: true              # Safe for testing

notifications:
  teams:
    enabled: false
  slack:
    enabled: false

kubernetes:
  inCluster: false
  kubeconfig: ~/.kube/config

logging:
  level: debug
  format: console
```

### Autonomous Configuration

```yaml
agent:
  mode: autonomous          # Auto-remediate
  checkInterval: 30s
  namespaces: []            # Monitor all
  excludeNamespaces:
    - kube-system
  dryRun: false

notifications:
  teams:
    enabled: true
    webhookURL: ${TEAMS_WEBHOOK_URL}
    approvalTimeout: 0      # No approval needed

logging:
  level: info
  format: json
```

## Environment Variables

### Priority Order

1. Command-line flags
2. Environment variables
3. Configuration file
4. Default values

### Common Variables

```bash
# Configuration
export K8S_HEAL_RULES_PATH=/path/to/rules.yaml
export K8S_HEAL_AGENT_MODE=manual
export K8S_HEAL_AGENT_DRYRUN=true

# Notifications
export TEAMS_WEBHOOK_URL=https://outlook.office.com/webhook/...
export SLACK_WEBHOOK_URL=https://hooks.slack.com/services/...
export SLACK_TOKEN=xoxb-...

# Logging
export K8S_HEAL_LOGGING_LEVEL=debug
export K8S_HEAL_LOGGING_FORMAT=console
```

### Naming Convention

- Prefix: `K8S_HEAL_`
- Format: `K8S_HEAL_SECTION_KEY`
- Example: `agent.mode` → `K8S_HEAL_AGENT_MODE`

## Validation

Configuration is validated on startup. Common errors:

### Invalid Mode
```
Error: invalid agent mode: "auto" (must be 'autonomous' or 'manual')
```

### Missing Webhook
```
Error: Teams webhook URL is required when Teams notifications are enabled
```

### Invalid Interval
```
Error: checkInterval must be at least 1 second
```

### Invalid Action Type
```
Error: invalid action type for rule cleanup-pods: "remove"
```

## Best Practices

1. **Start with Dry-Run**: Test configuration without affecting cluster
2. **Use Manual Mode**: Verify behavior before enabling autonomous mode
3. **Specific Namespaces**: Limit scope to reduce API calls
4. **Appropriate Intervals**: Balance responsiveness vs. resource usage
5. **Conservative Filters**: Use `minAge` and `minRestarts` to avoid false positives
6. **Multiple Notifiers**: Configure backup notification channels
7. **Environment Variables**: Store secrets in environment, not config files
8. **Rule Naming**: Use descriptive, unique names for rules
9. **Gradual Rollout**: Enable rules one at a time
10. **Monitor Logs**: Check logs regularly for issues

## Troubleshooting

### Configuration Not Loading

Check file paths:
```bash
# Verify config file exists
ls -la /etc/k8s-healing-agent/config.yaml

# Check file permissions
ls -la /etc/k8s-healing-agent/

# View effective configuration
kubectl logs -n k8s-healing-agent <pod-name> | grep "configuration"
```

### Environment Variables Not Working

```bash
# Check pod environment
kubectl exec -n k8s-healing-agent <pod-name> -- env | grep K8S_HEAL

# Verify secret mounting
kubectl describe pod -n k8s-healing-agent <pod-name>
```

### Rules Not Matching

Enable debug logging:
```yaml
logging:
  level: debug
```

Check logs:
```bash
kubectl logs -n k8s-healing-agent <pod-name> | grep "No matching rule"
```

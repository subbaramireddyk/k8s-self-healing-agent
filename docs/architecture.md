# Architecture

## Overview

The K8s Self-Healing Agent is designed as a modular, extensible platform for automating Kubernetes operations. It follows a detect-analyze-act pattern with configurable autonomy levels.

## Core Components

### 1. Pod Monitor

**Purpose**: Continuously monitors pod health across configured namespaces.

**Responsibilities**:
- List pods in configured namespaces
- Filter out excluded namespaces
- Pass pod information to the detector
- Support both polling and watch-based monitoring

**Key Features**:
- Configurable check intervals
- Namespace filtering
- Efficient polling mechanism

### 2. Detector

**Purpose**: Analyzes pod status and identifies issues.

**Supported Error Types**:
- `CreateContainerError`: Container creation failures
- `ImagePullBackOff`: Image pull failures
- `CrashLoopBackOff`: Repeated container crashes
- `OOMKilled`: Out of memory terminations
- `ErrImagePull`: Initial image pull errors

**Detection Logic**:
```go
// Check container status
if container.State.Waiting != nil {
    // Classify waiting reason
    errorType := classifyWaitingReason(reason)
    
    // Create issue with context
    issue := PodIssue{
        ErrorType: errorType,
        RestartCount: container.RestartCount,
        Age: time.Since(pod.CreationTimestamp),
        ...
    }
}
```

### 3. Rules Engine

**Purpose**: Match detected issues against configured remediation rules.

**Rule Structure**:
```yaml
- name: rule-name
  enabled: true
  detector:
    errorType: CrashLoopBackOff
    minAge: 5m
    minRestarts: 3
  action:
    type: delete
    requireApproval: true
  notification:
    severity: high
```

**Matching Logic**:
1. Check if error type matches
2. Verify pod age meets minimum threshold
3. Verify restart count meets minimum threshold
4. Execute action if all conditions match

### 4. Action Executor

**Purpose**: Execute remediation actions on affected pods.

**Supported Actions**:

| Action | Description | Use Case |
|--------|-------------|----------|
| `delete` | Delete the pod | Stuck pods, config errors |
| `restart` | Delete pod (controller recreates) | CrashLoopBackOff |
| `scale` | Scale deployment up/down | Emergency mitigation |
| `alert` | Notification only | Information-only |

**Execution Flow**:
```
Action Request
    │
    ├─ Check dry-run mode
    │     └─ Log action, skip execution
    │
    ├─ Execute action on cluster
    │     ├─ Delete pod
    │     ├─ Scale deployment
    │     └─ Handle errors
    │
    └─ Return ActionResult
```

### 5. Notification System

**Purpose**: Send alerts and approval requests to configured channels.

**Supported Channels**:

#### Microsoft Teams
- Adaptive cards with rich formatting
- Interactive approval buttons
- Color-coded severity
- Detailed issue information

#### Slack
- Block kit messages
- Interactive buttons
- Channel-based routing
- Thread replies

#### Email (Future)
- HTML formatted emails
- Attachment support
- SMTP configuration

**Notification Types**:
1. **Alerts**: Issue detected
2. **Approval Requests**: Action requires approval
3. **Action Results**: Action execution outcome

### 6. Approval Workflow

**Manual Mode Flow**:
```
Issue Detected
    │
    ▼
Send Approval Request
    │
    ├─ Teams/Slack notification
    │
    ▼
Wait for Response
    │
    ├─ Approved ──▶ Execute Action
    │
    └─ Denied ──▶ Skip Action
```

**Autonomous Mode Flow**:
```
Issue Detected
    │
    ▼
Check Rule Conditions
    │
    ├─ Conditions Met ──▶ Execute Action
    │
    └─ Conditions Not Met ──▶ Skip
```

## Data Flow

```
┌─────────────────────────────────────────────────────────┐
│ Kubernetes API Server                                   │
└───────────────┬─────────────────────────────────────────┘
                │
                │ List/Watch Pods
                ▼
┌─────────────────────────────────────────────────────────┐
│ Pod Monitor                                             │
│  - Filter namespaces                                    │
│  - Fetch pod details                                    │
└───────────────┬─────────────────────────────────────────┘
                │
                │ Pod List
                ▼
┌─────────────────────────────────────────────────────────┐
│ Detector                                                │
│  - Analyze container status                             │
│  - Classify errors                                      │
│  - Create PodIssue objects                              │
└───────────────┬─────────────────────────────────────────┘
                │
                │ PodIssue List
                ▼
┌─────────────────────────────────────────────────────────┐
│ Rules Matcher                                           │
│  - Match issues to rules                                │
│  - Apply filters (age, restarts)                        │
└───────────────┬─────────────────────────────────────────┘
                │
                │ Matched Rules
                ▼
┌─────────────────────────────────────────────────────────┐
│ Notification System                                     │
│  - Send alerts                                          │
│  - Request approvals (if manual mode)                   │
└───────────────┬─────────────────────────────────────────┘
                │
                │ Approval Response / Auto-approve
                ▼
┌─────────────────────────────────────────────────────────┐
│ Action Executor                                         │
│  - Execute remediation                                  │
│  - Log actions                                          │
└───────────────┬─────────────────────────────────────────┘
                │
                │ Action Results
                ▼
┌─────────────────────────────────────────────────────────┐
│ Notification System                                     │
│  - Send result notifications                            │
└─────────────────────────────────────────────────────────┘
```

## Configuration Management

**Viper-based Configuration**:
- YAML file support
- Environment variable overrides
- Validation on startup
- Hot-reload capability (future)

**Configuration Hierarchy**:
1. Default values (embedded in code)
2. Configuration file
3. Environment variables
4. Command-line flags

## Security Model

### RBAC Permissions

```yaml
ClusterRole:
  - pods: [get, list, watch, delete]
  - pods/status: [get]
  - events: [get, list, watch]
  - namespaces: [get, list]
  - deployments: [get, list, update, patch]
  - replicasets: [get, list]
```

### Secret Management

- Webhook URLs stored in Kubernetes Secrets
- Environment variable injection
- No secrets in logs or metrics

### Audit Trail

- All actions logged with structured logging
- Timestamp, pod details, action type
- Success/failure status
- Dry-run mode for testing

## Scalability

### Performance Considerations

- **Polling Interval**: Configurable (default: 30s)
- **Namespace Filtering**: Reduce API calls
- **Batch Processing**: Process multiple issues per cycle
- **Resource Limits**: Configured in deployment

### Resource Usage

- **CPU**: 100-200m (typical)
- **Memory**: 128-256Mi (typical)
- **Storage**: Minimal (logs only)

## Extensibility

### Plugin System (Future)

```go
type Detector interface {
    DetectIssues(pod *corev1.Pod) []PodIssue
}

type ActionExecutor interface {
    Execute(ctx context.Context, issue PodIssue, config ActionConfig) (*ActionResult, error)
}

type Notifier interface {
    SendAlert(ctx context.Context, issue PodIssue, severity string) error
    SendApprovalRequest(ctx context.Context, issue PodIssue, actionType string) (bool, error)
}
```

### Extension Points

1. **Custom Detectors**: Add new error types
2. **Custom Actions**: Implement new remediation strategies
3. **Custom Notifiers**: Add new notification channels
4. **Custom Rules**: Define complex matching logic

## Deployment Patterns

### Single-Cluster Deployment

```
┌─────────────────────────┐
│  Kubernetes Cluster     │
│                         │
│  ┌──────────────────┐  │
│  │  Healing Agent   │  │
│  │  (Deployment)    │  │
│  └──────────────────┘  │
│           │             │
│           ▼             │
│  ┌──────────────────┐  │
│  │  Managed Pods    │  │
│  └──────────────────┘  │
└─────────────────────────┘
```

### Multi-Cluster Deployment (Future)

```
┌─────────────────┐    ┌─────────────────┐
│   Cluster 1     │    │   Cluster 2     │
│  ┌───────────┐  │    │  ┌───────────┐  │
│  │  Agent    │  │    │  │  Agent    │  │
│  └───────────┘  │    │  └───────────┘  │
└────────┬────────┘    └────────┬────────┘
         │                      │
         └──────────┬───────────┘
                    ▼
         ┌──────────────────────┐
         │  Central Dashboard   │
         └──────────────────────┘
```

## Error Handling

### Graceful Degradation

1. **API Errors**: Retry with exponential backoff
2. **Notification Failures**: Log and continue
3. **Action Failures**: Log and notify
4. **Configuration Errors**: Fail fast on startup

### Recovery Strategies

- **Transient Errors**: Automatic retry
- **Permanent Errors**: Skip and log
- **Partial Failures**: Continue with remaining items

## Monitoring

### Logging

- Structured JSON logging (production)
- Console logging (development)
- Configurable log levels
- No sensitive data in logs

### Metrics (Future)

- Issues detected (by type)
- Actions executed (by type)
- Action success/failure rate
- Notification delivery rate
- API call latency

### Health Checks (Future)

- Kubernetes liveness probe
- Kubernetes readiness probe
- API connectivity check
- Notification channel health

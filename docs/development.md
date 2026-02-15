# Development Guide

## Getting Started

### Prerequisites

- Go 1.21 or later
- Docker (for container builds)
- Kubernetes cluster (for testing)
- kubectl configured
- Helm 3.x (for chart development)
- git

### Clone Repository

```bash
git clone https://github.com/subbaramireddyk/k8s-self-healing-agent.git
cd k8s-self-healing-agent
```

### Install Dependencies

```bash
go mod download
```

## Project Structure

```
k8s-self-healing-agent/
├── .github/workflows/    # CI/CD pipelines
├── cmd/agent/           # Application entry point
├── pkg/                 # Core packages
│   ├── actions/        # Action executor
│   ├── config/         # Configuration management
│   ├── detector/       # Error detection
│   ├── k8s/           # Kubernetes client
│   ├── monitor/        # Pod monitoring
│   └── notifications/  # Notification system
├── deploy/helm/        # Helm charts
├── config/             # Config examples
├── docs/              # Documentation
├── tests/unit/        # Unit tests
├── scripts/           # Utility scripts
├── Dockerfile         # Container image
├── Makefile          # Build automation
├── go.mod            # Go dependencies
└── README.md         # Main readme
```

## Development Workflow

### 1. Make Changes

Edit code in your preferred editor:
```bash
# VS Code
code .

# Vim
vim pkg/monitor/pod_monitor.go
```

### 2. Format Code

```bash
make fmt
```

### 3. Run Linters

```bash
make lint
```

### 4. Run Tests

```bash
# All tests
make test

# Specific package
go test ./pkg/detector/

# With verbose output
go test -v ./pkg/monitor/

# With coverage
go test -cover ./...
```

### 5. Build Binary

```bash
make build
```

Binary location: `bin/k8s-healing-agent`

### 6. Run Locally

```bash
# Copy and edit configuration
cp config/config.example.yaml config/config.yaml
cp config/rules.example.yaml config/rules.yaml

# Edit with your kubeconfig
vim config/config.yaml

# Run
make run

# Or run binary directly
./bin/k8s-healing-agent --config config/config.yaml
```

## Testing

### Unit Tests

Create test files alongside source files:

```go
// pkg/detector/errors_test.go
package detector

import (
	"testing"
	"time"
	
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestDetectIssues(t *testing.T) {
	detector := NewDetector()
	
	// Create test pod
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
	
	// Test detection
	issues := detector.DetectIssues(pod)
	
	if len(issues) != 1 {
		t.Errorf("Expected 1 issue, got %d", len(issues))
	}
	
	if issues[0].ErrorType != CrashLoopBackOff {
		t.Errorf("Expected CrashLoopBackOff, got %v", issues[0].ErrorType)
	}
}
```

Run tests:
```bash
go test ./pkg/detector/ -v
```

### Integration Tests

Integration tests require a Kubernetes cluster:

```bash
# Set up test cluster (e.g., kind)
kind create cluster --name healing-test

# Run integration tests
go test ./tests/integration/ -v

# Clean up
kind delete cluster --name healing-test
```

## Building

### Local Build

```bash
# Build binary
make build

# Build Docker image
make docker-build

# Build everything
make ci
```

### Cross-Platform Build

```bash
# Linux AMD64
GOOS=linux GOARCH=amd64 go build -o bin/k8s-healing-agent-linux-amd64 ./cmd/agent

# Linux ARM64
GOOS=linux GOARCH=arm64 go build -o bin/k8s-healing-agent-linux-arm64 ./cmd/agent

# macOS
GOOS=darwin GOARCH=amd64 go build -o bin/k8s-healing-agent-darwin-amd64 ./cmd/agent
```

## Helm Development

### Lint Chart

```bash
make helm-lint
```

### Template Chart

```bash
# Render templates
helm template k8s-healing-agent deploy/helm/k8s-healing-agent

# With custom values
helm template k8s-healing-agent deploy/helm/k8s-healing-agent \
  --set config.agent.mode=autonomous
```

### Test Locally

```bash
# Install chart
make helm-install

# Check status
kubectl get pods -n k8s-healing-agent

# View logs
kubectl logs -n k8s-healing-agent -l app.kubernetes.io/name=k8s-healing-agent -f

# Uninstall
make helm-uninstall
```

## Adding New Features

### Add New Error Detector

1. **Update error types** (`pkg/detector/errors.go`):
```go
const (
	// ... existing types
	NewErrorType ErrorType = "NewErrorType"
)
```

2. **Add detection logic**:
```go
func (d *Detector) checkNewError(pod *corev1.Pod) *PodIssue {
	// Detection logic
	return &PodIssue{
		ErrorType: NewErrorType,
		// ...
	}
}
```

3. **Update classification**:
```go
func classifyWaitingReason(reason string) ErrorType {
	switch reason {
	// ... existing cases
	case "NewReason":
		return NewErrorType
	}
}
```

4. **Add tests**:
```go
func TestDetectNewError(t *testing.T) {
	// Test implementation
}
```

### Add New Action Type

1. **Update action types** (`pkg/actions/executor.go`):
```go
const (
	// ... existing types
	ActionNewAction ActionType = "newaction"
)
```

2. **Implement action**:
```go
func (e *Executor) executeNewAction(ctx context.Context, pod *corev1.Pod) error {
	// Action implementation
	return nil
}
```

3. **Add to Execute method**:
```go
case ActionNewAction:
	err := e.executeNewAction(ctx, issue.Pod)
	// Handle result
```

### Add New Notifier

1. **Create notifier** (`pkg/notifications/newnotifier.go`):
```go
package notifications

import (
	"context"
	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/actions"
	"github.com/subbaramireddyk/k8s-self-healing-agent/pkg/detector"
)

type NewNotifier struct {
	// Fields
}

func NewNewNotifier(config Config) *NewNotifier {
	return &NewNotifier{}
}

func (n *NewNotifier) SendAlert(ctx context.Context, issue detector.PodIssue, severity string) error {
	// Implementation
	return nil
}
```

2. **Update config** (`pkg/config/config.go`):
```go
type NotificationsConfig struct {
	// ... existing
	NewNotifier NewNotifierConfig `mapstructure:"newnotifier"`
}
```

3. **Integrate in main** (`cmd/agent/main.go`):
```go
if cfg.Notifications.NewNotifier.Enabled {
	newNotifier = notifications.NewNewNotifier(cfg.Notifications.NewNotifier)
}
```

## Code Style

### Formatting

- Use `gofmt` and `goimports`
- Follow standard Go conventions
- Max line length: 120 characters

### Naming

- Packages: lowercase, single word
- Interfaces: noun or adjective + "er"
- Functions: verb or verb phrase
- Variables: camelCase

### Comments

```go
// Package-level comment
package detector

// Exported type comment
type Detector struct {
	// Private field comment
	field string
}

// Exported function comment
// Returns error if validation fails
func (d *Detector) Validate() error {
	// Implementation
}
```

### Error Handling

```go
// Wrap errors with context
if err != nil {
	return fmt.Errorf("failed to list pods: %w", err)
}

// Check error types
if errors.Is(err, context.Canceled) {
	return nil
}

// Log errors
logger.Error("Operation failed",
	zap.Error(err),
	zap.String("pod", pod.Name))
```

## Debugging

### Enable Debug Logging

```yaml
# config.yaml
logging:
  level: debug
  format: console
```

### Use Delve Debugger

```bash
# Install delve
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug
dlv debug ./cmd/agent -- --config config/config.yaml

# Set breakpoint
(dlv) break main.main
(dlv) continue
```

### Remote Debugging

```yaml
# Add to deployment
containers:
- name: agent
  securityContext:
    capabilities:
      add: ["SYS_PTRACE"]
  command:
    - /dlv
    - exec
    - /app/k8s-healing-agent
    - --headless
    - --listen=:2345
    - --api-version=2
    - --
    - --config
    - /etc/k8s-healing-agent/config.yaml
```

Connect:
```bash
kubectl port-forward -n k8s-healing-agent pod/xxx 2345:2345
dlv connect localhost:2345
```

## Contributing

### Submit Changes

1. Fork repository
2. Create feature branch
3. Make changes
4. Add tests
5. Run linters and tests
6. Commit with descriptive message
7. Push to fork
8. Create Pull Request

### Commit Messages

Format:
```
<type>(<scope>): <subject>

<body>

<footer>
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Formatting
- `refactor`: Code restructuring
- `test`: Tests
- `chore`: Maintenance

Example:
```
feat(detector): add support for Pending pods

Add detection for pods stuck in Pending state due to
insufficient resources or node selector issues.

Closes #123
```

### Code Review

All PRs require:
- [ ] Tests passing
- [ ] Linters passing
- [ ] Documentation updated
- [ ] Code review approval

## Release Process

1. Update version in `Chart.yaml`
2. Update `CHANGELOG.md`
3. Create git tag: `git tag -a v0.1.0 -m "Release v0.1.0"`
4. Push tag: `git push origin v0.1.0`
5. GitHub Actions builds and publishes release

## Troubleshooting

### Build Failures

```bash
# Clear cache
go clean -cache

# Update dependencies
go mod tidy
go mod download

# Rebuild
make clean build
```

### Test Failures

```bash
# Run specific test
go test -v -run TestName ./pkg/detector/

# Run with race detector
go test -race ./...

# Get coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Resources

- [Go Documentation](https://golang.org/doc/)
- [Kubernetes Client-Go](https://github.com/kubernetes/client-go)
- [Helm Documentation](https://helm.sh/docs/)
- [Zap Logger](https://github.com/uber-go/zap)
- [Viper Configuration](https://github.com/spf13/viper)

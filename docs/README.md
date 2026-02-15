# Kubernetes Self-Healing Agent

[![CI](https://github.com/subbaramireddyk/k8s-self-healing-agent/actions/workflows/ci.yml/badge.svg)](https://github.com/subbaramireddyk/k8s-self-healing-agent/actions/workflows/ci.yml)
[![Release](https://github.com/subbaramireddyk/k8s-self-healing-agent/actions/workflows/release.yml/badge.svg)](https://github.com/subbaramireddyk/k8s-self-healing-agent/actions/workflows/release.yml)
[![License](https://img.shields.io/github/license/subbaramireddyk/k8s-self-healing-agent)](LICENSE)

A production-grade, extensible Kubernetes operations platform that detects, diagnoses, and resolves issues that K8s doesn't handle automatically - with configurable autonomy levels and human-in-the-loop approval workflows.

## Features

- **🔍 Smart Detection**: Automatically detects common pod issues:
  - CreateContainerError / CreateContainerConfigError
  - ImagePullBackOff / ErrImagePull
  - CrashLoopBackOff
  - OOMKilled
  - Resource starvation

- **⚡ Action Engine**: Flexible remediation actions:
  - Delete unhealthy pods
  - Restart pods
  - Scale deployments
  - Alert-only mode

- **🔔 Notification System**: Multiple notification channels:
  - Microsoft Teams (with adaptive cards)
  - Slack (with interactive messages)
  - Email notifications

- **🎛️ Configurable Autonomy**:
  - **Manual Mode**: Request approval before taking action
  - **Autonomous Mode**: Auto-remediate based on rules
  - **Dry-run Mode**: Test without making changes

- **🔒 Security & Safety**:
  - RBAC-based permissions
  - Namespace filtering
  - Rate limiting
  - Audit logging

## Quick Start

### Prerequisites

- Kubernetes cluster (1.20+)
- Helm 3.x
- kubectl configured

### Installation

1. **Add Helm repository** (once available):
```bash
helm repo add k8s-healing https://subbaramireddyk.github.io/k8s-self-healing-agent
helm repo update
```

2. **Install the chart**:
```bash
helm install k8s-healing-agent k8s-healing/k8s-healing-agent \
  --create-namespace \
  --namespace k8s-healing-agent \
  --set config.notifications.teams.enabled=true \
  --set config.notifications.teams.webhookURL="YOUR_TEAMS_WEBHOOK_URL"
```

3. **Verify installation**:
```bash
kubectl get pods -n k8s-healing-agent
kubectl logs -n k8s-healing-agent -l app.kubernetes.io/name=k8s-healing-agent
```

### Local Development

1. **Clone the repository**:
```bash
git clone https://github.com/subbaramireddyk/k8s-self-healing-agent.git
cd k8s-self-healing-agent
```

2. **Build the application**:
```bash
make build
```

3. **Run locally** (requires kubeconfig):
```bash
cp config/config.example.yaml config/config.yaml
cp config/rules.example.yaml config/rules.yaml
# Edit config files as needed
make run
```

## Configuration

The agent is configured using YAML files. See [Configuration Guide](docs/configuration.md) for details.

### Basic Configuration

```yaml
agent:
  mode: manual  # manual or autonomous
  checkInterval: 30s
  namespaces: [default, production]
  excludeNamespaces: [kube-system]
  dryRun: false

notifications:
  teams:
    enabled: true
    webhookURL: ${TEAMS_WEBHOOK_URL}
    approvalTimeout: 15m

kubernetes:
  inCluster: true

logging:
  level: info
  format: json
```

### Rules Configuration

```yaml
rules:
  - name: cleanup-createcontainer-errors
    enabled: true
    detector:
      errorType: CreateContainerError
      minAge: 5m
      minRestarts: 3
    action:
      type: delete
      requireApproval: true
    notification:
      severity: high
```

## Documentation

- [Architecture](docs/architecture.md) - System design and components
- [Configuration](docs/configuration.md) - Detailed configuration options
- [Deployment](docs/deployment.md) - Deployment guides and examples
- [Development](docs/development.md) - Contributing and development guide

## Use Cases

1. **Clean up stuck pods**: Automatically delete pods stuck in CreateContainerError
2. **Handle image pull failures**: Alert on ImagePullBackOff issues
3. **Restart crashlooping pods**: Restart pods after several crashes
4. **Manage OOM issues**: Delete OOMKilled pods to trigger recreation
5. **Emergency scale-down**: Scale down failing deployments

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   K8s Self-Healing Agent                │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────┐ │
│  │ Pod Monitor  │───▶│   Detector   │───▶│  Rules   │ │
│  └──────────────┘    └──────────────┘    └──────────┘ │
│         │                                      │        │
│         │                                      ▼        │
│         │            ┌──────────────────────────────┐  │
│         │            │  Approval Workflow (Manual)  │  │
│         │            └──────────────────────────────┘  │
│         │                        │                      │
│         ▼                        ▼                      │
│  ┌──────────────┐    ┌──────────────────┐             │
│  │ Notification │◀───│ Action Executor  │             │
│  │   System     │    └──────────────────┘             │
│  └──────────────┘                                      │
│         │                                               │
└─────────┼───────────────────────────────────────────────┘
          │
          ▼
   ┌──────────────┐
   │ Teams/Slack  │
   └──────────────┘
```

## Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](docs/development.md) for details.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

- **Issues**: [GitHub Issues](https://github.com/subbaramireddyk/k8s-self-healing-agent/issues)
- **Discussions**: [GitHub Discussions](https://github.com/subbaramireddyk/k8s-self-healing-agent/discussions)

## Roadmap

- [ ] Web UI dashboard
- [ ] Prometheus metrics
- [ ] Node health monitoring
- [ ] PVC issue detection
- [ ] Multi-cluster support
- [ ] Plugin system
- [ ] Advanced ML-based anomaly detection

# Kubernetes Self-Healing Agent

[![CI](https://github.com/subbaramireddyk/k8s-self-healing-agent/actions/workflows/ci.yml/badge.svg)](https://github.com/subbaramireddyk/k8s-self-healing-agent/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/subbaramireddyk/k8s-self-healing-agent)](LICENSE)

A production-grade, extensible Kubernetes operations platform that detects, diagnoses, and resolves issues that K8s doesn't handle automatically - with configurable autonomy levels and human-in-the-loop approval workflows.

## 🚀 Features

- **Smart Detection**: Automatically detects CreateContainerError, ImagePullBackOff, CrashLoopBackOff, OOMKilled
- **Flexible Actions**: Delete, Restart, Scale, or Alert-only modes
- **Multi-Channel Notifications**: Microsoft Teams, Slack integration with approval workflows
- **Configurable Autonomy**: Manual approval or autonomous operation
- **Production Ready**: RBAC, logging, dry-run mode, namespace filtering

## 📋 Quick Start

### Prerequisites

- Kubernetes cluster (1.20+)
- Helm 3.x
- kubectl configured

### Installation

```bash
# Install with Helm
helm install k8s-healing-agent ./deploy/helm/k8s-healing-agent \
  --create-namespace \
  --namespace k8s-healing-agent \
  --set config.notifications.teams.enabled=true \
  --set config.notifications.teams.webhookURL="YOUR_TEAMS_WEBHOOK_URL"
```

### Verify

```bash
kubectl get pods -n k8s-healing-agent
kubectl logs -n k8s-healing-agent -l app.kubernetes.io/name=k8s-healing-agent
```

## 📚 Documentation

- **[Complete README](docs/README.md)** - Detailed overview and features
- **[Architecture](docs/architecture.md)** - System design and components
- **[Configuration](docs/configuration.md)** - Configuration options and examples
- **[Deployment](docs/deployment.md)** - Deployment guides for different environments
- **[Development](docs/development.md)** - Contributing and development guide

## 🎯 Use Cases

1. **Clean up stuck pods**: Automatically delete pods stuck in CreateContainerError
2. **Handle image pull failures**: Alert on ImagePullBackOff issues
3. **Restart crashlooping pods**: Restart pods after several crashes
4. **Manage OOM issues**: Delete OOMKilled pods to trigger recreation
5. **Emergency scale-down**: Scale down failing deployments

## 🛠️ Development

```bash
# Clone repository
git clone https://github.com/subbaramireddyk/k8s-self-healing-agent.git
cd k8s-self-healing-agent

# Build
make build

# Run tests
make test

# Run locally
make run
```

## 📝 Example Configuration

```yaml
agent:
  mode: manual
  checkInterval: 30s
  namespaces: [default, production]
  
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

## 🤝 Contributing

Contributions are welcome! Please see [Development Guide](docs/development.md) for details.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🌟 Roadmap

- [ ] Web UI dashboard
- [ ] Prometheus metrics
- [ ] Node health monitoring
- [ ] Multi-cluster support
- [ ] Plugin system

## 🙋 Support

- **Issues**: [GitHub Issues](https://github.com/subbaramireddyk/k8s-self-healing-agent/issues)
- **Discussions**: [GitHub Discussions](https://github.com/subbaramireddyk/k8s-self-healing-agent/discussions)
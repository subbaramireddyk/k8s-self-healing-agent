# Deployment Guide

## Prerequisites

- Kubernetes cluster (1.20+)
- kubectl configured and authenticated
- Helm 3.x installed
- Cluster admin permissions (for RBAC setup)

## Deployment Methods

### 1. Helm Installation (Recommended)

#### Quick Install

```bash
# Install with default configuration
helm install k8s-healing-agent ./deploy/helm/k8s-healing-agent \
  --create-namespace \
  --namespace k8s-healing-agent
```

#### Install with Teams Notification

```bash
# Set Teams webhook URL
export TEAMS_WEBHOOK_URL="https://outlook.office.com/webhook/..."

# Install with Teams enabled
helm install k8s-healing-agent ./deploy/helm/k8s-healing-agent \
  --create-namespace \
  --namespace k8s-healing-agent \
  --set config.notifications.teams.enabled=true \
  --set config.notifications.teams.webhookURL="${TEAMS_WEBHOOK_URL}"
```

#### Install with Custom Values

```bash
# Create custom values file
cat > custom-values.yaml <<EOF
config:
  agent:
    mode: manual
    checkInterval: 1m
    namespaces:
      - production
      - staging
  
  notifications:
    teams:
      enabled: true
      webhookURL: "${TEAMS_WEBHOOK_URL}"
    
  logging:
    level: info
    format: json

rules:
  - name: cleanup-crashloop
    enabled: true
    detector:
      errorType: CrashLoopBackOff
      minAge: 5m
      minRestarts: 5
    action:
      type: restart
      requireApproval: true
    notification:
      severity: high
EOF

# Install with custom values
helm install k8s-healing-agent ./deploy/helm/k8s-healing-agent \
  --create-namespace \
  --namespace k8s-healing-agent \
  --values custom-values.yaml
```

#### Upgrade Existing Installation

```bash
helm upgrade k8s-healing-agent ./deploy/helm/k8s-healing-agent \
  --namespace k8s-healing-agent \
  --values custom-values.yaml
```

#### Uninstall

```bash
helm uninstall k8s-healing-agent --namespace k8s-healing-agent
```

### 2. Manual Deployment

#### Step 1: Create Namespace

```bash
kubectl create namespace k8s-healing-agent
```

#### Step 2: Create ConfigMap

```bash
kubectl create configmap k8s-healing-agent \
  --from-file=config.yaml=config/config.example.yaml \
  --from-file=rules.yaml=config/rules.example.yaml \
  --namespace k8s-healing-agent
```

#### Step 3: Create Secret

```bash
kubectl create secret generic k8s-healing-agent \
  --from-literal=teams-webhook-url="${TEAMS_WEBHOOK_URL}" \
  --namespace k8s-healing-agent
```

#### Step 4: Apply RBAC

```bash
kubectl apply -f - <<EOF
apiVersion: v1
kind: ServiceAccount
metadata:
  name: k8s-healing-agent
  namespace: k8s-healing-agent
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: k8s-healing-agent
rules:
  - apiGroups: [""]
    resources: ["pods"]
    verbs: ["get", "list", "watch", "delete"]
  - apiGroups: [""]
    resources: ["pods/status"]
    verbs: ["get"]
  - apiGroups: [""]
    resources: ["events", "namespaces"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["apps"]
    resources: ["deployments", "replicasets", "statefulsets"]
    verbs: ["get", "list", "update", "patch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: k8s-healing-agent
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: k8s-healing-agent
subjects:
  - kind: ServiceAccount
    name: k8s-healing-agent
    namespace: k8s-healing-agent
EOF
```

#### Step 5: Deploy Application

```bash
kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: k8s-healing-agent
  namespace: k8s-healing-agent
spec:
  replicas: 1
  selector:
    matchLabels:
      app: k8s-healing-agent
  template:
    metadata:
      labels:
        app: k8s-healing-agent
    spec:
      serviceAccountName: k8s-healing-agent
      containers:
      - name: agent
        image: ghcr.io/subbaramireddyk/k8s-healing-agent:latest
        args:
          - --config
          - /etc/k8s-healing-agent/config.yaml
        env:
          - name: K8S_HEAL_RULES_PATH
            value: /etc/k8s-healing-agent/rules.yaml
          - name: TEAMS_WEBHOOK_URL
            valueFrom:
              secretKeyRef:
                name: k8s-healing-agent
                key: teams-webhook-url
        volumeMounts:
          - name: config
            mountPath: /etc/k8s-healing-agent
            readOnly: true
        resources:
          limits:
            cpu: 200m
            memory: 256Mi
          requests:
            cpu: 100m
            memory: 128Mi
      volumes:
        - name: config
          configMap:
            name: k8s-healing-agent
EOF
```

## Verification

### Check Pod Status

```bash
kubectl get pods -n k8s-healing-agent
```

Expected output:
```
NAME                                  READY   STATUS    RESTARTS   AGE
k8s-healing-agent-xxxxxxxxxx-xxxxx   1/1     Running   0          30s
```

### View Logs

```bash
kubectl logs -n k8s-healing-agent -l app.kubernetes.io/name=k8s-healing-agent -f
```

Expected output:
```json
{"level":"info","ts":1234567890.123,"msg":"Starting K8s Self-Healing Agent","version":"0.1.0","mode":"manual","dryRun":false}
{"level":"info","msg":"Connected to Kubernetes cluster"}
{"level":"info","msg":"Teams notifications enabled"}
{"level":"info","msg":"Starting monitoring loop","interval":"30s"}
```

### Test Detection

Create a failing pod:
```bash
kubectl run test-fail --image=nonexistent:latest --restart=Never
```

Check agent logs:
```bash
kubectl logs -n k8s-healing-agent -l app.kubernetes.io/name=k8s-healing-agent | grep "Issues detected"
```

## Configuration Updates

### Update Configuration

```bash
# Edit ConfigMap
kubectl edit configmap k8s-healing-agent -n k8s-healing-agent

# Restart agent to pick up changes
kubectl rollout restart deployment k8s-healing-agent -n k8s-healing-agent
```

### Update Secrets

```bash
# Update Teams webhook
kubectl create secret generic k8s-healing-agent \
  --from-literal=teams-webhook-url="${NEW_TEAMS_WEBHOOK_URL}" \
  --namespace k8s-healing-agent \
  --dry-run=client -o yaml | kubectl apply -f -

# Restart agent
kubectl rollout restart deployment k8s-healing-agent -n k8s-healing-agent
```

## Environment-Specific Configurations

### Development Environment

```yaml
config:
  agent:
    mode: manual
    checkInterval: 30s
    namespaces: [default]
    dryRun: true  # Safe for testing
  
  logging:
    level: debug
    format: console
```

### Staging Environment

```yaml
config:
  agent:
    mode: manual
    checkInterval: 1m
    namespaces: [staging]
    dryRun: false
  
  notifications:
    teams:
      enabled: true
  
  logging:
    level: info
    format: json
```

### Production Environment

```yaml
config:
  agent:
    mode: manual  # Start with manual
    checkInterval: 1m
    namespaces: [production]
    excludeNamespaces: [kube-system, monitoring]
    dryRun: false
  
  notifications:
    teams:
      enabled: true
      approvalTimeout: 30m
    slack:
      enabled: true
  
  logging:
    level: info
    format: json

resources:
  limits:
    cpu: 500m
    memory: 512Mi
  requests:
    cpu: 200m
    memory: 256Mi
```

## Monitoring

### Check Agent Health

```bash
# Pod status
kubectl get pods -n k8s-healing-agent

# Recent logs
kubectl logs -n k8s-healing-agent -l app.kubernetes.io/name=k8s-healing-agent --tail=100

# Events
kubectl get events -n k8s-healing-agent --sort-by='.lastTimestamp'
```

### Common Issues

#### Pod Not Starting

```bash
# Check events
kubectl describe pod -n k8s-healing-agent <pod-name>

# Common causes:
# - Image pull errors: Check image name and registry access
# - Resource limits: Check node resources
# - Config errors: Check ConfigMap syntax
```

#### No Issues Detected

```bash
# Verify RBAC permissions
kubectl auth can-i list pods --as=system:serviceaccount:k8s-healing-agent:k8s-healing-agent

# Check namespace filtering
kubectl logs -n k8s-healing-agent <pod-name> | grep "namespace"

# Verify rules configuration
kubectl get configmap k8s-healing-agent -n k8s-healing-agent -o yaml
```

#### Notifications Not Sent

```bash
# Check webhook URL
kubectl get secret k8s-healing-agent -n k8s-healing-agent -o jsonpath='{.data.teams-webhook-url}' | base64 -d

# Test webhook manually
curl -X POST "${TEAMS_WEBHOOK_URL}" \
  -H "Content-Type: application/json" \
  -d '{"text": "Test message from K8s Healing Agent"}'
```

## Upgrades

### Helm Upgrade

```bash
# Pull latest chart
git pull origin main

# Upgrade with new version
helm upgrade k8s-healing-agent ./deploy/helm/k8s-healing-agent \
  --namespace k8s-healing-agent \
  --values custom-values.yaml

# Verify upgrade
kubectl rollout status deployment k8s-healing-agent -n k8s-healing-agent
```

### Rolling Back

```bash
# View history
helm history k8s-healing-agent -n k8s-healing-agent

# Rollback to previous version
helm rollback k8s-healing-agent -n k8s-healing-agent

# Rollback to specific version
helm rollback k8s-healing-agent 1 -n k8s-healing-agent
```

## Security Considerations

1. **RBAC**: Use least-privilege principle
2. **Secrets**: Store webhook URLs in Secrets, not ConfigMaps
3. **Network Policies**: Restrict egress to webhook endpoints
4. **Pod Security**: Run as non-root user (UID 1000)
5. **Image Scanning**: Scan container images for vulnerabilities

## Production Checklist

- [ ] Configure appropriate namespaces
- [ ] Set up notification channels
- [ ] Test with dry-run mode
- [ ] Configure RBAC correctly
- [ ] Set resource limits
- [ ] Enable structured logging
- [ ] Set up monitoring/alerting
- [ ] Document escalation procedures
- [ ] Test approval workflows
- [ ] Create runbook for common issues
- [ ] Schedule regular reviews of rules

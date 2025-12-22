# Cluster Deployment Guide

This guide explains how to deploy kube-mcp to a Kubernetes cluster for in-cluster usage.

## Prerequisites

- Kubernetes cluster (v1.24+)
- `kubectl` configured with cluster access
- Docker (for building container images)
- Container registry access (Docker Hub, GHCR, etc.)

## Quick Start

### 1. Build Docker Image

```bash
# Build the Docker image
docker build -t kube-mcp:latest -f deployments/docker/Dockerfile .

# Tag for your registry
docker tag kube-mcp:latest ghcr.io/YOUR_USERNAME/kube-mcp:latest

# Push to registry
docker push ghcr.io/YOUR_USERNAME/kube-mcp:latest
```

### 2. Deploy to Kubernetes

Using kubectl:

```bash
# Apply all manifests
kubectl apply -f deployments/kubernetes/

# Or using kustomize
kubectl apply -k deployments/kubernetes/
```

### 3. Verify Deployment

```bash
# Check deployment status
kubectl get deployments -n kube-mcp

# Check pod status
kubectl get pods -n kube-mcp

# View logs
kubectl logs -n kube-mcp -l app=kube-mcp -f
```

## RBAC Roles

kube-mcp provides two RBAC roles:

### Reader Role (Read-Only Access)

The `kube-mcp-reader` role provides read-only access to cluster resources:

- **Use case**: Users who only need to view resources
- **Permissions**: `get`, `list`, `watch` on most resources
- **Service Account**: `kube-mcp-reader`

### Admin Role (Full Access)

The `kube-mcp-admin` role provides full access to cluster resources:

- **Use case**: Users who need to create, update, and delete resources
- **Permissions**: All verbs (`*`) on most resources, except RBAC (read-only)
- **Service Account**: `kube-mcp-admin`

### Choosing the Right Role

By default, the deployment uses the **reader** role for security.

To use the **admin** role, edit `deployments/kubernetes/deployment.yaml`:

```yaml
spec:
  template:
    spec:
      serviceAccountName: kube-mcp-admin  # Changed from kube-mcp-reader
```

## Configuration

### Environment Variables

Configure kube-mcp behavior using the ConfigMap:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: kube-mcp-config
  namespace: kube-mcp
data:
  LOG_LEVEL: "info"           # debug, info, warn, error
  DEFAULT_NAMESPACE: "default" # Default namespace for operations
  MAX_LIST_LIMIT: "100"        # Maximum items in list operations
```

### Custom Configuration

To customize the configuration:

1. Edit `deployments/kubernetes/deployment.yaml`
2. Modify the ConfigMap section
3. Reapply: `kubectl apply -f deployments/kubernetes/deployment.yaml`

## Security Best Practices

### 1. Use Read-Only Role by Default

Start with the reader role and only grant admin permissions when needed:

```bash
# Deploy with reader role (default)
kubectl apply -f deployments/kubernetes/
```

### 2. Enable Pod Security Standards

Apply Pod Security Standards to the namespace:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: kube-mcp
  labels:
    pod-security.kubernetes.io/enforce: restricted
    pod-security.kubernetes.io/audit: restricted
    pod-security.kubernetes.io/warn: restricted
```

### 3. Network Policies

Restrict network access to kube-mcp pods:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: kube-mcp-deny-all
  namespace: kube-mcp
spec:
  podSelector:
    matchLabels:
      app: kube-mcp
  policyTypes:
    - Ingress
    - Egress
  egress:
    - to:
        - namespaceSelector: {}
      ports:
        - protocol: TCP
          port: 443  # Kubernetes API server
```

### 4. Resource Limits

The deployment includes resource limits by default:

```yaml
resources:
  requests:
    memory: "64Mi"
    cpu: "100m"
  limits:
    memory: "256Mi"
    cpu: "500m"
```

Adjust based on your cluster size and usage patterns.

## Multi-Cluster Deployment

For managing multiple clusters, deploy kube-mcp to each cluster:

### Option 1: Separate Deployments

Deploy to each cluster independently:

```bash
# Deploy to cluster 1
kubectl --context=cluster1 apply -k deployments/kubernetes/

# Deploy to cluster 2
kubectl --context=cluster2 apply -k deployments/kubernetes/
```

### Option 2: Hub-and-Spoke Model

Deploy a central kube-mcp instance with access to multiple clusters:

1. Create a kubeconfig with all cluster contexts
2. Mount it as a secret in the deployment
3. Configure kube-mcp to use the custom kubeconfig

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: kubeconfig
  namespace: kube-mcp
type: Opaque
data:
  config: <base64-encoded-kubeconfig>
---
# Add to deployment
spec:
  template:
    spec:
      volumes:
        - name: kubeconfig
          secret:
            secretName: kubeconfig
      containers:
        - name: kube-mcp
          volumeMounts:
            - name: kubeconfig
              mountPath: /home/mcp/.kube
              readOnly: true
          env:
            - name: KUBECONFIG
              value: /home/mcp/.kube/config
```

## Monitoring and Observability

### Health Checks

The deployment includes liveness and readiness probes:

```yaml
livenessProbe:
  exec:
    command:
      - /usr/local/bin/kube-mcp
      - --version
  initialDelaySeconds: 10
  periodSeconds: 30

readinessProbe:
  exec:
    command:
      - /usr/local/bin/kube-mcp
      - --version
  initialDelaySeconds: 5
  periodSeconds: 10
```

### Logging

View logs in real-time:

```bash
# Follow logs
kubectl logs -n kube-mcp -l app=kube-mcp -f

# View logs from all pods
kubectl logs -n kube-mcp -l app=kube-mcp --all-containers=true

# Enable debug logging
kubectl set env deployment/kube-mcp -n kube-mcp LOG_LEVEL=debug
```

### Metrics

Integrate with Prometheus for monitoring:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: kube-mcp-metrics
  namespace: kube-mcp
  labels:
    app: kube-mcp
  annotations:
    prometheus.io/scrape: "true"
    prometheus.io/port: "8080"
    prometheus.io/path: "/metrics"
spec:
  selector:
    app: kube-mcp
  ports:
    - name: metrics
      port: 8080
```

## Troubleshooting

### Pod Fails to Start

**Check RBAC permissions:**

```bash
# Verify service account exists
kubectl get sa -n kube-mcp

# Verify cluster role bindings
kubectl get clusterrolebinding | grep kube-mcp

# Check pod events
kubectl describe pod -n kube-mcp -l app=kube-mcp
```

**Check image availability:**

```bash
# Verify image pull
kubectl describe pod -n kube-mcp -l app=kube-mcp | grep -A 5 "Events:"

# Check image pull secrets if using private registry
kubectl get secrets -n kube-mcp
```

### Permission Denied Errors

**Verify the correct role is assigned:**

```bash
# Check which service account the pod uses
kubectl get deployment kube-mcp -n kube-mcp -o yaml | grep serviceAccountName

# Verify role bindings
kubectl get clusterrolebinding kube-mcp-reader -o yaml
kubectl get clusterrolebinding kube-mcp-admin -o yaml
```

### High Resource Usage

**Check resource usage:**

```bash
# Check pod resource usage
kubectl top pod -n kube-mcp

# Check resource limits
kubectl describe deployment kube-mcp -n kube-mcp | grep -A 5 "Limits"
```

**Adjust limits if needed:**

```bash
# Increase memory limit
kubectl set resources deployment kube-mcp -n kube-mcp \
  --limits=memory=512Mi,cpu=1000m \
  --requests=memory=128Mi,cpu=200m
```

## Upgrading

### Rolling Update

```bash
# Update image
kubectl set image deployment/kube-mcp kube-mcp=kube-mcp:v2.0.0 -n kube-mcp

# Or reapply manifests
kubectl apply -k deployments/kubernetes/

# Monitor rollout
kubectl rollout status deployment/kube-mcp -n kube-mcp
```

### Rollback

```bash
# Rollback to previous version
kubectl rollout undo deployment/kube-mcp -n kube-mcp

# Rollback to specific revision
kubectl rollout undo deployment/kube-mcp -n kube-mcp --to-revision=2
```

## Uninstallation

```bash
# Delete all resources
kubectl delete -k deployments/kubernetes/

# Or delete namespace (removes everything)
kubectl delete namespace kube-mcp
```

## Advanced Configuration

### Using Kustomize Overlays

Create environment-specific configurations:

```bash
# Create overlay structure
mkdir -p deployments/kubernetes/overlays/production
mkdir -p deployments/kubernetes/overlays/staging

# Production overlay
cat > deployments/kubernetes/overlays/production/kustomization.yaml <<EOF
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
bases:
  - ../../base
patchesStrategicMerge:
  - replica-count.yaml
  - resources.yaml
EOF

# Apply production overlay
kubectl apply -k deployments/kubernetes/overlays/production/
```

### Helm Chart

For Helm users, consider creating a Helm chart:

```bash
# Create Helm chart structure
helm create kube-mcp-chart

# Package and install
helm package kube-mcp-chart
helm install kube-mcp ./kube-mcp-chart-0.1.0.tgz -n kube-mcp --create-namespace
```

## Next Steps

- [Local Usage Guide](local-usage.md) - Run kube-mcp locally
- [Security Best Practices](#security-best-practices) - Harden your deployment
- [Monitoring Setup](#monitoring-and-observability) - Set up observability

# Local Usage Guide

This guide explains how to use kube-mcp locally for Kubernetes cluster management with Claude.

## Prerequisites

- Go 1.22+ (for building from source)
- Access to a Kubernetes cluster
- Valid kubeconfig file (`~/.kube/config`)
- Claude Desktop application (for AI integration)

## Building from Source

```bash
# Clone the repository
cd /path/to/kube-mcp

# Build the binary
go build -o bin/kube-mcp ./cmd/kube-mcp

# Verify the build
./bin/kube-mcp --version
```

## Running Locally

### Standalone Mode

Run the MCP server directly with stdio transport:

```bash
./bin/kube-mcp
```

The server will:
1. Auto-detect kubeconfig at `~/.kube/config`
2. Use the current context from kubeconfig
3. Start listening for MCP requests via stdio

### With Custom Configuration

Use environment variables to customize behavior:

```bash
export LOG_LEVEL=debug
export DEFAULT_NAMESPACE=production
export MAX_LIST_LIMIT=200
export KUBECONFIG=/path/to/custom/kubeconfig

./bin/kube-mcp
```

## Claude Desktop Integration

To use kube-mcp with Claude Desktop, add the server configuration to Claude's MCP settings.

### Step 1: Locate Claude Desktop Config

The configuration file location depends on your OS:

- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Linux**: `~/.config/Claude/claude_desktop_config.json`
- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

### Step 2: Add kube-mcp Server

Edit the config file and add kube-mcp to the `mcpServers` section:

```json
{
  "mcpServers": {
    "kube-mcp": {
      "command": "/absolute/path/to/kube-mcp/bin/kube-mcp",
      "args": [],
      "env": {
        "LOG_LEVEL": "info",
        "DEFAULT_NAMESPACE": "default",
        "MAX_LIST_LIMIT": "100"
      }
    }
  }
}
```

**Important**: Use the absolute path to the kube-mcp binary.

### Step 3: Restart Claude Desktop

After saving the configuration:
1. Quit Claude Desktop completely
2. Restart Claude Desktop
3. The kube-mcp server should now be available

### Step 4: Verify Integration

In Claude Desktop, you can now use Kubernetes operations:

**Example prompts:**

- "List all pods in the default namespace"
- "Get the deployment named nginx-deployment"
- "Show me the events for the pod failing-pod"
- "Describe the service my-service in the production namespace"

## Available MCP Tools

### k8s_get_resource

Get a single Kubernetes resource.

**Parameters:**
- `kind` (required): Resource kind (pod, deployment, service, etc.)
- `name` (required): Resource name
- `namespace` (optional): Resource namespace
- `context` (optional): Kubeconfig context
- `format` (optional): Output format (table, json, yaml)

**Example:**
```json
{
  "kind": "pod",
  "name": "nginx-pod",
  "namespace": "default",
  "format": "yaml"
}
```

### k8s_list_resources

List multiple Kubernetes resources with filtering.

**Parameters:**
- `kind` (required): Resource kind to list
- `namespace` (optional): Namespace to list from (omit for all)
- `labelSelector` (optional): Filter by labels (e.g., "app=nginx,env=prod")
- `fieldSelector` (optional): Filter by fields (e.g., "status.phase=Running")
- `limit` (optional): Maximum items to return (default: 100)
- `context` (optional): Kubeconfig context
- `format` (optional): Output format (table, json, yaml)

**Example:**
```json
{
  "kind": "pod",
  "namespace": "production",
  "labelSelector": "app=nginx",
  "limit": 50,
  "format": "table"
}
```

### k8s_describe_resource

Get detailed information about a resource including events, conditions, and related resources.

**Parameters:**
- `kind` (required): Resource kind
- `name` (required): Resource name
- `namespace` (optional): Resource namespace
- `context` (optional): Kubeconfig context

**Example:**
```json
{
  "kind": "deployment",
  "name": "web-app",
  "namespace": "production"
}
```

### k8s_create_resource

Create a new Kubernetes resource from a YAML or JSON manifest.

**Parameters:**
- `manifest` (required): Resource manifest in YAML or JSON format
- `namespace` (optional): Override namespace in manifest
- `context` (optional): Kubeconfig context
- `dryRun` (optional): Perform dry-run validation only (default: false)

**Example:**
```json
{
  "manifest": "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: my-config\ndata:\n  key: value",
  "namespace": "default",
  "dryRun": false
}
```

### k8s_update_resource

Update an existing Kubernetes resource from a YAML or JSON manifest.

**Parameters:**
- `manifest` (required): Updated resource manifest in YAML or JSON
- `namespace` (optional): Override namespace in manifest
- `context` (optional): Kubeconfig context
- `dryRun` (optional): Perform dry-run validation only

**Example:**
```json
{
  "manifest": "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: my-config\ndata:\n  key: new-value",
  "namespace": "default"
}
```

### k8s_delete_resource

Delete a Kubernetes resource by kind, namespace, and name.

**Parameters:**
- `kind` (required): Resource kind
- `name` (required): Resource name
- `namespace` (optional): Resource namespace
- `context` (optional): Kubeconfig context
- `gracePeriodSeconds` (optional): Grace period for pod termination
- `propagationPolicy` (optional): Deletion propagation (Foreground, Background, Orphan)

**Example:**
```json
{
  "kind": "deployment",
  "name": "old-app",
  "namespace": "staging",
  "gracePeriodSeconds": 30
}
```

### k8s_apply_resource

Apply a Kubernetes resource using server-side apply. Creates if doesn't exist, updates if it does.

**Parameters:**
- `manifest` (required): Resource manifest in YAML or JSON format
- `namespace` (optional): Override namespace in manifest
- `context` (optional): Kubeconfig context
- `fieldManager` (optional): Field manager name (default: kube-mcp)
- `force` (optional): Force apply to resolve conflicts

**Example:**
```json
{
  "manifest": "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: nginx\nspec:\n  replicas: 3\n  selector:\n    matchLabels:\n      app: nginx\n  template:\n    metadata:\n      labels:\n        app: nginx\n    spec:\n      containers:\n      - name: nginx\n        image: nginx:latest",
  "namespace": "default",
  "force": false
}
```

### k8s_scale_resource

Scale a deployment, statefulset, or replicaset to a specified number of replicas.

**Parameters:**
- `kind` (required): Resource kind (deployment, statefulset, replicaset)
- `name` (required): Resource name
- `namespace` (required): Resource namespace
- `replicas` (required): Desired number of replicas
- `context` (optional): Kubeconfig context

**Example:**
```json
{
  "kind": "deployment",
  "name": "web-app",
  "namespace": "production",
  "replicas": 5
}
```

### k8s_get_logs

Get logs from a pod container with various filtering options.

**Parameters:**
- `pod` (required): Pod name
- `namespace` (optional): Pod namespace
- `container` (optional): Container name (defaults to first container)
- `previous` (optional): Get logs from previous container instance
- `timestamps` (optional): Include timestamps in log lines
- `tailLines` (optional): Number of lines from the end of logs to show
- `sinceSeconds` (optional): Show logs from last N seconds
- `context` (optional): Kubeconfig context

**Example:**
```json
{
  "pod": "nginx-pod",
  "namespace": "production",
  "container": "nginx",
  "tailLines": 100,
  "timestamps": true
}
```

### k8s_exec_command

Execute a command in a pod container and get the output.

**Parameters:**
- `pod` (required): Pod name
- `command` (required): Command to execute as array of strings
- `namespace` (optional): Pod namespace
- `container` (optional): Container name (defaults to first container)
- `context` (optional): Kubeconfig context

**Example:**
```json
{
  "pod": "debug-pod",
  "namespace": "default",
  "container": "app",
  "command": ["ls", "-la", "/app"]
}
```

### k8s_get_events

Get Kubernetes events for troubleshooting and monitoring.

**Parameters:**
- `namespace` (optional): Namespace to get events from
- `kind` (optional): Filter events by resource kind
- `name` (optional): Filter events by resource name
- `fieldSelector` (optional): Field selector for filtering
- `labelSelector` (optional): Label selector for filtering
- `limit` (optional): Maximum events to return
- `context` (optional): Kubeconfig context

**Example (all events in namespace):**
```json
{
  "namespace": "production",
  "limit": 50
}
```

**Example (events for specific resource):**
```json
{
  "namespace": "production",
  "kind": "Pod",
  "name": "failing-pod"
}
```

### k8s_list_nodes

List all nodes in the Kubernetes cluster.

**Parameters:**
- `context` (optional): Kubeconfig context

**Example:**
```json
{
  "context": "production-cluster"
}
```

### k8s_get_node

Get detailed information about a specific node.

**Parameters:**
- `name` (required): Node name
- `context` (optional): Kubeconfig context

**Example:**
```json
{
  "name": "node-1"
}
```

### k8s_list_namespaces

List all namespaces in the cluster.

**Parameters:**
- `context` (optional): Kubeconfig context

**Example:**
```json
{}
```

### k8s_get_cluster_info

Get general information about the cluster.

**Parameters:**
- `context` (optional): Kubeconfig context

**Example:**
```json
{}
```

### k8s_list_contexts

List all available kubeconfig contexts.

**Parameters:**
None

**Example:**
```json
{}
```

### k8s_list_api_resources

List all API resources available in the cluster.

**Parameters:**
- `kind` (optional): Filter by resource kind
- `context` (optional): Kubeconfig context

**Example (all resources):**
```json
{}
```

**Example (filter by kind):**
```json
{
  "kind": "Pod"
}
```

## Multi-Cluster Usage

If you have multiple clusters configured in your kubeconfig, you can switch between them:

1. **List available contexts:**
   Ask Claude: "What Kubernetes contexts are available?"

2. **Use a specific context:**
   Include the `context` parameter in your requests:
   ```json
   {
     "kind": "pod",
     "name": "my-pod",
     "context": "staging-cluster"
   }
   ```

## Troubleshooting

### Connection Issues

**Problem**: "Failed to create Kubernetes client"

**Solution**:
- Verify your kubeconfig is valid: `kubectl cluster-info`
- Check kubeconfig path: `echo $KUBECONFIG` or check `~/.kube/config`
- Ensure you have network access to the cluster

### Permission Errors

**Problem**: "Forbidden" or "Unauthorized" errors

**Solution**:
- Check your Kubernetes RBAC permissions
- Verify your user/service account has appropriate roles
- Test with kubectl: `kubectl auth can-i list pods`

### Claude Desktop Not Detecting Server

**Problem**: kube-mcp tools not available in Claude Desktop

**Solution**:
1. Check the configuration file path is correct
2. Verify the binary path is absolute (not relative)
3. Check Claude Desktop logs (Help → View Logs)
4. Ensure the binary has execute permissions: `chmod +x bin/kube-mcp`
5. Restart Claude Desktop completely

### High Resource Usage

**Problem**: Server uses too much memory

**Solution**:
- Reduce `MAX_LIST_LIMIT` environment variable
- Use more specific label/field selectors
- Limit namespace scope when listing resources

## Logs and Debugging

### Enable Debug Logging

```bash
export LOG_LEVEL=debug
./bin/kube-mcp
```

### Log Locations

When run from Claude Desktop, logs appear in:
- **macOS/Linux**: stderr output visible in Console.app or terminal logs
- Check Claude Desktop logs: Help → View Logs

### Common Log Messages

- `INFO: MCP server initialized` - Server started successfully
- `INFO: Getting resource` - Resource operation in progress
- `ERROR: failed to get resource: not found` - Resource doesn't exist
- `WARN: permission denied` - RBAC permission issue

## Best Practices

1. **Use Label Selectors**: When listing resources, use label selectors to reduce result size
   ```json
   {
     "kind": "pod",
     "labelSelector": "app=nginx,environment=production"
   }
   ```

2. **Specify Namespaces**: Always specify namespace when known to improve performance
   ```json
   {
     "kind": "deployment",
     "name": "web-app",
     "namespace": "production"
   }
   ```

3. **Limit Results**: Use appropriate limits for list operations
   ```json
   {
     "kind": "pod",
     "limit": 20
   }
   ```

4. **Use Describe for Details**: Use `k8s_describe_resource` instead of `k8s_get_resource` when you need full context including events and related resources

5. **Check Logs**: Monitor logs to understand what the server is doing and catch errors early

## Next Steps

- [Cluster Deployment Guide](cluster-deployment.md) - Deploy kube-mcp to your cluster
- [Contributing](../README.md#contributing) - Contribute to the project
- [GitHub Issues](https://github.com/pdrebes/kube-mcp/issues) - Report issues or request features

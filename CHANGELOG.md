# Changelog

All notable changes to kube-mcp will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-12-22

### Added

#### Phase 1: Foundation
- Go module initialization with MCP SDK v1.1.0 and client-go v0.29.0
- Configuration management with auto-detection between in-cluster and kubeconfig authentication
- Kubernetes client wrapper supporting both typed and dynamic clients
- Discovery client for API resource discovery
- Comprehensive error handling with MCPError type
- Input validation utilities
- Thread-safe configuration with context management

#### Phase 2: Resource Read Operations
- MCP server initialization with stdio transport
- `k8s_get_resource` - Get single Kubernetes resources
- `k8s_list_resources` - List resources with filtering (labels, fields, limits)
- `k8s_describe_resource` - Detailed resource information with events and related pods
- Multiple output formats: table, JSON, YAML
- Claude Desktop integration example configuration

#### Phase 3: Management Operations
- `k8s_create_resource` - Create resources from YAML/JSON manifests
- `k8s_update_resource` - Update existing resources
- `k8s_delete_resource` - Delete resources with grace periods and propagation policies
- `k8s_apply_resource` - Server-side apply with field manager and force option
- `k8s_scale_resource` - Scale deployments, statefulsets, and replicasets
- Manifest validation and dry-run support
- Comprehensive error handling for all operations

#### Phase 4: Debugging Operations
- `k8s_get_logs` - Retrieve pod logs with filtering options
  - Container selection
  - Tail lines, timestamps, previous container logs
  - Since seconds and limit bytes support
- `k8s_exec_command` - Execute commands in pod containers
  - Stdout/stderr capture
  - Exit code tracking
- `k8s_get_events` - Monitor Kubernetes events
  - Namespace-wide or resource-specific filtering
  - Event sorting and formatting

#### Phase 5: Cluster Information
- `k8s_list_nodes` - List all cluster nodes with status and roles
- `k8s_get_node` - Detailed node information
  - Capacity and allocatable resources
  - Node conditions and taints
  - Pod count tracking
- `k8s_list_namespaces` - List all namespaces with metadata
- `k8s_get_cluster_info` - Cluster version and statistics
- `k8s_list_contexts` - List available kubeconfig contexts
- `k8s_list_api_resources` - Discover API resources with optional kind filtering
- Multi-cluster support via context switching

#### Phase 6: Deployment & Production
- Multi-stage Dockerfile with distroless base image
- Kubernetes deployment manifests
  - Namespace, ServiceAccounts, ConfigMap
  - Deployment with security best practices
  - Service for internal access
- RBAC configuration
  - Reader role (read-only access)
  - Admin role (full CRUD access)
  - ClusterRole and ClusterRoleBinding for both
- Security hardening
  - Non-root user (UID 65532)
  - Read-only root filesystem
  - No privilege escalation
  - Dropped capabilities
  - seccomp profile
- Resource limits and health checks
- Kustomize support
- Comprehensive deployment documentation

#### Documentation
- Local usage guide with all tool examples
- Cluster deployment guide with best practices
- Security guidelines and RBAC recommendations
- Multi-cluster deployment strategies
- Troubleshooting guides
- Example configurations for Claude Desktop

### Security

- Authentication auto-detection (in-cluster vs kubeconfig)
- RBAC with principle of least privilege
- Non-root container execution
- Read-only root filesystem
- Capability dropping
- Input validation and sanitization
- Error handling without information leakage

### Performance

- Hybrid client approach (typed + dynamic)
- Resource caching for GVR mappings
- Efficient API discovery
- Configurable list limits to prevent excessive API calls

## [Unreleased]

### Planned
- E2E testing suite
- Performance benchmarks
- Prometheus metrics endpoint
- Helm chart
- Additional output formats
- Custom resource support improvements

---

## Version History

### [1.0.0] - 2025-12-22
- Initial production release
- Complete feature set with 17 MCP tools
- Production-ready deployment artifacts
- Comprehensive documentation

[1.0.0]: https://github.com/pdrebes/kube-mcp/releases/tag/v1.0.0
[Unreleased]: https://github.com/pdrebes/kube-mcp/compare/v1.0.0...HEAD

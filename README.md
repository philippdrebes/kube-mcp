# kube-mcp

[![CI](https://github.com/pdrebes/kube-mcp/actions/workflows/ci.yaml/badge.svg)](https://github.com/pdrebes/kube-mcp/actions/workflows/ci.yaml)
[![Go Report Card](https://goreportcard.com/badge/github.com/pdrebes/kube-mcp)](https://goreportcard.com/report/github.com/pdrebes/kube-mcp)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/github/go-mod/go-version/pdrebes/kube-mcp)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/pdrebes/kube-mcp)](https://github.com/pdrebes/kube-mcp/releases)

A Model Context Protocol (MCP) server for Kubernetes, enabling AI assistants like Claude to interact with Kubernetes clusters through a standardized interface.

## Overview

kube-mcp is a Go-based MCP server that exposes comprehensive Kubernetes operations as MCP tools. It supports both local development (using kubeconfig) and in-cluster deployment (using service accounts), with multi-cluster capabilities.

## Quick Start

### Local Usage with Claude Desktop

1. **Build the binary:**
   ```bash
   git clone https://github.com/pdrebes/kube-mcp.git
   cd kube-mcp
   go build -o bin/kube-mcp ./cmd/kube-mcp
   ```

2. **Configure Claude Desktop** (`~/.config/Claude/claude_desktop_config.json`):
   ```json
   {
     "mcpServers": {
       "kube-mcp": {
         "command": "/absolute/path/to/kube-mcp/bin/kube-mcp",
         "args": []
       }
     }
   }
   ```

3. **Restart Claude Desktop** and start managing your Kubernetes cluster!

### Cluster Deployment

Deploy to your Kubernetes cluster:

```bash
# Apply manifests
kubectl apply -k deployments/kubernetes/

# Verify deployment
kubectl get pods -n kube-mcp
```

See [Cluster Deployment Guide](examples/cluster-deployment.md) for details.

## Features

- **Comprehensive Kubernetes Operations**:
  - Resource read operations (get, list, describe)
  - Resource management (create, update, delete, apply, scale)
  - Debugging tools (logs, exec, events)
  - Cluster information (nodes, contexts, namespaces)

- **Flexible Authentication**:
  - Auto-detection between in-cluster and kubeconfig auth
  - Support for multiple kubeconfig contexts
  - Context switching at runtime

- **Security First**:
  - RBAC with separate reader and admin roles
  - Input validation and sanitization
  - Secret redaction capabilities
  - Non-root container execution

- **Production Ready**:
  - Structured logging
  - Comprehensive error handling
  - Kubernetes deployment manifests
  - Docker support

## Available MCP Tools

kube-mcp provides **17 MCP tools** organized into four categories:

### Resource Operations (3 tools)
- `k8s_get_resource` - Get a single resource
- `k8s_list_resources` - List resources with filtering
- `k8s_describe_resource` - Detailed resource information

### Management Operations (5 tools)
- `k8s_create_resource` - Create from YAML/JSON
- `k8s_update_resource` - Update existing resources
- `k8s_delete_resource` - Delete resources
- `k8s_apply_resource` - Server-side apply
- `k8s_scale_resource` - Scale workloads

### Debugging Operations (3 tools)
- `k8s_get_logs` - Retrieve pod logs
- `k8s_exec_command` - Execute commands in containers
- `k8s_get_events` - Monitor cluster events

### Cluster Information (6 tools)
- `k8s_list_nodes` - List cluster nodes
- `k8s_get_node` - Get node details
- `k8s_list_namespaces` - List namespaces
- `k8s_get_cluster_info` - Cluster version and stats
- `k8s_list_contexts` - List kubeconfig contexts
- `k8s_list_api_resources` - Discover API resources

See [Local Usage Guide](examples/local-usage.md) for detailed tool documentation and examples.

## Current Status

**Phase 6 (Deployment & Production) - COMPLETE ✅**

**Phase 1 (Foundation) - COMPLETE ✅**
- ✅ Project structure and Go module initialization
- ✅ Configuration management with auth auto-detection
- ✅ Kubernetes client wrapper (typed + dynamic)
- ✅ Error handling and validation utilities
- ✅ Basic server entry point

**Phase 2 (Resource Read Operations) - COMPLETE ✅**
- ✅ MCP server initialization with stdio transport
- ✅ Resource read operations (Get, List, Describe)
- ✅ Three functional MCP tools: `k8s_get_resource`, `k8s_list_resources`, `k8s_describe_resource`
- ✅ Claude Desktop integration example
- ✅ Comprehensive usage documentation

**Phase 3 (Management Operations) - COMPLETE ✅**
- ✅ Resource management operations (Create, Update, Delete, Apply, Scale)
- ✅ Five management MCP tools: `k8s_create_resource`, `k8s_update_resource`, `k8s_delete_resource`, `k8s_apply_resource`, `k8s_scale_resource`
- ✅ Manifest validation and dry-run support
- ✅ Server-side apply with field manager
- ✅ Scaling for deployments, statefulsets, and replicasets

**Phase 4 (Debugging Operations) - COMPLETE ✅**
- ✅ Pod logs retrieval with filtering options
- ✅ Command execution in containers
- ✅ Event monitoring and filtering
- ✅ Three debugging MCP tools: `k8s_get_logs`, `k8s_exec_command`, `k8s_get_events`

**Phase 5 (Cluster Information) - COMPLETE ✅**
- ✅ Node listing and detailed node information
- ✅ Namespace management
- ✅ Cluster information and version
- ✅ Kubeconfig context listing
- ✅ API resource discovery
- ✅ Six cluster MCP tools: `k8s_list_nodes`, `k8s_get_node`, `k8s_list_namespaces`, `k8s_get_cluster_info`, `k8s_list_contexts`, `k8s_list_api_resources`

**Production ready!** kube-mcp now provides complete Kubernetes management through AI with full feature coverage. Total: **17 MCP tools** across all operations.

**Phase 6 (Deployment & Production) - COMPLETE ✅**
- ✅ Multi-stage Docker build with distroless base
- ✅ Kubernetes deployment manifests
- ✅ RBAC roles (reader and admin)
- ✅ Security hardening (non-root, read-only filesystem)
- ✅ Production deployment documentation

## Prerequisites

- **Go**: 1.22 or later
- **Kubernetes**: Access to a Kubernetes cluster (v1.24+)
- **kubectl**: Configured with valid credentials
- **Docker**: For building container images (optional)

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/pdrebes/kube-mcp.git
cd kube-mcp

# Build the binary
go build -o bin/kube-mcp ./cmd/kube-mcp

# Run locally
./bin/kube-mcp
```

### Using Docker

```bash
# Build Docker image
docker build -t kube-mcp:latest -f deployments/docker/Dockerfile .

# Run with kubeconfig
docker run -v ~/.kube/config:/home/mcp/.kube/config kube-mcp:latest
```

## Configuration

kube-mcp is configured through environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `LOG_LEVEL` | Logging level (debug, info, warn, error) | `info` |
| `MCP_TRANSPORT` | Transport type (stdio, http) | `stdio` |
| `HTTP_ADDR` | HTTP server address (if using HTTP transport) | `:8080` |
| `DEFAULT_NAMESPACE` | Default namespace for operations | `default` |
| `MAX_LIST_LIMIT` | Maximum items to return in list operations | `100` |
| `KUBECONFIG` | Path to kubeconfig file | `~/.kube/config` |

### Example

```bash
export LOG_LEVEL=debug
export DEFAULT_NAMESPACE=production
./bin/kube-mcp
```

## Development

### Project Structure

```
kube-mcp/
├── cmd/kube-mcp/          # Main application entry point
├── internal/
│   ├── config/            # Configuration and authentication
│   ├── k8s/               # Kubernetes client wrapper
│   ├── mcp/               # MCP server and tools (Phase 2)
│   └── util/              # Utilities (errors, validation)
├── deployments/           # Deployment artifacts (Phase 6)
│   ├── kubernetes/        # K8s manifests
│   └── docker/            # Dockerfile
└── examples/              # Usage examples and guides
```

### Building

```bash
# Build for current platform
go build -o bin/kube-mcp ./cmd/kube-mcp

# Build for Linux (for container images)
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo \
  -ldflags="-w -s" -o bin/kube-mcp-linux ./cmd/kube-mcp

# Run tests (Phase 1 foundation tests coming soon)
go test ./...

# Run with race detector
go test -race ./...
```

### Code Quality

```bash
# Run linter (optional but recommended)
golangci-lint run

# Format code
go fmt ./...

# Vet code
go vet ./...
```

## Architecture

### Authentication Flow

1. **Auto-detection**: Check for in-cluster service account
2. **In-cluster**: Use `/var/run/secrets/kubernetes.io/serviceaccount/token`
3. **Kubeconfig**: Fall back to `~/.kube/config` or `$KUBECONFIG`
4. **Multi-cluster**: Support context switching for multiple clusters

### Client Strategy

- **Typed Clientset**: Primary client for core Kubernetes resources (compile-time safety)
- **Dynamic Client**: Fallback for CRDs and unknown resource types
- **Discovery Client**: API resource discovery and validation

## Roadmap

### ✅ Phase 1: Foundation (COMPLETE)
- Project setup and Kubernetes client
- Authentication auto-detection
- Error handling and validation

### ✅ Phase 2: Resource Read Operations (COMPLETE)
- MCP server initialization
- Get, list, and describe operations
- Integration with Claude Desktop

### ✅ Phase 3: Management Operations (COMPLETE)
- Create, update, delete, apply
- Resource scaling
- Manifest validation

### ✅ Phase 4: Debugging Operations (COMPLETE)
- Pod logs retrieval
- Container exec
- Event monitoring

### ✅ Phase 5: Cluster Information (COMPLETE)
- Node information
- Multi-cluster support
- API resource discovery

### ✅ Phase 6: Deployment & Production (COMPLETE)
- Docker image
- Kubernetes manifests
- RBAC configuration
- Security hardening

### ✅ Phase 7: Polish & Release (COMPLETE)
- Complete documentation
- CI/CD workflows
- v1.0.0 release

### Future Enhancements

Planned features for future releases:
- E2E testing suite
- Prometheus metrics endpoint
- Helm chart
- Additional resource types support
- Performance optimizations
- Watch/stream support for resources

## Contributing

Contributions are welcome! We appreciate your help in making kube-mcp better.

**Quick links:**
- [Contributing Guide](CONTRIBUTING.md) - Detailed contribution guidelines
- [Code of Conduct](CONTRIBUTING.md#code-of-conduct) - Community guidelines
- [Issue Tracker](https://github.com/pdrebes/kube-mcp/issues) - Report bugs or request features

**Quick start for contributors:**

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes and test
4. Commit with clear messages (`git commit -m 'Add amazing feature'`)
5. Push to your fork (`git push origin feature/amazing-feature`)
6. Open a Pull Request

See [CONTRIBUTING.md](CONTRIBUTING.md) for detailed guidelines.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [Model Context Protocol (MCP)](https://modelcontextprotocol.io/)
- [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [Kubernetes Client-Go](https://github.com/kubernetes/client-go)
- [Claude](https://claude.ai/) by Anthropic

## Support

For issues, questions, or contributions, please open an issue on GitHub.

## Related Projects

- [MCP Specification](https://spec.modelcontextprotocol.io/)
- [Claude Desktop](https://claude.ai/download)
- [Kubernetes](https://kubernetes.io/)

---

**Note**: kube-mcp is production-ready! Phases 1-6 are complete. Deploy it locally or to your Kubernetes cluster for comprehensive cluster management through AI.

**Features:**
- ✅ **17 MCP tools** covering all Kubernetes operations
- ✅ Resource operations (CRUD, apply, scale)
- ✅ Debugging (logs, exec, events)
- ✅ Cluster information (nodes, namespaces, contexts, API resources)
- ✅ Multi-cluster support via context switching
- ✅ Production-ready Docker images and Kubernetes manifests
- ✅ RBAC with reader and admin roles
- ✅ Security hardening (non-root, read-only filesystem)

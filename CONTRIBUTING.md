# Contributing to kube-mcp

Thank you for your interest in contributing to kube-mcp! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [Making Changes](#making-changes)
- [Testing](#testing)
- [Submitting Changes](#submitting-changes)
- [Code Style](#code-style)
- [Project Structure](#project-structure)

## Code of Conduct

This project follows a simple code of conduct:

- Be respectful and inclusive
- Focus on constructive feedback
- Help others learn and grow
- Maintain a positive environment

## Getting Started

### Prerequisites

- Go 1.22 or later
- Access to a Kubernetes cluster (for testing)
- kubectl configured with valid credentials
- Git for version control

### Finding Issues

- Check the [issue tracker](https://github.com/pdrebes/kube-mcp/issues) for open issues
- Look for issues labeled `good first issue` or `help wanted`
- If you find a bug or have a feature request, open a new issue

## Development Setup

### 1. Fork and Clone

```bash
# Fork the repository on GitHub, then clone your fork
git clone https://github.com/YOUR_USERNAME/kube-mcp.git
cd kube-mcp

# Add upstream remote
git remote add upstream https://github.com/pdrebes/kube-mcp.git
```

### 2. Install Dependencies

```bash
# Download Go dependencies
go mod download

# Verify everything works
go build -o bin/kube-mcp ./cmd/kube-mcp
```

### 3. Set Up Pre-commit Hooks (Optional)

```bash
# Install golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
golangci-lint run
```

## Making Changes

### 1. Create a Branch

```bash
# Update your fork
git checkout main
git pull upstream main

# Create a feature branch
git checkout -b feature/your-feature-name
```

Branch naming conventions:
- `feature/` - New features
- `fix/` - Bug fixes
- `docs/` - Documentation changes
- `refactor/` - Code refactoring
- `test/` - Test additions or changes

### 2. Make Your Changes

Follow these guidelines:

- **Keep changes focused**: One feature or fix per PR
- **Write clear code**: Use meaningful variable names and add comments for complex logic
- **Follow Go conventions**: Use `gofmt` and follow [Effective Go](https://golang.org/doc/effective_go)
- **Update documentation**: Keep README and other docs in sync with code changes
- **Add tests**: Include tests for new functionality (when applicable)

### 3. Commit Your Changes

Write clear, concise commit messages:

```bash
# Good commit messages
git commit -m "Add support for CronJob resources"
git commit -m "Fix panic when namespace is empty"
git commit -m "Update README with new tool examples"

# Bad commit messages
git commit -m "fixed stuff"
git commit -m "updates"
git commit -m "WIP"
```

Commit message format:
```
<type>: <short summary>

<optional detailed description>

<optional footer with issue references>
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`

Example:
```
feat: add support for StatefulSet scaling

Implement scaling operations for StatefulSets in addition to
Deployments and ReplicaSets. Updates the k8s_scale_resource
tool to handle all three resource types.

Closes #123
```

## Testing

### Manual Testing

```bash
# Build the binary
go build -o bin/kube-mcp ./cmd/kube-mcp

# Test locally with your kubeconfig
./bin/kube-mcp

# Test with Claude Desktop
# Update your claude_desktop_config.json and restart Claude
```

### Code Quality

```bash
# Format code
go fmt ./...

# Vet code
go vet ./...

# Run linter (if installed)
golangci-lint run

# Check for race conditions
go test -race ./...
```

### Testing Checklist

Before submitting a PR, verify:

- [ ] Code builds without errors
- [ ] All formatting and linting passes
- [ ] Manual testing completed
- [ ] Documentation updated
- [ ] No unnecessary debug statements or commented code
- [ ] Error handling is appropriate
- [ ] Resource cleanup (if applicable)

## Submitting Changes

### 1. Push to Your Fork

```bash
git push origin feature/your-feature-name
```

### 2. Create a Pull Request

1. Go to the [kube-mcp repository](https://github.com/pdrebes/kube-mcp)
2. Click "New Pull Request"
3. Select your fork and branch
4. Fill out the PR template with:
   - Clear description of changes
   - Motivation and context
   - Testing performed
   - Screenshots (if UI-related)
   - Related issues

### 3. PR Review Process

- Maintainers will review your PR
- Address any feedback or requested changes
- Once approved, your PR will be merged

### PR Guidelines

- **Keep PRs small**: Easier to review and merge
- **One feature per PR**: Don't mix multiple features
- **Update docs**: Include documentation changes
- **Pass CI checks**: Ensure all automated checks pass
- **Be responsive**: Address review feedback promptly

## Code Style

### Go Style Guide

Follow standard Go conventions:

```go
// Good: Clear, concise function names
func GetPodLogs(ctx context.Context, namespace, podName string) (*LogOutput, error)

// Bad: Unclear abbreviations
func GetPL(c context.Context, ns, pn string) (*LO, error)

// Good: Proper error handling
result, err := client.GetLogs(ctx, namespace, podName, opts)
if err != nil {
    return nil, fmt.Errorf("failed to get logs: %w", err)
}

// Bad: Ignoring errors
result, _ := client.GetLogs(ctx, namespace, podName, opts)

// Good: Clear comments for exported functions
// GetNode retrieves detailed information about a specific node
// including capacity, allocatable resources, conditions, and taints.
func (c *Client) GetNode(ctx context.Context, name string) (*NodeInfoDetailed, error)
```

### Documentation

- Add godoc comments for all exported types and functions
- Keep comments up-to-date with code changes
- Use examples in documentation when helpful
- Update README.md for user-facing changes

## Project Structure

Understanding the codebase:

```
kube-mcp/
├── cmd/kube-mcp/          # Main application entry point
├── internal/
│   ├── config/            # Configuration and authentication
│   │   ├── auth.go        # Auth auto-detection
│   │   └── config.go      # Server configuration
│   ├── k8s/               # Kubernetes client wrapper
│   │   ├── client.go      # Client initialization
│   │   ├── types.go       # Common types and GVR mappings
│   │   ├── helpers.go     # Helper functions
│   │   ├── resources.go   # Read operations
│   │   ├── management.go  # CRUD operations
│   │   ├── debugging.go   # Debug operations
│   │   └── cluster.go     # Cluster information
│   ├── mcp/               # MCP server and tools
│   │   ├── server.go      # MCP server initialization
│   │   ├── types.go       # MCP type definitions
│   │   ├── tools_resources.go    # Read tool handlers
│   │   ├── tools_management.go   # Management tool handlers
│   │   ├── tools_debugging.go    # Debug tool handlers
│   │   └── tools_cluster.go      # Cluster tool handlers
│   └── util/              # Utilities
│       ├── errors.go      # Error handling
│       └── validation.go  # Input validation
├── deployments/           # Deployment artifacts
│   ├── docker/            # Dockerfile
│   └── kubernetes/        # K8s manifests
└── examples/              # Documentation and examples
```

### Adding New Features

#### Adding a New MCP Tool

1. **Define types** in `internal/mcp/types.go`:
   ```go
   type NewToolInput struct {
       Context   string `json:"context,omitempty"`
       Parameter string `json:"parameter"`
   }
   ```

2. **Implement K8s operation** in appropriate file:
   ```go
   func (c *Client) NewOperation(ctx context.Context, ...) (*Result, error) {
       // Implementation
   }
   ```

3. **Create tool handler** in appropriate `tools_*.go`:
   ```go
   func (s *Server) handleNewTool(ctx context.Context, req *mcp.CallToolRequest, input NewToolInput) (*mcp.CallToolResult, any, error) {
       // Handler implementation
   }
   ```

4. **Register tool** in `internal/mcp/server.go`:
   ```go
   mcp.AddTool(s.server, &mcp.Tool{
       Name:        "k8s_new_tool",
       Description: "Description of the new tool",
   }, s.handleNewTool)
   ```

5. **Update documentation**:
   - Add to `examples/local-usage.md`
   - Update tool count in README.md
   - Add entry to CHANGELOG.md

## Questions?

- Open an issue for general questions
- Check existing issues and pull requests
- Review the documentation in the `examples/` directory

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing to kube-mcp! 🎉

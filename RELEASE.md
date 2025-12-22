# Release Process

This document describes the release process for kube-mcp.

## Version 1.0.0 - Initial Production Release

### Release Date
December 22, 2025

### Release Highlights

kube-mcp v1.0.0 is the initial production release, providing comprehensive Kubernetes management through the Model Context Protocol (MCP).

**Key Features:**
- 17 MCP tools covering all major Kubernetes operations
- Support for both local (kubeconfig) and in-cluster deployment
- Multi-cluster management via context switching
- Production-ready Docker images and Kubernetes manifests
- RBAC with reader and admin roles
- Comprehensive security hardening

### What's Included

#### Core Functionality
- **Resource Operations**: Get, list, and describe Kubernetes resources
- **Management Operations**: Create, update, delete, apply, and scale resources
- **Debugging Operations**: Retrieve logs, execute commands, monitor events
- **Cluster Information**: Node details, namespaces, contexts, API resources

#### Deployment
- Multi-stage Docker build with distroless base
- Kubernetes manifests for cluster deployment
- RBAC configurations (reader and admin roles)
- Kustomize support for flexible deployments

#### Security
- Non-root container execution (UID 65532)
- Read-only root filesystem
- No privilege escalation
- Dropped capabilities
- Comprehensive input validation

#### Documentation
- [Local Usage Guide](examples/local-usage.md)
- [Cluster Deployment Guide](examples/cluster-deployment.md)
- [Contributing Guide](CONTRIBUTING.md)
- [Changelog](CHANGELOG.md)

### Installation

#### From Source
```bash
git clone https://github.com/pdrebes/kube-mcp.git
cd kube-mcp
go build -o bin/kube-mcp ./cmd/kube-mcp
```

#### Docker Image
```bash
docker pull ghcr.io/pdrebes/kube-mcp:v1.0.0
```

#### Kubernetes Deployment
```bash
kubectl apply -k deployments/kubernetes/
```

### Compatibility

- **Go**: 1.22 or later
- **Kubernetes**: v1.24 or later
- **MCP SDK**: v1.1.0
- **Client-go**: v0.29.0

### Known Limitations

- E2E test suite not yet implemented
- Metrics endpoint not available
- No Helm chart (coming in future release)
- Watch/stream support for resources planned for future release

### Upgrade Notes

This is the initial release. No upgrade path from previous versions.

### Breaking Changes

N/A - Initial release

### Migration Guide

N/A - Initial release

## Release Checklist

For maintainers preparing a release:

### Pre-Release

- [ ] All tests passing
- [ ] Documentation updated
- [ ] CHANGELOG.md updated with release notes
- [ ] Version number updated in relevant files
- [ ] Security scan completed (Trivy)
- [ ] All CI workflows passing
- [ ] Docker images built and tested
- [ ] Kubernetes manifests validated

### Release

- [ ] Create release branch: `git checkout -b release/v1.0.0`
- [ ] Update version in files
- [ ] Create and push git tag: `git tag -a v1.0.0 -m "Release v1.0.0"`
- [ ] Push tag: `git push origin v1.0.0`
- [ ] GitHub Actions will automatically:
  - Build binaries for all platforms
  - Build and push Docker images
  - Create GitHub release with artifacts

### Post-Release

- [ ] Verify GitHub release created
- [ ] Verify Docker images published to ghcr.io
- [ ] Test installation from release artifacts
- [ ] Announce release (if applicable)
- [ ] Update documentation sites (if applicable)
- [ ] Merge release branch to main

## Version Numbering

kube-mcp follows [Semantic Versioning](https://semver.org/):

- **MAJOR** version for incompatible API changes
- **MINOR** version for backwards-compatible functionality
- **PATCH** version for backwards-compatible bug fixes

### Version Format

`vMAJOR.MINOR.PATCH` (e.g., v1.0.0)

### Pre-release Versions

- Alpha: `v1.1.0-alpha.1`
- Beta: `v1.1.0-beta.1`
- Release Candidate: `v1.1.0-rc.1`

## Release Artifacts

Each release includes:

1. **Source Code**
   - GitHub release tarball and zip

2. **Binaries**
   - Linux (amd64, arm64)
   - macOS (amd64, arm64)
   - Windows (amd64)

3. **Docker Images**
   - Multi-architecture support (amd64, arm64)
   - Published to ghcr.io/pdrebes/kube-mcp
   - Tags: `vX.Y.Z`, `vX.Y`, `vX`, `latest`

4. **Kubernetes Manifests**
   - Included in source code
   - Deployment, RBAC, ConfigMap

## Release Timeline

### v1.0.0 (Current)
- Initial production release
- All core features implemented
- Production-ready deployment

### Future Releases (Planned)

#### v1.1.0 (Q1 2026)
- E2E testing suite
- Prometheus metrics endpoint
- Performance optimizations
- Additional resource type support

#### v1.2.0 (Q2 2026)
- Helm chart
- Watch/stream support for resources
- Enhanced error messages
- Additional output formats

#### v2.0.0 (Future)
- Potential breaking changes for major improvements
- Extended custom resource support
- Advanced filtering and querying

## Support Policy

### Supported Versions

| Version | Supported | End of Life |
|---------|-----------|-------------|
| 1.0.x   | ✅        | TBD         |

### Security Updates

Security vulnerabilities will be addressed in:
- Latest minor version
- Previous minor version (for 6 months)

### Bug Fixes

Bug fixes will be released as patch versions for:
- Latest minor version
- Critical bugs may be backported to previous minor version

## Questions?

For questions about releases:
- Open an issue on GitHub
- Check the [CHANGELOG](CHANGELOG.md)
- Review [documentation](examples/)

---

**Release Manager**: pdrebes
**Last Updated**: 2025-12-22

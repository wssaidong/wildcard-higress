# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- ConfigMap Controller for domain management
- Automatic Ingress creation based on ConfigMap configuration
- Finalizer mechanism for proper resource cleanup
- Automatic Service discovery with `higress/type: instance` annotation
- Support for `higress.io/destination` annotation in Ingress

### Changed
- Enhanced README with comprehensive documentation
- Improved RBAC permissions for ConfigMap operations

### Fixed
- Service discovery in multi-namespace scenarios

## [0.2.0] - 2026-01-11

### Added
- ConfigMap Controller implementation
- Domain-based Ingress management
- Automatic binding to instance Services
- Finalizer support for ConfigMap deletion
- Enhanced documentation and examples

### Changed
- Updated RBAC roles to support ConfigMap operations
- Improved error handling and logging

### Security
- Added proper RBAC permissions for ConfigMap and Ingress resources

## [0.1.0] - 2026-01-10

### Added
- Initial release
- Service Controller for Higress instance monitoring
- Automatic Service and Pod information logging
- Support for `higress/type: instance` annotation
- Helm Chart for easy deployment
- Kustomize configuration support
- Comprehensive Makefile for common operations
- Docker support with multi-stage builds

### Documentation
- Initial README with quick start guide
- PRD documentation
- Deployment examples

### Infrastructure
- GitHub Actions CI/CD workflows (planned)
- Unit tests for controllers
- Docker image build and push support

## [0.0.1] - 2026-01-09

### Added
- Project initialization
- Basic project structure
- Go module setup
- Kubebuilder scaffolding

---

## Release Notes

### Version 0.2.0

This release introduces the ConfigMap Controller, which enables automatic domain-based Ingress management. Key features include:

- **Automatic Ingress Creation**: Create Ingress resources automatically based on ConfigMap configuration
- **Service Discovery**: Automatically discover and bind to Services with `higress/type: instance` annotation
- **Resource Cleanup**: Proper cleanup of Ingress resources when ConfigMap is deleted using Finalizer mechanism
- **Enhanced RBAC**: Updated permissions to support ConfigMap and Ingress operations

### Version 0.1.0

Initial release of Wildcard Higress Controller with Service monitoring capabilities:

- **Service Monitoring**: Monitor Kubernetes Services with `higress/type: instance` annotation
- **Pod Information**: Automatically log associated Pod information
- **Easy Deployment**: Support for both Helm and Kustomize deployment methods
- **Production Ready**: Includes health checks, metrics, and leader election support

---

## Upgrade Guide

### Upgrading from 0.1.0 to 0.2.0

1. Update the Helm chart or Kustomize configuration
2. Apply the new RBAC permissions:
   ```bash
   kubectl apply -f config/rbac/
   ```
3. Restart the controller:
   ```bash
   kubectl rollout restart deployment/wildcard-higress-controller -n higress-manager
   ```

### Breaking Changes

None in this release.

---

## Links

- [GitHub Repository](https://github.com/yourusername/wildcard-higress)
- [Issue Tracker](https://github.com/yourusername/wildcard-higress/issues)
- [Documentation](https://github.com/yourusername/wildcard-higress/tree/main/docs)

[Unreleased]: https://github.com/yourusername/wildcard-higress/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/yourusername/wildcard-higress/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/yourusername/wildcard-higress/compare/v0.0.1...v0.1.0
[0.0.1]: https://github.com/yourusername/wildcard-higress/releases/tag/v0.0.1


# Kubernetes (Future)

This directory will hold Kubernetes manifests for multi-server orchestration once HOSTD moves beyond the single-server Docker Compose setup.

Planned contents:

- Namespace and RBAC definitions
- Control Plane Deployment and Service
- Dashboard Deployment and Service
- PostgreSQL and Redis StatefulSets or managed service configuration
- Ingress and cert-manager configuration for TLS
- HorizontalPodAutoscaler definitions for the Control Plane

This is not used during the single-server phase of development.

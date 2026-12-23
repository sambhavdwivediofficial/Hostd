# Environment Variables

This document explains every variable used in `.env.example`.

## General

| Variable | Description |
|---|---|
| NODE_ENV | Runtime mode for the Next.js dashboard (development or production) |
| GO_ENV | Runtime mode for the Go services (development or production) |

## PostgreSQL

| Variable | Description |
|---|---|
| POSTGRES_HOST | Hostname of the PostgreSQL server |
| POSTGRES_PORT | Port PostgreSQL listens on |
| POSTGRES_USER | Database user |
| POSTGRES_PASSWORD | Database password |
| POSTGRES_DB | Database name |
| DATABASE_URL | Full connection string used by the Go services |

## Redis

| Variable | Description |
|---|---|
| REDIS_HOST | Hostname of the Redis server |
| REDIS_PORT | Port Redis listens on |
| REDIS_PASSWORD | Redis password |
| REDIS_URL | Full connection string used by the Go services |

## Authentication

| Variable | Description |
|---|---|
| JWT_SECRET | Secret used to sign dashboard authentication tokens |
| JWT_EXPIRY | How long an issued token stays valid |

## Control Plane

| Variable | Description |
|---|---|
| CONTROL_PLANE_HOST | Address the Control Plane binds to |
| CONTROL_PLANE_PORT | Port the Control Plane listens on |

## Agent

| Variable | Description |
|---|---|
| AGENT_SHARED_SECRET | Shared secret used by an Agent to authenticate with the Control Plane |
| AGENT_GRPC_PORT | Port the Control Plane uses for gRPC communication with Agents |

## GitHub

| Variable | Description |
|---|---|
| GITHUB_OAUTH_CLIENT_ID | OAuth client ID for GitHub login and repository access |
| GITHUB_OAUTH_CLIENT_SECRET | OAuth client secret for GitHub |
| GITHUB_WEBHOOK_SECRET | Secret used to verify GitHub webhook payloads |

## Caddy

| Variable | Description |
|---|---|
| CADDY_ADMIN_API | Address of Caddy's admin API, used by the Control Plane to add domains dynamically |
| CADDY_ACME_EMAIL | Email used for Let's Encrypt certificate registration |

## Object Storage

| Variable | Description |
|---|---|
| S3_ENDPOINT | Endpoint of the S3-compatible storage provider |
| S3_REGION | Region of the storage bucket |
| S3_ACCESS_KEY | Access key for the storage provider |
| S3_SECRET_KEY | Secret key for the storage provider |
| S3_BUCKET | Bucket used for backups and file storage |

## Email

| Variable | Description |
|---|---|
| SMTP_HOST | SMTP server hostname used for sending notifications |
| SMTP_PORT | SMTP server port |
| SMTP_USER | SMTP account username |
| SMTP_PASSWORD | SMTP account password |

## Dashboard

| Variable | Description |
|---|---|
| NEXT_PUBLIC_API_BASE_URL | Base URL the dashboard uses to call the Control Plane API |
| NEXT_PUBLIC_WS_URL | WebSocket URL the dashboard uses for real-time updates |

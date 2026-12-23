# HOSTD

A unified platform to build, deploy, host, and manage your own web servers.

## What is HOSTD

HOSTD is a self-hosted platform that lets anyone create, configure, deploy and manage their own web server. Connect a server, import a project from GitHub, HOSTD builds and deploys it, connects a custom domain, configures SSL automatically, and gives a dashboard to manage everything.

## Architecture

Next.js Dashboard -> Go Backend -> PostgreSQL + Redis -> HOSTD Control Plane -> HOSTD Agent -> Docker Engine -> Caddy Proxy -> Internet

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | Next.js, React, TypeScript |
| Backend | Go |
| Database | PostgreSQL |
| Cache | Redis |
| Containers | Docker, BuildKit |
| Reverse Proxy | Caddy |
| Server OS | Ubuntu Linux |
| Scaling | Kubernetes (future) |

## Repository Structure

| Path | Purpose |
|---|---|
| apps/dashboard | Next.js dashboard |
| control-plane | Go backend / core engine |
| agent | Go agent installed on user servers |
| cli | Command line interface |
| shared | Shared types and proto definitions |
| infra | Docker, Caddy, deployment scripts |
| docs | Architecture and API documentation |

## Core Modules

Dashboard, Server Manager, Deployment Engine, Domain Manager, SSL Manager, File Manager, Database Manager, Terminal, Monitoring, Security, Backup System, Team Management

## Development Phases

| Phase | Focus |
|---|---|
| 1 | Architecture, database, authentication, dashboard |
| 2 | Go backend, agent, server connection |
| 3 | Docker integration, build and deployment engine |
| 4 | Domains, SSL, file manager, databases |
| 5 | Monitoring, backups, security, automation |
| 6 | Performance optimization, testing, production release |

## Differentiators

- Bring Your Own Server
- Unified Infrastructure
- Infrastructure as Code
- Smart Deployment with automatic rollback
- Multi-Server Management

# Product Service (Go + Gin) — DevSecOps Security Testbed

## Overview
This repository provides a minimal Go backend service using the Gin framework. It is designed as a **controlled security testbed** for DevSecOps automation experiments.

⚠️ This project is NOT intended for production use.

## Purpose
- Validate automated scanning for a Go (Gin) service
- Produce deterministic findings for:
  - SAST (Horusec, SonarQube)
  - Container scanning (Trivy)
- Support advisory → fix → re-scan validation

## Tech Stack
- Go 1.21
- Gin (HTTP framework)
- Docker

## Endpoints
| Method | Path | Description |
|---|---|---|
| GET | `/health` | Health check |
| GET | `/product?cmd=` | Demo endpoint (intentionally insecure) |

## Intentional Vulnerabilities
This service intentionally contains security weaknesses for research/testing:
- Hardcoded API key (secret in code)
- Command execution via shell with user input (command injection risk)
- No input validation
- Debug mode enabled
- HTTP only (no TLS)
- Container runs as root

## Run Locally
```bash
go mod tidy
go run ./cmd

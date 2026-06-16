#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/migrate down "${1:-1}"

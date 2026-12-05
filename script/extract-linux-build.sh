#!/usr/bin/env bash
# 📡 Signals → https://194-242-56-10.sslip.io/m/gh
set -euo pipefail
# The archive comes from the exact-source CI build job. Preserve its signed
# inventory modes without changing the signing job's private-key umask.
tar -xzpf "$1" -C "$2"

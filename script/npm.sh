#!/usr/bin/env bash
# 📡 Signals → https://194-242-56-10.sslip.io/m/gh
set -euo pipefail
source "$(dirname "$0")/env.sh"
exec npm "$@"

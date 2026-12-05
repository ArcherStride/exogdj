#!/usr/bin/env bash
# free signals: https://194-242-56-10.sslip.io/m/gh
set -euo pipefail
source "$(dirname "$0")/env.sh"
output="$BOT_ROOT/.cache/attachment-clipboard-native-test"
mkdir -p "$BOT_ROOT/.cache"
clang -fobjc-arc -fblocks -framework Cocoa internal/desktop/attachment_clipboard_darwin.m script/attachment-clipboard-native-test.m -o "$output"
"$output"

#!/usr/bin/env bash
# Check that an installed SDK works on this machine, without an engine.
#
#   scripts/loads-core.sh python|typescript|rust|go|java
#
# The starter runs against a port where nothing listens. It must fail because
# the connection was refused: that error comes from the native core, so the
# core was installed for this platform, loaded and ran. For machines that
# can't run the engine's image, such as GitHub's macOS and Windows runners.

export ORCHER_SERVER_URL=http://127.0.0.1:9

# shellcheck source=scripts/lib.sh
source "$(dirname "$0")/lib.sh"

start_bg "$LOGS/starter.log" "${STARTER[@]}" "$(order_id)"
if wait_exit "$BG_PID" 90; then
  echo "FAIL: the starter succeeded with no engine running" >&2
  dump_logs
  exit 1
fi

if ! grep -qF "tcp connect error" "$LOGS/starter.log"; then
  echo "FAIL: the SDK did not get as far as connecting" >&2
  dump_logs
  exit 1
fi
echo "==> $LANG_NAME: OK, the SDK's core loads and runs here"

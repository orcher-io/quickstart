#!/usr/bin/env bash
# Install and build one language's example with an exact SDK version, instead
# of the range its manifest names.
#
#   scripts/install.sh python|typescript|rust|go|java 0.7.0
#
# It changes the manifest, so run it on a checkout you can throw away.

set -euo pipefail

LANG_NAME="${1:?usage: $0 <language> <version>}"
VERSION="${2:?usage: $0 <language> <version>}"
cd "$(dirname "$0")/../$LANG_NAME"

case "$LANG_NAME" in
  python)
    echo "orcher-sdk==$VERSION" >requirements.txt
    python3 -m venv .venv
    # A wheel, never a build from source: users of these platforms get one.
    .venv/bin/pip install --only-binary orcher-sdk -r requirements.txt
    ;;
  typescript)
    npm install --save-exact "@orcher/sdk@$VERSION"
    npm run build
    ;;
  rust)
    cargo add "orcher-sdk@=$VERSION"
    cargo build --bins
    ;;
  go)
    go get "github.com/orcher-io/sdk-go@v$VERSION"
    go mod tidy
    mkdir -p bin
    go build -o bin/ ./...
    ;;
  java)
    mvn -B -ntp -Dorcher.version="$VERSION" package
    ;;
  *)
    echo "usage: $0 python|typescript|rust|go|java <version>" >&2
    exit 2
    ;;
esac

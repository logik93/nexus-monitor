#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
flavor=Public
if [[ "${1:-}" = --sony ]]; then flavor=Sony; fi
out=out/$flavor
mkdir -p "$out/Linux"
python scripts/desktopfont.py "$@"
export CGO_ENABLED=0 GOARCH=amd64 GOFLAGS=-buildvcs=false
(cd agent; go test ./...; GOOS=windows go vet .; GOOS=windows go build -trimpath -ldflags="-s -w -H windowsgui" -o "../$out/Nexus-6.1.0.exe" .; GOOS=linux go build -trimpath -ldflags="-s -w" -o "../$out/Linux/nexus" .)
cp scripts/linux/{install.sh,update-agent.sh,change-ip.sh,guest-snapshot.py} "$out/Linux/"
cp START.md lib/TFT_eSPI/license.txt licenses/DejaVu-LICENSE.txt "$out/"
cp agent/vendor/golang.org/x/sys/LICENSE "$out/Go-LICENSE.txt"
cp agent/vendor/golang.org/x/crypto/LICENSE "$out/Go-crypto-LICENSE.txt"
cp agent/vendor/github.com/go-ole/go-ole/LICENSE "$out/go-ole-LICENSE.txt"
cp agent/vendor/github.com/yusufpapurcu/wmi/LICENSE "$out/yusufpapurcu-LICENSE.txt"
if [[ "${SKIP_ESP:-0}" != 1 ]]; then
 bash scripts/build-core3.sh "$@"
 (cd "$out";sha256sum *.bin *.exe Linux/* > SHA256SUMS.txt)
fi

#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
flavor=Public
if [[ "${1:-}" = --sony ]]; then flavor=Sony; fi
out="out/$flavor"
mkdir -p "$out"
python desktopfont.py "$@"
export CGO_ENABLED=0 GOARCH=amd64 GOFLAGS=-buildvcs=false
(cd agent; go test ./...; GOOS=linux go build -ldflags="-s -w" -o "../$out"/nexus .; GOOS=windows go build -ldflags="-s -w -H windowsgui" -o ../setup/nexus.exe .)
cp setup/nexus.exe $out/Nexus-5.4.0.exe
(cd setup; if [ ! -e vendor ]; then ln -s ../agent/vendor vendor; fi; GOOS=windows go build -ldflags="-s -w" -o "../$out"/Nexus-USB.exe .)
python font.py "$@"
export PLATFORMIO_SETTING_ENABLE_TELEMETRY=false
python -m platformio run -j 4
app=.pio/build/esp32dev
path="$out/Nexus-5.4.0-$flavor"
cp "$app/firmware.bin" "$path-OTA-0x10000.bin"
core="${PLATFORMIO_CORE_DIR:-$HOME/.platformio}"
python -m esptool --chip esp32 merge_bin -o "$path-FULL-0x0.bin" 0x1000 "$app/bootloader.bin" 0x8000 "$app/partitions.bin" 0xe000 "$core/packages/framework-arduinoespressif32/tools/partitions/boot_app0.bin" 0x10000 "$app/firmware.bin"
python -m esptool --chip esp32 image_info "$app/firmware.bin"
cp install.sh change-ip.sh guest-snapshot.py install.ps1 START.md lib/TFT_eSPI/license.txt "$out"/
cp agent/vendor/golang.org/x/sys/LICENSE "$out"/Go-LICENSE.txt
cp downloads/DejaVu-LICENSE.txt "$out"/
if [[ "$flavor" = Sony ]]; then sed -i 's/-Public-/-Sony-/g' "$out/START.md"; fi
(cd "$out"; sha256sum *.bin *.exe nexus > SHA256SUMS.txt)

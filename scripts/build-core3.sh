#!/bin/bash
# Requires arduino-cli with esp32:esp32@3.3.13 installed. Generate glyphs first.
set -euo pipefail
cd "$(dirname "$0")/.."
flavor=Public
if [[ "${1:-}" = --sony ]]; then flavor=Sony; fi
python scripts/font.py "$@"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/Nexus" "out/$flavor"
cp src/*.h src/main.cpp "$work/Nexus/"
touch "$work/Nexus/Nexus.ino"
flags="$(sed -n 's/^    -D /-D/p' platformio.ini | tr '\n' ' ') -include soc/gpio_struct.h"
arduino-cli compile -b esp32:esp32:esp32:FlashFreq=40,FlashMode=dio --build-property "compiler.cpp.extra_flags=$flags" --libraries "$PWD/lib" --build-path "$work/out" "$work/Nexus"
test "$(stat -c %s "$work/out/Nexus.ino.bin")" -le 1310720
cp "$work/out/Nexus.ino.bin" "out/$flavor/Nexus-6.1.0-$flavor-OTA.bin"
cp "$work/out/Nexus.ino.merged.bin" "out/$flavor/Nexus-6.1.0-$flavor-FULL-0x0.bin"

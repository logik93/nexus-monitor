#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
dir=/opt/nexus
unit=nexus-monitor.service
[[ $EUID = 0 && -s nexus && -x $dir/nexus && -s $dir/nexus.conf && -f /etc/systemd/system/$unit ]] || {
  echo 'Uruchom jako root na hoście z zainstalowaną usługą NEXUS.' >&2
  exit 1
}
if cmp -s nexus "$dir/nexus"; then systemctl is-active "$unit"; exit; fi
stage=$(mktemp "$dir/.update.XXXXXXXX")
trap 'rm -f "$stage"' EXIT
install -m755 nexus "$stage"
backup=$(mktemp "$dir/nexus.backup.XXXXXXXX")
cp -p "$dir/nexus" "$backup"
echo "Kopia poprzedniej wersji: $backup"
mv -f "$stage" "$dir/nexus"
if systemctl restart "$unit" && sleep 3 && systemctl is-active --quiet "$unit"; then
  echo 'Usługa działa. Sprawdź odbiór danych na ESP32.'
else
  cp -p "$backup" "$stage"
  mv -f "$stage" "$dir/nexus"
  echo 'Błąd uruchomienia. Przywrócono poprzedni plik.' >&2
  systemctl restart "$unit"
  exit 1
fi

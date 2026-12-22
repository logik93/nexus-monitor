#!/bin/bash
set -euo pipefail
[[ $EUID = 0 ]] || exit 1
cfg=/opt/nexus/nexus.conf
read -r old key role < "$cfg"
[[ $role = vm || $role = pve ]] || exit 2
read -rp "IPv4 ESP32 ($old): " ip
python3 - "$ip" <<'PY'
import ipaddress,sys
ip=ipaddress.IPv4Address(sys.argv[1])
assert any(ip in ipaddress.ip_network(n) for n in ('10.0.0.0/8','192.168.0.0/16','172.16.0.0/12'))
PY
umask 077
printf '%s %s %s\n' "$ip" "$key" "$role" >"$cfg.new"
mv "$cfg.new" "$cfg"
systemctl restart nexus-monitor
systemctl is-active nexus-monitor

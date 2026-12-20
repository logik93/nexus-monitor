#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
role=${1:-pve}
[[ $EUID = 0 && ( $role = pve || $role = vm ) ]] || exit 1
read -rp 'IPv4 ESP32: ' ip
read -rsp 'Klucz agentów: ' key
echo
[[ $ip =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ && $key =~ ^[a-fA-F0-9]{32}$ ]] || exit 2
install -d -m755 /opt/nexus
install -m755 nexus /opt/nexus/nexus
umask 077
printf '%s %s %s\n' "$ip" "$key" "$role" >/opt/nexus/nexus.conf
cat >/etc/systemd/system/nexus-monitor.service <<'UNIT'
[Unit]
Description=Nexus ESP32 metrics
After=network.target
[Service]
DynamicUser=yes
LoadCredential=nexus.conf:/opt/nexus/nexus.conf
ExecStart=/opt/nexus/nexus
Restart=always
RestartSec=5
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
[Install]
WantedBy=multi-user.target
UNIT
chmod 644 /etc/systemd/system/nexus-monitor.service
systemctl daemon-reload
systemctl enable nexus-monitor
systemctl restart nexus-monitor
systemctl is-active nexus-monitor
if [[ $role = pve ]]; then
install -m755 guest-snapshot.py /opt/nexus/guest-snapshot.py
cat >/etc/systemd/system/nexus-guests.service <<'UNIT'
[Unit]
Description=Nexus guest status snapshot
[Service]
Type=oneshot
RuntimeDirectory=nexus-guests
RuntimeDirectoryPreserve=yes
TimeoutStartSec=25
ExecStart=/usr/bin/python3 -I /opt/nexus/guest-snapshot.py
UNIT
cat >/etc/systemd/system/nexus-guests.timer <<'UNIT'
[Unit]
Description=Read Proxmox VM and LXC states
[Timer]
OnActiveSec=1s
OnUnitInactiveSec=15s
AccuracySec=1s
[Install]
WantedBy=timers.target
UNIT
chmod 644 /etc/systemd/system/nexus-guests.{service,timer}
systemctl daemon-reload
systemctl enable --now nexus-guests.timer
fi

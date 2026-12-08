#!/bin/bash
set -euo pipefail
[[ $EUID == 0 ]] || { echo "Run as root"; exit 1; }
[[ $# == 1 ]] || { echo "Usage: bash install.sh /path/to/verified-binary"; exit 1; }
base=$(cd -- "$(dirname -- "$0")" && pwd)
getent group se109p-exporter >/dev/null || groupadd --system se109p-exporter
id se109p-exporter >/dev/null 2>&1 || useradd --system --gid se109p-exporter --no-create-home --shell /usr/sbin/nologin se109p-exporter
install -d -m 0750 -o root -g se109p-exporter /etc/se109p-pro-exporter
if [[ ! -e /etc/se109p-pro-exporter/config.json ]]; then
 install -m 0640 -o root -g se109p-exporter "$base/config.example.json" /etc/se109p-pro-exporter/config.json
fi
install -m 0755 "$1" /usr/local/bin/se109p-pro-exporter.new
mv -f /usr/local/bin/se109p-pro-exporter.new /usr/local/bin/se109p-pro-exporter
install -m 0644 "$base/se109p-pro-exporter.service" /etc/systemd/system/se109p-pro-exporter.service
systemctl daemon-reload
echo "Configure /etc/se109p-pro-exporter/config.json and password (root:se109p-exporter 0640), then systemctl enable --now se109p-pro-exporter. For upgrades, systemctl restart se109p-pro-exporter."

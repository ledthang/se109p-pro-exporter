#!/bin/bash
set -euo pipefail
[[ $EUID == 0 ]] || { echo "Run as root"; exit 1; }
systemctl disable --now se109p-pro-exporter.service || true
rm -f /etc/systemd/system/se109p-pro-exporter.service /usr/local/bin/se109p-pro-exporter
systemctl daemon-reload
echo "Config, credentials and service account retained intentionally."

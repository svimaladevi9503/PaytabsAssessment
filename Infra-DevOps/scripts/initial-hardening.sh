#!/usr/bin/env bash
# Run from the repository root: sudo bash Infra-DevOps/scripts/initial-hardening.sh
# Review before running. This does NOT disable SSH password login; prove key login first.
set -euo pipefail
if [[ "$EUID" -ne 0 ]]; then echo "Run with sudo." >&2; exit 1; fi
if ! id adminuser >/dev/null 2>&1; then echo "adminuser was not found; create it first." >&2; exit 1; fi

export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y ufw openssh-server rsyslog libpam-pwquality
usermod -aG sudo adminuser

if ! id appuser >/dev/null 2>&1; then
  adduser --disabled-password --gecos "" appuser
  echo "Set an appuser password:"
  passwd appuser
fi

policy=/etc/security/pwquality.conf
marker="# PAYTABS-ASSESSMENT-PASSWORD-POLICY"
if ! grep -qF "$marker" "$policy" 2>/dev/null; then
  {
    echo
    echo "$marker"
    echo "minlen = 12"
    echo "minclass = 3"
    echo "maxrepeat = 3"
    echo "dictcheck = 1"
  } >> "$policy"
fi
chage -m 1 -M 90 -W 14 adminuser
chage -m 1 -M 90 -W 14 appuser

ufw default deny incoming
ufw default allow outgoing
ufw allow 22/tcp comment 'SSH'
ufw allow 80/tcp comment 'HTTP'
ufw allow 443/tcp comment 'HTTPS'
ufw --force enable
systemctl enable --now ssh
systemctl enable --now rsyslog

echo "Initial hardening applied."
echo "Verify: id adminuser; id appuser; sudo -l -U adminuser; ufw status verbose"
echo "IMPORTANT: Test SSH key login in a second session before disabling password authentication."

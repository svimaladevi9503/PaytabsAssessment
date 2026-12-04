#!/usr/bin/env bash
# Publishes active/inactive metrics for nginx, ssh and rsyslog for Node Exporter.
set -euo pipefail
out_dir="${TEXTFILE_DIRECTORY:-/var/lib/node_exporter/textfile_collector}"
out_file="$out_dir/paytabs_services.prom"
mkdir -p "$out_dir"
tmp=$(mktemp "$out_dir/.paytabs_services.XXXXXX")
trap 'rm -f "$tmp"' EXIT
{
  echo '# HELP paytabs_systemd_service_active Whether a required systemd service is active (1) or not (0).'
  echo '# TYPE paytabs_systemd_service_active gauge'
  for service in nginx ssh rsyslog; do
    if systemctl is-active --quiet "$service"; then state=1; else state=0; fi
    printf 'paytabs_systemd_service_active{service="%s"} %s\n' "$service" "$state"
  done
} > "$tmp"
chmod 0644 "$tmp"
mv -f "$tmp" "$out_file"
trap - EXIT

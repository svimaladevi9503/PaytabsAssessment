#!/usr/bin/env bash
# PayTabs Infra/DevOps assessment: seven-item server health report.
set -uo pipefail

cpu_snapshot() {
  awk '/^cpu / {
    total=0; idle=$5+$6
    for (i=2; i<=NF; i++) total += $i
    printf "%.0f %.0f\n", total, idle
    exit
  }' /proc/stat
}

echo
echo "========================================"
echo "         SERVER HEALTH REPORT"
echo "========================================"
printf "Hostname       : %s\n" "$(hostname 2>/dev/null || echo Unavailable)"
printf "Uptime         : %s\n" "$(uptime -p 2>/dev/null || uptime 2>/dev/null || echo Unavailable)"

read -r total1 idle1 < <(cpu_snapshot)
sleep 1
read -r total2 idle2 < <(cpu_snapshot)
dt=$((total2-total1)); di=$((idle2-idle1))
if (( dt > 0 )); then
  cpu=$(awk -v t="$dt" -v i="$di" 'BEGIN { printf "%.1f%%", (t-i)*100/t }')
else
  cpu="N/A"
fi
printf "CPU Usage      : %s\n" "$cpu"

memory=$(free -m 2>/dev/null | awk '/^Mem:/ { if ($2>0) printf "%.1f%% (%d MiB / %d MiB)", $3*100/$2, $3, $2; else print "N/A" }')
printf "Memory Usage   : %s\n" "${memory:-Unavailable}"

disk=$(df -hP / 2>/dev/null | awk 'NR==2 { printf "%s used (%s of %s)", $5, $3, $2 }')
printf "Disk Usage     : %s\n" "${disk:-Unavailable}"

echo
echo "----------------------------------------"
echo "TOP 5 MEMORY-CONSUMING PROCESSES"
echo "----------------------------------------"
ps -eo pid,comm,%mem,%cpu --sort=-%mem 2>/dev/null | head -n 6 || true

echo
echo "----------------------------------------"
echo "SERVICE STATUS"
echo "----------------------------------------"
if ! command -v systemctl >/dev/null 2>&1; then
  echo "Nginx Status   : systemctl unavailable"
elif ! systemctl show nginx.service -p LoadState --value 2>/dev/null | grep -q '^loaded$'; then
  echo "Nginx Status   : Not installed"
else
  state=$(systemctl is-active nginx 2>/dev/null || true)
  case "$state" in
    active) echo "Nginx Status   : Running" ;;
    inactive) echo "Nginx Status   : Stopped" ;;
    *) printf "Nginx Status   : %s\n" "${state:-Unknown}" ;;
  esac
fi
echo
echo "========================================"
echo "           HEALTH CHECK DONE"
echo "========================================"

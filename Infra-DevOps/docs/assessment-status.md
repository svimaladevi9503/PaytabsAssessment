# Assessment 3 (Infra & DevOps) — Status & Pending Checklist

**Current Status:** `PENDING IMPLEMENTATION` (no scripts, configuration files, terminal outputs, or screenshots exist on disk yet).

Per repository preparation rules, no infrastructure task is marked completed until actual execution evidence (scripts, sanitized configs, command outputs, and screenshots) is added to this directory.

## 1. Completed Tasks

- Repository folder structure created (`scripts/`, `configs/`, `screenshots/`, `docs/`, `README.md`).
- Planned AWS / Linux / Monitoring / Docker implementation design reviewed from local planning notes.

## 2. Pending Tasks (Action Required Before Submission)

| Area | Required Deliverable | Target Path | Status |
|---|---|---|---|
| Linux Server Setup & Hardening | Provision Ubuntu host, create `adminuser` & `appuser`, configure SSH key auth, password policy, sudo, disable root SSH login, capture validation outputs | `configs/`, `docs/`, `screenshots/` | `PENDING` |
| Firewall Configuration | Configure Security Group / UFW allowing only ports `22`, `80`, `443` and capture rule verification | `configs/`, `screenshots/` | `PENDING` |
| Nginx Hosting | Install Nginx, configure site/reverse proxy and custom hostname/IP, verify `curl http://localhost` & `curl http://<server-ip>`, capture access/error log samples | `configs/`, `screenshots/` | `PENDING` |
| Node Exporter & Service Monitoring | Install Node Exporter systemd service; monitor `nginx`, `ssh`, and `rsyslog` service states; capture metrics output | `configs/`, `screenshots/` | `PENDING` |
| Prometheus & Grafana (Bonus) | Configure Prometheus scrape job and Grafana dashboard (CPU, memory, disk, network, uptime) with private access | `configs/`, `screenshots/` | `PENDING` |
| Network & Service Troubleshooting | Execute and document simulated outage troubleshooting (`ping`, `traceroute`, `curl`, `ss -tulpn`, `systemctl`, `journalctl`) with Problem / Investigation / Root Cause / Resolution | `docs/`, `screenshots/` | `PENDING` |
| `healthcheck.sh` Automation | Write `scripts/healthcheck.sh` reporting hostname, uptime, CPU, memory, disk, top 5 memory processes, and Nginx status; test with `chmod +x` and capture output | `scripts/healthcheck.sh`, `screenshots/` | `PENDING` |
| Architecture Documentation | Document server/network architecture diagram and setup steps | `docs/` | `PENDING` |
| Docker Nginx Deployment | Run `docker run -d --name nginx -p 8080:80 nginx`, verify `docker ps`, `docker logs`, `curl http://localhost:8080`, and document image, container, port mapping, logs, and restart policy | `docs/`, `screenshots/` | `PENDING` |

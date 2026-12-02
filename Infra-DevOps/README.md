# Infrastructure & DevOps Assessment

> **Current Status: PENDING IMPLEMENTATION & EXECUTION EVIDENCE**  
> As of repository organisation, no Linux server provisioning logs, configuration files, `healthcheck.sh` script, Docker outputs, or screenshots exist on disk. This folder is prepared to receive sanitized configs, scripts, documentation, and execution screenshots once the infrastructure tasks are executed and verified. See [`docs/assessment-status.md`](./docs/assessment-status.md) for the full completed vs. pending breakdown.

## 1. Project Overview

Provision, secure, host, monitor, troubleshoot, automate, and containerize a Linux-hosted web application environment covering:
- Linux server setup and hardening (user management, SSH key auth, sudo, root login disabled, firewall rules)
- Nginx web server installation and static/reverse-proxy website hosting
- Host and service monitoring (Node Exporter; `nginx`, `ssh`, `rsyslog` service checks; Prometheus and Grafana dashboards as bonus items)
- Network and service troubleshooting exercise with root cause analysis
- `healthcheck.sh` automated server health report script
- Standalone Docker Nginx deployment

## 2. Assessment Objective

Demonstrate practical Linux administration, network security, web hosting, observability, incident troubleshooting, Bash scripting, and Docker container fundamentals, backed by reproducible configurations, command outputs, and screenshot evidence.

## 3. Target Technology Stack

- **Operating System:** Ubuntu Linux (e.g., AWS EC2 Ubuntu Server)
- **Access & Firewall:** OpenSSH (`sshd`), UFW / Cloud Security Group (ports `22`, `80`, `443`)
- **Web Server / Reverse Proxy:** Nginx
- **Monitoring:** Prometheus Node Exporter (`:9100` private), `systemctl` service checks (`nginx`, `ssh`, `rsyslog`), Prometheus & Grafana (bonus, private access only)
- **Automation:** Bash (`healthcheck.sh`)
- **Containerization:** Docker (`nginx` official image, host port `8080 -> 80`)

## 4. Project Structure

```text
Infra-DevOps/
├── configs/       # Sanitized Nginx, SSH/UFW, Node Exporter, Prometheus, Grafana configs (PENDING)
├── docs/
│   └── assessment-status.md
├── screenshots/   # Terminal outputs, Grafana, browser, and Docker validation captures (PENDING)
├── scripts/       # healthcheck.sh automation script (PENDING)
└── README.md
```

## 5. Prerequisites

- Access to an Ubuntu Linux server / VM or cloud instance (e.g., AWS EC2 with budget/billing alert configured)
- SSH client and key pair
- Docker Engine installed on the Linux host (for container deployment)
- Basic network utilities (`curl`, `ping`, `traceroute`, `ss`, `systemctl`, `journalctl`)

## 6. Installation Instructions *(Pending Execution)*

Once an Ubuntu host is provisioned, the required software components to install and document are:
1. Update OS packages and install security updates (`apt update && apt upgrade`).
2. Install Nginx (`apt install nginx`) and firewall tooling (`ufw`).
3. Install Node Exporter (and optionally Prometheus & Grafana as bonus observability tools).
4. Install Docker Engine for the standalone Nginx container task.

## 7. Setup Instructions *(Pending Execution)*

1. **User & SSH Hardening:** Create `adminuser` (with `sudo`) and `appuser` (non-admin); configure SSH key authentication and password policy; test `adminuser` key login in a second session before disabling root SSH login (`PermitRootLogin no`).
2. **Firewall:** Allow only TCP ports `22` (restricted to admin IP where applicable), `80`, and `443`; keep monitoring ports (`9100`, `9090`, `3000`) private.
3. **Nginx Hosting:** Configure server block / reverse proxy and verify access and error logs (`/var/log/nginx/access.log`, `/var/log/nginx/error.log`).
4. **Monitoring:** Configure Node Exporter systemd service and verify `nginx`, `ssh`, and `rsyslog` service health monitoring.
5. **Automation:** Create `scripts/healthcheck.sh`, set `chmod +x scripts/healthcheck.sh`, and verify output.
6. **Sanitization:** Before committing artifacts here, remove all private keys, IPs/secrets if sensitive, passwords, and tokens.

## 8. Execution Commands *(Not Yet Executed)*

Target operational commands to execute on the Linux server and capture evidence for:

```bash
# Host & service checks
uname -a && df -h && free -h
systemctl status nginx ssh rsyslog

# Nginx verification
sudo nginx -t
curl -I http://localhost
curl -I http://<server-public-ip>

# Node Exporter metrics verification (local/private)
curl -s http://localhost:9100/metrics | head -n 20

# Healthcheck script
chmod +x scripts/healthcheck.sh
./scripts/healthcheck.sh

# Docker Nginx deployment
docker run -d --name nginx-demo --restart unless-stopped -p 8080:80 nginx
docker ps
docker logs nginx-demo
curl -I http://localhost:8080
```

## 9. Operational & Troubleshooting Commands *(Not Yet Executed)*

For the simulated website outage troubleshooting exercise:

```bash
ping -c 4 <server-ip>
traceroute <server-ip>
curl -v http://localhost
ss -tulpn
sudo systemctl status nginx
sudo journalctl -u nginx -n 50 --no-pager
```

Document the exercise in `docs/` using: **Problem Statement**, **Investigation Performed**, **Root Cause**, and **Resolution**.

## 10. Testing & Validation Checklist

| Requirement | Evidence Needed | Status |
|---|---|---|
| Linux server provisioning & SSH key login | System info & SSH login output | `PENDING` |
| `adminuser`, `appuser`, sudo, password policy, root SSH disabled | User/SSH config & login test | `PENDING` |
| Firewall restricted to ports `22`, `80`, `443` | `ufw status` / Security Group capture | `PENDING` |
| Nginx website hosting & logs | Sanitized config, `curl` output, browser screenshot, logs | `PENDING` |
| Node Exporter metrics (`CPU`, `memory`, `disk`, `network`, `uptime`) | Metrics output / Prometheus target | `PENDING` |
| `nginx`, `ssh`, `rsyslog` service monitoring | Service-state monitoring output | `PENDING` |
| Prometheus & Grafana dashboard *(bonus)* | Sanitized config & dashboard screenshot | `PENDING` |
| Troubleshooting incident report | Incident report + diagnostic terminal output | `PENDING` |
| `healthcheck.sh` automation script | Script in `scripts/` + sample output screenshot | `PENDING` |
| Architecture documentation | Architecture diagram & setup doc in `docs/` | `PENDING` |
| Docker Nginx deployment | `docker ps`, `docker logs`, `curl localhost:8080`, concept notes | `PENDING` |

## 11. Expected Outputs *(Pending Execution)*

No terminal outputs or screenshots have been captured yet. Once executed, place:
- `scripts/healthcheck.sh` outputting hostname, uptime, CPU usage, memory usage, disk usage, top 5 memory-consuming processes, and Nginx status (`Server Health Report`)
- Sanitized configurations in `configs/`
- Command outputs and incident/architecture docs in `docs/`
- Validation screenshots in `screenshots/`

## 12. Current Status & Synthetic / Sanitized Data Rules

- **Pending execution:** None of the Linux/AWS/Docker tasks have been executed or captured locally yet; therefore, no task is marked complete here.
- **Synthetic & sanitized artifacts only:** Use synthetic usernames (`adminuser`, `appuser`) and placeholder addresses (`<server-public-ip>`) in documentation and configs. Before committing any outputs to `configs/`, `docs/`, or `screenshots/`, redact sensitive public IPs, host accounts, and personal identifiers.
- **Security rule:** Never commit private SSH keys (`.pem`, `.key`, `.ppk`), AWS credentials, Grafana/Prometheus passwords, API tokens, or unredacted sensitive account details to this repository.

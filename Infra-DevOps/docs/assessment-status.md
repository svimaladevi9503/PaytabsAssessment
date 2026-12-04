# Assessment 3 (Infra & DevOps) - Status & Submission Checklist

- **Repository implementation package:** Prepared
- **Runtime execution and evidence:** Pending
- **Target:** Ubuntu Server VM or Ubuntu EC2 host

A committed script or config is not proof that a service has been installed or tested. Mark runtime tasks complete only after capturing actual command output and screenshots from the Ubuntu host.

## 1. Prepared in the repository

- [x] Project folder structure
- [x] scripts/healthcheck.sh - seven-item health report
- [x] scripts/initial-hardening.sh - user, password-policy and UFW helper
- [x] scripts/service-metrics.sh - Node Exporter textfile metrics for nginx, ssh and rsyslog
- [x] scripts/run-docker-nginx.sh - Docker Nginx demo launcher
- [x] Nginx site configuration and sample landing page
- [x] SSH hardening example (not activated until key login is verified)
- [x] Node Exporter systemd unit and service-state metrics timer
- [x] Prometheus scrape configuration
- [x] Architecture, implementation and troubleshooting documentation

## 2. Runtime execution - still required

| Requirement | Evidence to capture | Status |
|---|---|---|
| Ubuntu host provisioned | Hostname, OS, IP and disk output | PENDING |
| adminuser and appuser | id output and sudo verification | PENDING |
| SSH key authentication | Successful key login and validated sshd config | PENDING |
| Disable direct root SSH login | Active sshd config and validation | PENDING |
| Password policy | PAM config and password-aging output | PENDING |
| Firewall | UFW and cloud security rules allow TCP 22, 80, 443 | PENDING |
| Nginx hosting and hostname | nginx -t, curl and browser screenshot | PENDING |
| Nginx logs | Access and error log samples | PENDING |
| Node Exporter metrics | Actual metrics endpoint output | PENDING |
| nginx, ssh, rsyslog monitoring | Service-state metric values | PENDING |
| Prometheus/Grafana bonus | Target health and dashboard screenshots | PENDING |
| Troubleshooting exercise | Actual investigation, root cause and recovery | PENDING |
| healthcheck.sh | Actual output screenshot | PENDING |
| Docker Nginx | docker ps, docker logs and curl localhost:8080 | PENDING |
| Final evidence | Architecture, setup, config and screenshots | PENDING |

## 3. Safety checks

- Replace PENDING only after running the task.
- Never commit passwords, private keys, cloud credentials or API tokens.
- Use synthetic test data only.
- Keep monitoring ports 3000, 9090 and 9100 private.
- Do not disable SSH password login until public-key login succeeds in a second session.
- Redact sensitive infrastructure details from screenshots.

See implementation-guide.md, architecture.md and troubleshooting-exercise.md.

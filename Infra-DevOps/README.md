# Infrastructure & DevOps Assessment

- **Repository implementation package:** Prepared
- **Runtime installation, validation and screenshots:** Pending

This folder contains assessment scripts, Linux service configuration templates, an Nginx site, monitoring configuration and implementation documentation. Runtime completion must be supported by actual command outputs and screenshots from the target Ubuntu host.

## Assessment coverage

- Linux server setup and hardening: users, sudo, SSH, password policy and UFW
- Nginx hosting, custom hostname and access/error logs
- Node Exporter host metrics and required systemd service monitoring
- Prometheus and Grafana dashboards (bonus)
- Network and service troubleshooting
- healthcheck.sh shell automation
- Docker Nginx deployment and container concepts

## Repository structure

    Infra-DevOps/
    ├── README.md
    ├── scripts/
    │   ├── healthcheck.sh
    │   ├── initial-hardening.sh
    │   ├── service-metrics.sh
    │   └── run-docker-nginx.sh
    ├── configs/
    │   ├── nginx/
    │   ├── prometheus/
    │   ├── security/
    │   ├── ssh/
    │   └── systemd/
    ├── docs/
    │   ├── architecture.md
    │   ├── implementation-guide.md
    │   ├── assessment-status.md
    │   └── troubleshooting-exercise.md
    └── screenshots/ (actual execution evidence to be added)

## Quick start

Read docs/implementation-guide.md before running commands.

Health check:

    chmod +x scripts/healthcheck.sh
    ./scripts/healthcheck.sh

Initial hardening helper (run from repository root):

    sudo bash Infra-DevOps/scripts/initial-hardening.sh

Docker demo after Docker Engine is installed:

    bash Infra-DevOps/scripts/run-docker-nginx.sh
    docker ps
    docker logs nginx
    curl -I http://localhost:8080

## Architecture

See docs/architecture.md. Nginx serves the sample landing page and forwards application routes to the Java Banking POC on loopback port 8081. The Docker Nginx demonstration uses host port 8080 separately.

## Security controls

- UFW default-deny incoming; allow TCP 22, 80 and 443.
- Restrict SSH source address to a trusted administrator IP where possible.
- Use SSH public-key authentication and disable direct root SSH login.
- Disable SSH password login only after key access has been tested in a second session.
- Keep Prometheus (9090), Grafana (3000) and Node Exporter (9100) private.
- Use synthetic test data and placeholder hostnames/IPs only; redact sensitive public IPs, host accounts, and personal identifiers from logs and screenshots before committing.
- Do not commit passwords, private keys, cloud credentials or API tokens.

## Verification and evidence

See docs/assessment-status.md for every pending validation item. Capture actual outputs for users, sudo, SSH, UFW, Nginx, Node Exporter, service monitoring, health check, troubleshooting and Docker.

The troubleshooting exercise is a planned controlled reproduction. Execute it and replace pending fields with actual observations before claiming it was completed.

## Implementation notes

- This is an assessment demonstration, not production payment infrastructure.
- The Java Banking POC uses in-memory H2; demonstration data resets after application restart.
- The Nginx reverse proxy expects Java to listen on 127.0.0.1:8081.
- The Docker Nginx demo uses host port 8080; the assessment website uses Nginx on port 80.
- Prometheus/Grafana are bonus components; complete mandatory requirements first.

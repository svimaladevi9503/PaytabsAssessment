# PayTabs Infra / DevOps Implementation Guide

> **Status:** Scripts and configuration templates are prepared in this repository. The commands below are instructions to execute on the target Ubuntu host; they are not claimed as already executed. Add actual output and screenshots after testing.

## 1. Prepare the Ubuntu host

    sudo apt update
    sudo apt upgrade -y
    sudo apt install -y openssh-server ufw rsyslog libpam-pwquality nginx curl wget tar

Confirm the host:

    hostnamectl
    uname -a
    free -h
    df -h
    systemctl status ssh --no-pager

Set the hostname if needed:

    sudo hostnamectl set-hostname paytabs-ubuntu

## 2. Users, password policy and firewall

From the repository root:

    sudo bash Infra-DevOps/scripts/initial-hardening.sh
    id adminuser
    id appuser
    sudo -l -U adminuser
    sudo ufw status verbose

The helper adds adminuser to sudo, creates a non-sudo appuser if missing, applies a PAM password-quality block and password aging, installs OpenSSH/rsyslog/UFW support, and allows TCP 22, 80 and 443.

### SSH key authentication - safe sequence

On Windows PowerShell, create an Ed25519 key pair if one does not already exist:

    ssh-keygen -t ed25519 -C "paytabs-adminuser"

Add the public key (id_ed25519.pub) to /home/adminuser/.ssh/authorized_keys on Ubuntu. Set permissions:

    sudo install -d -m 700 -o adminuser -g adminuser /home/adminuser/.ssh
    sudo nano /home/adminuser/.ssh/authorized_keys
    sudo chown adminuser:adminuser /home/adminuser/.ssh/authorized_keys
    sudo chmod 600 /home/adminuser/.ssh/authorized_keys

Test key login from a second terminal and confirm sudo access. Keep the original session open. Only then activate configs/ssh/99-paytabs-hardening.conf.example as /etc/ssh/sshd_config.d/99-paytabs-hardening.conf:

    sudo sshd -t
    sudo systemctl reload ssh

This configuration disables direct root SSH login and SSH password authentication. Do not apply it before key login has been proven.

## 3. Nginx website and Java POC reverse proxy

    sudo apt install -y nginx
    sudo mkdir -p /var/www/paytabs
    sudo cp Infra-DevOps/configs/nginx/index.html /var/www/paytabs/index.html
    sudo cp Infra-DevOps/configs/nginx/paytabs-banking.conf /etc/nginx/sites-available/paytabs-banking
    sudo ln -sfn /etc/nginx/sites-available/paytabs-banking /etc/nginx/sites-enabled/paytabs-banking
    sudo nginx -t
    sudo systemctl enable --now nginx
    sudo systemctl reload nginx

The landing page is static. Application routes are proxied to the existing Java Banking POC on loopback port 8081. Start the Java app with server.port=8081, for example:

    java -jar path/to/your-java-app.jar --server.port=8081

Test Nginx independently:

    curl -I http://localhost
    curl -I http://127.0.0.1/nginx-health
    sudo tail -n 20 /var/log/nginx/paytabs_access.log
    sudo tail -n 20 /var/log/nginx/paytabs_error.log

For a local hostname, add 127.0.0.1 paytabs.local to /etc/hosts for tests from the Ubuntu VM. For access from Windows, map the VM's reachable IP to paytabs.local in the Windows hosts file.

## 4. Node Exporter, Prometheus and service-state metrics

Create a service account and textfile directory:

    sudo useradd --system --no-create-home --shell /usr/sbin/nologin node_exporter
    sudo install -d -o node_exporter -g node_exporter /var/lib/node_exporter/textfile_collector

Download the Node Exporter release binary that matches the Ubuntu host architecture from the official Prometheus download page. Verify the archive checksum before extraction. Place the binary at /usr/local/bin/node_exporter:

    sudo chown root:root /usr/local/bin/node_exporter
    sudo chmod 0755 /usr/local/bin/node_exporter

Install the repository files:

    sudo install -m 0755 Infra-DevOps/scripts/service-metrics.sh /usr/local/bin/paytabs-service-metrics.sh
    sudo install -m 0644 Infra-DevOps/configs/systemd/node-exporter.service /etc/systemd/system/node-exporter.service
    sudo install -m 0644 Infra-DevOps/configs/systemd/paytabs-service-metrics.service /etc/systemd/system/paytabs-service-metrics.service
    sudo install -m 0644 Infra-DevOps/configs/systemd/paytabs-service-metrics.timer /etc/systemd/system/paytabs-service-metrics.timer
    sudo systemctl daemon-reload
    sudo systemctl enable --now node-exporter
    sudo systemctl enable --now paytabs-service-metrics.timer

Configure Prometheus:

    sudo cp Infra-DevOps/configs/prometheus/prometheus.yml /etc/prometheus/prometheus.yml
    sudo promtool check config /etc/prometheus/prometheus.yml
    sudo systemctl enable --now prometheus
    sudo systemctl restart prometheus

Validate:

    curl -s http://127.0.0.1:9100/metrics | head
    curl -s http://127.0.0.1:9100/metrics | grep '^paytabs_systemd_service_active'
    systemctl is-active nginx ssh rsyslog

Prometheus and Grafana are bonus components. Keep ports 9090 and 3000 private. Keep Node Exporter port 9100 private too.

## 5. healthcheck.sh

    chmod +x Infra-DevOps/scripts/healthcheck.sh
    Infra-DevOps/scripts/healthcheck.sh

The script reports hostname, uptime, CPU usage sampled from /proc/stat, memory use, root filesystem use, top five memory-consuming processes and Nginx service state.

## 6. Troubleshooting

Follow docs/troubleshooting-exercise.md. Record the actual symptom, commands, confirmed root cause and resolution. Do not submit example output as an observed result.

## 7. Docker Nginx deployment

Install Docker Engine using the official instructions for the installed Ubuntu release. Run the exact assessment demonstration:

    docker run -d --name nginx -p 8080:80 nginx
    docker ps
    docker logs nginx
    curl -I http://localhost:8080

The image is the packaged application template; a container is a running instance of that image; -p 8080:80 maps host TCP 8080 to container TCP 80. A restart policy such as --restart unless-stopped can be added to keep a container running across restarts. The assessment command above is retained as written.

## 8. Evidence checklist

Capture actual screenshots / text outputs for:
- User creation, sudo access, password policy and UFW rules
- SSH key-authenticated login and validated sshd configuration
- nginx -t, curl responses, browser and access/error logs
- Node Exporter metrics and Prometheus target health
- Service-state metric values for nginx, ssh and rsyslog
- healthcheck.sh output
- Troubleshooting investigation and recovery
- docker ps, docker logs nginx and curl localhost:8080

Redact passwords, private keys, tokens and sensitive infrastructure details before committing evidence.

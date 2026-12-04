# PayTabs Infra / DevOps Architecture

## Request and monitoring flow

    Reviewer / Browser
          |
       TCP 80 / 443
          |
        Nginx --------------------> /var/log/nginx (access + error)
          |
          +---- static landing page: /var/www/paytabs
          |
          +---- Java Banking POC on 127.0.0.1:8081

    Ubuntu host metrics
          |
     Node Exporter :9100 <---- service metrics textfile collector
          |
      Prometheus :9090
          |
       Grafana :3000 (bonus)

    Docker Nginx container :80
          |
       Host port :8080 (separate demonstration)

## Components

| Component | Responsibility | Exposure |
|---|---|---|
| Ubuntu | Linux host, users, processes, systemd and filesystem | VM / EC2 |
| UFW / security group | SSH, HTTP and HTTPS ingress control | Network boundary |
| Nginx | Sample website, reverse proxy, access/error logs | TCP 80 / 443 |
| Java Banking POC | Existing assessment application | Loopback 8081 |
| Node Exporter | CPU, memory, filesystem, network and uptime metrics | Loopback 9100 |
| Prometheus | Scrapes and stores metrics | Loopback 9090 |
| Grafana | Dashboard visualisation (bonus) | Loopback 3000 |
| Docker Nginx | Container deployment demonstration | Host 8080 |

## Security boundaries

- Configure UFW to deny incoming by default and allow TCP 22, 80 and 443 only.
- Restrict SSH to the administrator's trusted source IP where possible.
- Keep ports 3000, 9090 and 9100 private; use localhost or an SSH tunnel.
- Do not expose Docker demo port 8080 publicly.
- Keep the Java application on loopback port 8081; publish the site through Nginx.
- Test SSH key authentication in a second session before disabling password authentication.
- Use synthetic payment and customer data only.

## Data limitation

The Java Banking POC uses an in-memory H2 database. Demo balances and transactions reset when the application restarts.

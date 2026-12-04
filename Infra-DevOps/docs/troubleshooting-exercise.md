# Network & Service Troubleshooting Exercise

> **Status: planned exercise - execute on the Ubuntu assessment host and replace pending fields with observed evidence.** This is a controlled reproduction, not a claim that an incident has already been run.

## Problem statement

The reviewer reports that the hosted website is not accessible over HTTP. Investigate service state, listener configuration, firewall/network reachability and Nginx configuration.

## Controlled reproduction

On the assessment VM only, stop Nginx to simulate the outage:

    sudo systemctl stop nginx
    curl -v --max-time 5 http://localhost/

Expected symptom: the local HTTP request fails because Nginx is not listening. Record the actual error and timestamp.

## Investigation

Run and capture actual output:

    ping -c 4 127.0.0.1
    curl -v --max-time 5 http://localhost/
    sudo ss -tulpn | grep ':80'
    sudo systemctl status nginx --no-pager
    sudo journalctl -u nginx -n 50 --no-pager
    sudo nginx -t
    sudo ufw status verbose

For remote connectivity, test the VM address from the client. Use traceroute if installed. Use netstat only if net-tools is installed; ss is the preferred modern command.

## Intended root cause and resolution

For this deliberate reproduction, the intended root cause is an inactive nginx.service, leaving no listener on TCP port 80. Confirm using the actual systemctl and ss output before recording that as the observed root cause.

Restore the service:

    sudo nginx -t
    sudo systemctl start nginx
    sudo systemctl enable nginx
    systemctl is-active nginx
    curl -I http://localhost/

Expected recovery: the service reports active and curl receives an HTTP response. Record the actual status code.

## Submission record - complete after running

| Item | Actual evidence |
|---|---|
| Date/time | PENDING |
| Initial symptom and curl output | PENDING |
| Listener check (ss -tulpn) | PENDING |
| Service status and journal findings | PENDING |
| Confirmed root cause | PENDING |
| Resolution commands | PENDING |
| Final curl response | PENDING |
| Screenshot path | PENDING |

Do not replace PENDING with invented output.

# Host reverse proxy (Cloudflare edge)

The host runs nginx as the only listener on the public interface and forwards
to the Compose frontend on loopback. The container stays bound to
`127.0.0.1:8091`; nothing in the Compose stack is published publicly.

`staging.conf` is the staging server block. A production hostname needs its own
server block pointing at `127.0.0.1:8092`.

## Install

Run as an administrator on the host.

```bash
sudo apt-get install -y nginx
```

Place the Origin CA certificate and key. The key never enters the repository.

```bash
sudo install -d -m 0750 /etc/nginx/tls
sudo install -m 0644 origin.pem /etc/nginx/tls/origin.pem
sudo install -m 0600 origin.key /etc/nginx/tls/origin.key
```

Generate the Cloudflare range list from the published sources, do not copy it
by hand.

```bash
sudo install -d -m 0755 /etc/nginx/snippets
tools/cloudflare-ranges.sh --nginx |
  sudo tee /etc/nginx/snippets/fcos-cloudflare-realip.conf >/dev/null
```

Install the site and validate before reloading.

```bash
sudo install -m 0644 deploy/host-proxy/staging.conf \
  /etc/nginx/sites-available/fcos-staging.conf
sudo ln -sf /etc/nginx/sites-available/fcos-staging.conf \
  /etc/nginx/sites-enabled/fcos-staging.conf
sudo rm -f /etc/nginx/sites-enabled/default
sudo nginx -t
sudo systemctl reload nginx
```

Restrict 443 to Cloudflare's ranges. Port 80 stays closed: the edge upgrades
visitors to HTTPS, so the origin never needs to answer plain HTTP.

```bash
tools/cloudflare-ranges.sh --ufw | sudo sh
sudo ufw deny 80/tcp
sudo ufw status numbered
```

## Verify

From outside the host, the origin must be unreachable directly while the
hostname works:

```bash
curl -k --max-time 5 https://70.153.141.126/    # must time out or be refused
curl -sS -o /dev/null -w '%{http_code}\n' https://staging.bobola.tech/
```

On the host, the access log must show the real client address, not a
Cloudflare edge address:

```bash
sudo tail -n 5 /var/log/nginx/access.log
```

## Rollback

```bash
sudo rm -f /etc/nginx/sites-enabled/fcos-staging.conf
sudo systemctl reload nginx
sudo ufw delete allow 443/tcp    # or delete the per-range rules
```

## Notes

- Do not add `allow`/`deny` lists of Cloudflare ranges inside the server
  block. nginx's realip module rewrites the connection address, so such a list
  would test the *client* address and reject legitimate visitors. UFW is the
  boundary.
- `ssl_reject_handshake` on the default server requires nginx 1.19.4 or newer;
  Ubuntu 24.04 ships 1.24.
- The container's own nginx overwrites `X-Forwarded-Proto` with its internal
  scheme. Nothing consumes that header today and the audit table stores no IP
  address, so behaviour is correct. If client IPs are ever recorded, the
  container must preserve the forwarded headers.

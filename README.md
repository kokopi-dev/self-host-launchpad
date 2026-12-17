# Self Hosted Apps Launchpad

Easy bootstrap for deploying and launching hand selected self hosted apps, or your own apps.
Tailscale is a requirement for a higher level of security.
Tailcat implementation in the works for better onboarding and UX.

## ⚠️ This is a public mirror

Main repo is self hosted on gitea, github issues and PRs will be ignored.

## Fork It

Have an issue? Just fork this repo to modify and maintain your own version.

## Development backup fixture

Build no container. Run local fixture to test backup-command success, failure, and artifact discovery:

```sh
./scripts/fake-app dump -o /home/user/backups
./scripts/fake-app dump -o /home/user/backups --report-path=none
./scripts/fake-app dump -o /home/user/backups --fail
```

Success creates a uniquely named `.backup` file and reports `BACKUP_FILE=<absolute path>` unless `--report-path=none` is used. Failure creates no artifact.

## Setup

If wanting to use tailscale: [https://tailscale.com/](https://tailscale.com/)
Tailcat requires an app to use to connect with, which is in the works.

### On the server
```sh
git clone https://github.com/kokopi-dev/self-host-launchpad.git

cd self-host-launchpad

# if wanting to use my set of `apps/`
cp data/settings.example.json data/settings.json

docker compose up --build -d

# expose port 8867 on server to tailscale network, instructions on the doc page
```

Need to expose the web app to the tailscale IP, I use nginx, mirror this flow if you're not

If magic DNS enabled:
```
server {
    listen 443 ssl;
    server_name machine-name.random-name.ts.net;

    ssl_certificate /etc/nginx/tailscale/machine-name.random-name.ts.net.crt;
    ssl_certificate_key /etc/nginx/tailscale/machine-name.random-name.ts.net.key;

    location / {
        proxy_pass http://127.0.0.1:8867;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

If no magic DNS enabled:

- `server_name machine-name.random-name.ts.net;` -> `server_name 100.x.x.x`
- remove `ssl_certificate` and `ssl_certificate_key` and `listen 443 ssl`

### On device
- if no magic dns: go to SERVER_TAILSCALE_IP (100.x.x.x)
- if magic dns: go to TAILSCALE_MAGIC_DNS (machine-name.random-name.ts.net)

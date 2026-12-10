# Self Hosted Apps Launchpad

Easy bootstrap for deploying and launching hand selected self hosted apps, or your own apps.
Tailscale is a requirement for a higher level of security.
Tailcat implementation in the works for better onboarding and UX.

## ⚠️ This is a public mirror

Main repo is self hosted on gitea, github issues and PRs will be ignored.

## Fork It

Have an issue? Just fork this repo to modify and maintain your own version.

## Setup

### Docker

The container reads and writes the host `static/` and `data/` directories through bind mounts. Create the runtime settings file before starting it:

```sh
cp data/settings.example.json data/settings.json
docker compose up --build -d
```

Open `http://127.0.0.1:8080`. Set `HOST_PORT` to use another host port.

Changes made in the container to static files or settings persist in the corresponding host directories. Keep both directories writable by Docker.

Stop the container with:

```sh
docker compose down
```

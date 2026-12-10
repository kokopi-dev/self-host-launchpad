# Self Hosted Apps Launchpad

Easy bootstrap for deploying and launching hand selected self hosted apps, or your own apps.
Tailscale is a requirement for a higher level of security.
Tailcat implementation in the works for better onboarding and UX.

## ⚠️ This is a public mirror

Main repo is self hosted on gitea, github issues and PRs will be ignored.

## Fork It

Have an issue? Just fork this repo to modify and maintain your own version.

## Setup

```sh
# if using my set of `apps/`
cp data/settings.example.json data/settings.json

docker compose up --build -d

# expose port 8867 on server to tailscale network, instructions on the doc page
```

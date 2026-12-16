---
layout: home
editLink: false

hero:
  name: Servera
  text: Deploy apps, databases and domains on your own servers
  tagline: An open-source, self-hosted platform with a Railway-like experience. Push to deploy, one-click databases, domains with automatic TLS, on servers you control.
  actions:
    - theme: brand
      text: Install
      link: /guides/installation
    - theme: alt
      text: Start a project
      link: /guides/new-project
    - theme: alt
      text: GitHub
      link: https://github.com/tayfunerbilen/servera

features:
  - title: Apps from a repository, a folder or an image
    details: Railpack or Dockerfile builds, zero-downtime deploys, previews per pull request, functions that scale to zero.
    link: /guides/new-project
  - title: Databases you can depend on
    details: PostgreSQL with about 95 extensions, MySQL, MariaDB, Redis on Valkey and MongoDB, with daily off-site backups and point-in-time recovery.
    link: /guides/databases
  - title: Moving from Railway
    details: Import a project with its services, variables and domains, and copy its data, with a guided cutover.
    link: /guides/import-from-railway
  - title: Made for AI agents
    details: A CLI and an MCP server whose tools are named like Railway's, so your agent deploys and operates projects for you.
    link: /guides/agents
---

## Install

On an Ubuntu 24.04 or 26.04 server with ports 80 and 443 open, and DNS records for the dashboard and
the apps pointing at it:

```bash
curl -fsSL https://get.servera.build | sudo bash
```

It asks for the dashboard's and the apps' domains, says what it will do, and installs the newest
release. [Installation](/guides/installation) has the details, the requirements and how to install
without questions.

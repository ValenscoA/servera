#!/usr/bin/env python3
"""Builds servera.build into www/public: the home page from src/home.html, src/site.css and
src/site.js; the privacy and support pages below; and what search engines and AI assistants read
(sitemap.xml, robots.txt, llms.txt, a Markdown copy of the home page, structured data). The mark
comes from web/src/app/mark.ts and the template gallery from templates/. Run it after changing
any of them, and commit what it writes:

    python3 www/build.py

`--og` also renders the social preview image (public/og.png) with headless Chrome (set CHROME if
it is not in /Applications).
"""
from __future__ import annotations

import html
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parent
REPO = ROOT.parent
PUBLIC = ROOT / "public"
SRC = ROOT / "src"
SITE = "https://servera.build"
DOCS = "https://docs.servera.build"
GITHUB_URL = "https://github.com/servera-build/servera"
DESCRIPTION = ("Servera is an open-source platform that deploys your apps, databases and domains on servers "
               "you control: push to deploy, previews for pull requests, databases with backups and "
               "point-in-time recovery, and a native Mac app.")


def git(*args: str) -> str:
    try:
        return subprocess.run(["git", *args], cwd=REPO, capture_output=True, text=True, check=True).stdout.strip()
    except (OSError, subprocess.CalledProcessError):
        return ""


# The release the page names: the newest tag in the repository.
VERSION = git("describe", "--tags", "--abbrev=0") or "v0.1.0"


def changed(*paths: str) -> str:
    """When any of these files last changed in git, as a date (for sitemap.xml)."""
    dates = [git("log", "-1", "--format=%cs", "--", p) for p in paths]
    return max([d for d in dates if d] or ["2026-12-20"])


# --- the mark, icons and templates ------------------------------------------------------------

MARK_TS = (REPO / "web/src/app/mark.ts").read_text()
HALVES = re.findall(r"'([^']+)'", re.search(r"export const MARK_HALVES =(.*?)(?:\n\n|\nexport|\Z)", MARK_TS, re.S).group(1))
MARK = '<svg viewBox="3 3 26 26" fill="currentColor" aria-hidden="true">' + "".join(f'<path d="{d}"/>' for d in HALVES) + "</svg>"
LOGOS = REPO / "web/src/assets/logos"
PG = (LOGOS / "postgresql.svg").read_text().strip()
REDIS = (LOGOS / "redis.svg").read_text().strip()
GITHUB = ('<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M12 .3a12 12 0 0 0-3.8 23.38c.6.12.83-.26.83-.57v-2.02c-3.34.72-4.04-1.61-4.04-1.61-.55-1.39-1.34-1.76-1.34-1.76-1.09-.74.08-.73.08-.73 1.2.09 1.84 1.24 1.84 1.24 1.07 1.83 2.81 1.3 3.5 1 .1-.78.42-1.31.76-1.61-2.66-.3-5.47-1.33-5.47-5.93 0-1.31.47-2.38 1.24-3.22-.13-.3-.54-1.52.12-3.18 0 0 1-.32 3.3 1.23a11.5 11.5 0 0 1 6 0c2.28-1.55 3.29-1.23 3.29-1.23.66 1.66.25 2.88.12 3.18a4.65 4.65 0 0 1 1.23 3.22c0 4.61-2.8 5.63-5.48 5.92.43.37.81 1.1.81 2.22v3.29c0 .32.22.69.83.57A12 12 0 0 0 12 .3"/></svg>')


def meta(compose: str, key: str) -> str:
    m = re.search(rf"^  {key}: (.+)$", compose, re.M)
    return m.group(1).strip().strip('"') if m else ""


def load_templates() -> list[dict]:
    """The templates a project can start from (not the retired ones), with their marks."""
    out = []
    for d in sorted((REPO / "templates").iterdir()):
        compose_f, icon_f = d / "compose.yaml", d / "icon.svg"
        if not compose_f.exists() or not icon_f.exists():
            continue
        compose = compose_f.read_text()
        if re.search(r"^  retired:", compose, re.M):
            continue
        icon = icon_f.read_text().strip()
        full = bool(re.search(r"icon:\s*\{[^}]*full:\s*true", compose))
        color = (re.search(r'icon:\s*\{[^}]*color:\s*"(#[0-9a-fA-F]{3,8})"', compose) or [None, ""])[1]
        if not full:
            icon = re.sub(r"<svg ", '<svg fill="currentColor" aria-hidden="true" ', icon, count=1)
        out.append({"key": d.name, "name": meta(compose, "name") or d.name, "category": meta(compose, "category"),
                    "description": meta(compose, "description"), "icon": icon, "full": full, "color": color})
    return out


TEMPLATES = load_templates()

# --- the page frame ----------------------------------------------------------------------------

CSS = (SRC / "site.css").read_text()
NAV = f"""<nav id="nav"><div class="wrap">
  <a class="brand" href="/" aria-label="Servera home">{MARK}Servera</a>
  <div class="navlinks"><a href="/#platform">Platform</a><a href="/#templates">Templates</a><a href="{DOCS}">Docs</a></div>
  <div class="navright">
    <a class="star" href="{GITHUB_URL}">{GITHUB}<span>GitHub</span></a>
    <a class="btn btn-primary" href="/#start">Get started</a>
  </div>
</div></nav>"""
FOOTER = f"""<footer><div class="wrap">
  <span class="brand foot">{MARK}Servera</span><span>Open source under Apache 2.0</span>
  <div class="fl"><a href="{DOCS}">Docs</a><a href="{GITHUB_URL}">GitHub</a><a href="{GITHUB_URL}/discussions">Discussions</a><a href="/support">Support</a><a href="/privacy">Privacy</a></div>
</div></footer>"""

ORG = {"@type": "Organization", "@id": f"{SITE}/#org", "name": "Servera", "url": SITE,
       "logo": f"{SITE}/icon-512.png", "sameAs": ["https://github.com/servera-build", GITHUB_URL]}


def write(path: str, text: str) -> None:
    out = PUBLIC / path
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(text)


def frame(path: str, title: str, description: str, body: str, *, script: bool = False, ld: list | None = None,
          markdown: str | None = None) -> str:
    """A whole page: its head (title, description, canonical address, social preview, structured
    data), the navigation, the body and the footer."""
    url = f"{SITE}/{path}" if path else f"{SITE}/"
    graph = json.dumps({"@context": "https://schema.org", "@graph": [ORG, *(ld or [])]}, separators=(",", ":"))
    alt = f'\n<link rel="alternate" type="text/markdown" href="{markdown}">' if markdown else ""
    js = '\n<script src="/site.js" defer></script>' if script else ""
    return f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{html.escape(title)}</title>
<meta name="description" content="{html.escape(description)}">
<link rel="canonical" href="{url}">{alt}
<meta name="theme-color" content="#000000">
<meta property="og:type" content="website">
<meta property="og:site_name" content="Servera">
<meta property="og:title" content="{html.escape(title)}">
<meta property="og:description" content="{html.escape(description)}">
<meta property="og:url" content="{url}">
<meta property="og:image" content="{SITE}/og.png">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta name="twitter:card" content="summary_large_image">
<link rel="icon" href="/favicon.svg" type="image/svg+xml">
<link rel="apple-touch-icon" href="/apple-touch-icon.png">
<style>{CSS}</style>
<script type="application/ld+json">{graph}</script>{js}
</head>
<body>
{NAV}
{body.strip()}
{FOOTER}
</body>
</html>
"""


def doc(path: str, title: str, description: str, body: str, updated: str | None = None) -> None:
    """A reading page (privacy, support): a title, an optional date and the text."""
    stamp = f'<p class="updated">Updated {updated}</p>' if updated else ""
    page = f'<main class="doc"><h1>{html.escape(title)}</h1>{stamp}\n{body.strip()}\n</main>'
    write(f"{path}/index.html", frame(path, f"{title} · Servera", description, page))


PUBLIC.mkdir(exist_ok=True)

doc("privacy", "Privacy Policy", "What the Servera app, its push relay and this website do with your data.", """
<p class="lead">Servera is software you run on your own servers. The Servera app talks to the
installation you connect it to, and to nobody else unless you turn on notifications. We do not
collect analytics, we do not track you, we show no ads, and we sell nothing.</p>

<p>"We" are the maintainers of the open-source Servera project
(<a href="https://github.com/servera-build">github.com/servera-build</a>). This policy covers the
Servera app for iPhone and iPad, the push relay at <code>relay.servera.build</code>, and this website.</p>

<h2>The app</h2>
<ul>
<li><strong>What it connects to.</strong> The app connects only to the Servera installation you pair
it with, at the address you choose. Your projects, services, logs, metrics and members come from
that installation and travel only between it and your device. We never receive them.</li>
<li><strong>What it keeps on your device.</strong> Each installation's name and address, and the
token that signs the device in, kept in the iOS Keychain and shared with the app's own widgets so
they can show your installation's status. Removing an installation in the app deletes them, and
the installation can revoke the device at any time.</li>
<li><strong>Camera.</strong> Used only to scan the pairing code your dashboard shows. Nothing it
sees is stored or sent anywhere.</li>
<li><strong>Face ID.</strong> Used to confirm a redeploy, a rollback or a stop. iOS checks your face
and tells the app only whether it matched.</li>
<li><strong>The demo.</strong> "Try the Demo" runs entirely on your device, from sample data that
ships with the app. It makes no network requests.</li>
<li><strong>No analytics or tracking.</strong> The app contains no analytics, advertising or tracking
code. If you choose in iOS Settings to share analytics with app developers, Apple may pass us
anonymous crash reports.</li>
</ul>

<h2>Notifications and Live Activities</h2>
<p>Notifications are off until you turn them on. When you do:</p>
<ul>
<li>The app gets a push token from Apple and registers it with the project's push relay at
<code>relay.servera.build</code>. The relay stores that token, whether it belongs to a development
or an App Store build, and a fingerprint (a SHA-256 hash) of a random key it gives the app. That is
all it keeps about you.</li>
<li>Each notification is sealed on your installation with a key that only your device holds. The
relay cannot read it; it hands it to Apple's push service, which delivers it.</li>
<li>Live Activities, which follow a deploy on your Lock Screen, are drawn by iOS without the app,
so they cannot be sealed. For these, the relay passes on only the deploy's stage (for example
"Deploying" or "Failed") and when it started. The service's name is put on the activity by the app,
on your device.</li>
<li>The relay does not keep the notifications it passes on. Turning notifications off or removing
the installation from the app deletes the relay's record, and a record unused for 90 days is
deleted on its own.</li>
<li>Apple's push service delivers the notifications, under
<a href="https://www.apple.com/legal/privacy/">Apple's privacy policy</a>.</li>
</ul>

<h2>This website and the relay's server</h2>
<p>This website sets no cookies and has no analytics. Like any web server, the server that runs
this website and the relay records each request (the time, the IP address, the page, the result and
the browser's user agent) to keep the service running and to stop abuse. These records are kept for
at most 30 days and are not shared.</p>

<h2>Servera on your own servers</h2>
<p>The data on a Servera installation belongs to whoever runs it; Servera does not send it to us.
When it checks for updates, an installation asks GitHub and the container registry for the latest
release, not us.</p>

<h2>Children</h2>
<p>Servera is a tool for running software on servers and is not directed at children.</p>

<h2>Your choices</h2>
<p>Because we hold almost nothing about you, there is little to ask for: turning notifications off
or removing an installation from the app deletes what the relay holds. For anything else, ask us
below.</p>

<h2>Changes</h2>
<p>If this policy changes, the new version will be posted here with a new date.</p>

<h2>Contact</h2>
<p>Ask in <a href="https://github.com/servera-build/servera/discussions">GitHub Discussions</a>, or
report a security problem privately through
<a href="https://github.com/servera-build/servera/security/advisories/new">a security advisory</a>.</p>
""", updated="17 December 2026")

doc("support", "Support", "Help with Servera and the Servera app.", """
<p class="lead">Servera is open source and supported in the open. Most answers are in the
documentation; for everything else, the people who build it are on GitHub.</p>

<h2>Get started</h2>
<ul>
<li><a href="https://docs.servera.build">Documentation</a>: installing Servera on your server,
deploying apps and databases, domains, backups and more.</li>
<li><a href="https://docs.servera.build/guides/phones">Connect the app</a>: on your dashboard, open
Account and choose Connect an App under Apps, then scan the code with the app.</li>
<li>No server yet? Open the app and choose "Try the Demo" to look around.</li>
</ul>

<h2>Ask a question or report a problem</h2>
<ul>
<li><a href="https://github.com/servera-build/servera/discussions">GitHub Discussions</a>: questions,
ideas and help from the community and the maintainers.</li>
<li><a href="https://github.com/servera-build/servera/issues">Issues</a>: something does not work as
it should. Say what you did, what you expected and what happened, with your Servera version
(Settings → Updates) and your iOS version.</li>
<li><a href="https://github.com/servera-build/ios/issues">App issues</a>: problems with the iPhone and
iPad app itself.</li>
<li>Security problems: please report them privately through
<a href="https://github.com/servera-build/servera/security/advisories/new">a security advisory</a>,
not in a public issue.</li>
</ul>

<h2>Privacy</h2>
<p>How the app and the push relay handle your data: <a href="/privacy">Privacy Policy</a>.</p>
""")


doc("404", "Not found", "This page does not exist.", """
<p class="lead">There is nothing here. Try the <a href="https://docs.servera.build">documentation</a>
or <a href="https://github.com/servera-build/servera">the project on GitHub</a>.</p>
""")
(PUBLIC / "404" / "index.html").replace(PUBLIC / "404.html")
(PUBLIC / "404").rmdir()

# --- the home page -----------------------------------------------------------------------------


def tile(t: dict) -> str:
    style = f' style="--brand:{t["color"]}"' if t["color"] else ""
    cls = "tpl full" if t["full"] else "tpl"
    return (f'<li class="{cls}"{style} data-name="{html.escape(t["name"].lower())} {html.escape(t["category"].lower())}" '
            f'title="{html.escape(t["description"])}"><span class="tpl-icon">{t["icon"]}</span>'
            f'<span class="tpl-name">{html.escape(t["name"])}</span></li>')


home = (SRC / "home.html").read_text()
for key, value in {"MARK": MARK, "GITHUB": GITHUB, "PG": PG, "REDIS": REDIS, "VERSION": VERSION,
                   "COUNT": str(len(TEMPLATES)), "GRID": "\n".join(tile(t) for t in TEMPLATES)}.items():
    home = home.replace("{{" + key + "}}", value)
assert "{{" not in home, re.findall(r"\{\{\w+\}\}", home)
# The page's own nav and footer are the shared ones.
home = re.sub(r"<nav id=\"nav\">.*?</nav>\n", "", home, count=1, flags=re.S)
home = re.sub(r"<footer>.*?</footer>\n?", "", home, count=1, flags=re.S)

APP = {"@type": "SoftwareApplication", "@id": f"{SITE}/#app", "name": "Servera", "url": SITE,
       "description": DESCRIPTION, "applicationCategory": "DeveloperApplication", "operatingSystem": "Linux",
       "softwareVersion": VERSION.lstrip("v"), "license": "https://www.apache.org/licenses/LICENSE-2.0",
       "offers": {"@type": "Offer", "price": "0", "priceCurrency": "USD"}, "publisher": {"@id": f"{SITE}/#org"}}
CODE = {"@type": "SoftwareSourceCode", "name": "Servera", "codeRepository": GITHUB_URL,
        "license": "https://www.apache.org/licenses/LICENSE-2.0", "programmingLanguage": ["Go", "TypeScript", "Swift"],
        "targetProduct": {"@id": f"{SITE}/#app"}}
WEBSITE = {"@type": "WebSite", "@id": f"{SITE}/#website", "url": SITE, "name": "Servera", "publisher": {"@id": f"{SITE}/#org"}}
write("index.html", frame("", "Servera · Deploy anything, own every server", DESCRIPTION, home, script=True,
                          ld=[WEBSITE, APP, CODE], markdown="/index.md"))
write("site.js", (SRC / "site.js").read_text())

# The same page in Markdown, for AI assistants and agents that ask for it (llmstxt.org): what the
# page says, in words, with the links.
categories: dict[str, list[str]] = {}
for t in TEMPLATES:
    categories.setdefault(t["category"] or "Other", []).append(t["name"])
write("index.md", f"""# Servera

{DESCRIPTION}

- License: Apache 2.0. Source: {GITHUB_URL}
- Current release: {VERSION}
- Install on a server (Ubuntu 24.04 or 26.04, 2 GB of RAM, ports 80 and 443): `curl -fsSL https://get.servera.build | sudo bash`
- Documentation: {DOCS}

## What it does

- **Deploys:** push to a branch and it builds with Railpack or your Dockerfile; the new version takes traffic once it answers, and a database deploy that does not start rolls back.
- **Previews:** every pull request gets its own environment with empty databases and a link on the pull request; closing it removes everything.
- **Databases:** Postgres, MySQL, MariaDB, Redis (Valkey) and MongoDB. Postgres can keep a standby on another server; backups go off-site, point-in-time recovery reaches back 7 days by default (up to 30), and a restore drill checks the backups every week.
- **Domains:** automatic TLS certificates; Cloudflare can set up the DNS records.
- **AI agents:** a CLI and an MCP server, so Claude Code, Cursor and Codex can deploy and run projects ({DOCS}/guides/agents).
- **Mac app:** a native app with everything the dashboard does; a folder dropped on it deploys ({DOCS}/guides/drop-a-folder). Download: https://github.com/servera-build/ios/releases/latest/download/Servera.dmg
- **Moving from Railway:** imports a project's services, variables and domains and copies its databases' data, while Railway keeps serving until traffic is switched ({DOCS}/guides/import-from-railway).

## Templates ({len(TEMPLATES)})

""" + "\n".join(f"- {c}: {', '.join(sorted(names))}" for c, names in sorted(categories.items())) + "\n")

# --- what crawlers read ------------------------------------------------------------------------

PAGES = {"": changed("www/src", "templates"), "support": changed("www/build.py"), "privacy": changed("www/build.py")}
write("sitemap.xml", '<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n'
      + "".join(f"  <url><loc>{SITE}/{p}</loc><lastmod>{d}</lastmod></url>\n" for p, d in PAGES.items()) + "</urlset>\n")

# Search engines, AI search and AI training are all welcome: an open-source project wants to be
# known. Each group is named so the choice is on record.
BOTS = ["Googlebot", "Bingbot", "OAI-SearchBot", "ChatGPT-User", "GPTBot", "Claude-SearchBot", "Claude-User",
        "ClaudeBot", "PerplexityBot", "Perplexity-User", "Google-Extended", "Applebot", "Applebot-Extended", "CCBot"]
write("robots.txt", "".join(f"User-agent: {b}\n" for b in BOTS) + "Allow: /\n\nUser-agent: *\nAllow: /\n\n"
      f"Sitemap: {SITE}/sitemap.xml\n")

write("llms.txt", f"""# Servera

> {DESCRIPTION}

Servera is installed on your own Linux servers with one command and is free and open source
(Apache 2.0). It runs apps from a Git repository, a folder or a Docker image, managed databases,
domains with TLS, previews for pull requests and {len(TEMPLATES)} one-click templates, across one or
several servers.

## Start here

- [What Servera is, in Markdown]({SITE}/index.md)
- [Installation]({DOCS}/guides/installation): one command on Ubuntu 24.04 or 26.04
- [AI agents]({DOCS}/guides/agents): the CLI and the MCP server
- [Starting a project]({DOCS}/guides/new-project): repositories, databases, images and templates
- [Moving from Railway]({DOCS}/guides/import-from-railway)

## Reference

- [Source code]({GITHUB_URL})
- [Documentation]({DOCS})
- [Changelog]({GITHUB_URL}/blob/main/CHANGELOG.md)
""")

# --- media and icons ---------------------------------------------------------------------------

(PUBLIC / "media").mkdir(exist_ok=True)
shutil.copyfile(REPO / "docs/images/mac-folder-drop.mp4", PUBLIC / "media/mac-folder-drop.mp4")
poster = PUBLIC / "media/mac-folder-drop.jpg"
if shutil.which("ffmpeg") and not poster.exists():
    # The frame where the folder is over the dock: the recording's point, before it plays.
    subprocess.run(["ffmpeg", "-v", "error", "-y", "-ss", "4.2", "-i", str(PUBLIC / "media/mac-folder-drop.mp4"),
                    "-frames:v", "1", "-q:v", "3", str(poster)], check=True)
for name in ("favicon.svg", "apple-touch-icon.png", "icon-512.png"):
    shutil.copyfile(REPO / "web/public" / name, PUBLIC / name)

# --- the social preview ------------------------------------------------------------------------

if "--og" in sys.argv:
    chrome = os.environ.get("CHROME", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")
    og = f"""<!doctype html><html><head><style>{CSS}
body{{width:1200px;height:630px;overflow:hidden;display:flex;flex-direction:column;justify-content:center;padding:0 96px;
background:radial-gradient(60% 70% at 30% 20%,rgb(255 255 255/.09),transparent 70%),#000}}
.ogmark{{width:64px;height:64px;color:var(--fg)}}.ogmark svg{{width:64px;height:64px}}
h1{{font-size:88px;line-height:1.02;font-weight:600;letter-spacing:-.042em;margin:40px 0 0}}
p{{margin-top:26px;font-size:28px;color:var(--muted);max-width:40ch;line-height:1.35}}
.u{{position:absolute;top:84px;right:96px;font:500 22px var(--mono);color:var(--subtle)}}</style></head>
<body><div class="ogmark">{MARK}</div><h1>Deploy anything.<br>Own every server.</h1>
<p>The open-source platform for apps, databases and domains on your own servers.</p><div class="u">servera.build</div></body></html>"""
    with tempfile.TemporaryDirectory() as work:
        page = pathlib.Path(work) / "og.html"
        page.write_text(og)
        subprocess.run([chrome, "--headless=new", "--disable-gpu", "--hide-scrollbars", "--force-device-scale-factor=1",
                        "--window-size=1200,630", f"--screenshot={PUBLIC / 'og.png'}", f"file://{page}"],
                       check=True, capture_output=True)
    print("rendered", PUBLIC / "og.png")

print("built", PUBLIC, f"({len(TEMPLATES)} templates, {VERSION})")

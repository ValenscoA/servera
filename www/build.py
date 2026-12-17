#!/usr/bin/env python3
"""Builds servera.build's pages into www/public from the pages below and the mark in
web/src/app/mark.ts (written by brand/source/mark.py). Run it after changing either:

    python3 www/build.py
"""
from __future__ import annotations
import html
import pathlib
import re

ROOT = pathlib.Path(__file__).resolve().parent
MARK_TS = (ROOT.parent / "web/src/app/mark.ts").read_text()


def const(name: str) -> list[str]:
    block = re.search(rf"export const {name} =(.*?)(?:\n\n|\nexport|\Z)", MARK_TS, re.S).group(1)
    return re.findall(r"'([^']+)'", block)


HALVES, ROAD, CENTRE = const("MARK_HALVES"), const("MARK_ROAD")[0], const("MARK_CENTRE")[0]

# The mark, opening as on the dashboard (web/src/app/Logo.tsx): the circle starts whole and the
# road opens through it, from where you stand to where it goes.
MARK = f"""<svg class="mark" viewBox="3 3 26 26" aria-hidden="true">
{''.join(f'<path d="{d}"/>' for d in HALVES)}
<clipPath id="circle"><circle cx="16" cy="16" r="12.4"/></clipPath>
<clipPath id="road"><path d="{ROAD}"/></clipPath>
<g clip-path="url(#circle)"><path class="cover" d="{CENTRE}" pathLength="1" clip-path="url(#road)" fill="none" stroke="currentColor" stroke-width="6.8"/></g>
</svg>"""

STYLE = """
:root{--bg:#fff;--fg:#0a0a0b;--muted:#6e6e73;--line:#e5e5ea;--link:#0a0a0b;color-scheme:light dark}
@media (prefers-color-scheme:dark){:root{--bg:#000;--fg:#f5f5f7;--muted:#98989d;--line:#2c2c2e;--link:#f5f5f7}}
*{box-sizing:border-box}
html{-webkit-text-size-adjust:100%}
body{margin:0;background:var(--bg);color:var(--fg);font:17px/1.6 -apple-system,BlinkMacSystemFont,"SF Pro Text","Inter",system-ui,sans-serif;-webkit-font-smoothing:antialiased}
main{max-width:680px;margin:0 auto;padding:72px 24px 96px}
header{display:flex;flex-direction:column;align-items:flex-start;gap:28px;margin-bottom:48px}
.brand{display:flex;align-items:center;gap:14px;color:var(--fg);text-decoration:none;font-weight:600;font-size:20px;letter-spacing:-.01em}
.mark{width:52px;height:52px;fill:currentColor}
.cover{stroke-dasharray:1;stroke-dashoffset:-1;animation:open 1100ms 250ms cubic-bezier(.65,0,.35,1) backwards}
@keyframes open{from{stroke-dashoffset:0}}
@media (prefers-reduced-motion:reduce){.cover{animation:none}}
h1{font-size:40px;line-height:1.1;letter-spacing:-.025em;margin:0}
.updated{color:var(--muted);margin:10px 0 0;font-size:15px}
.lead{font-size:20px;line-height:1.5;margin:0 0 40px}
h2{font-size:22px;letter-spacing:-.015em;margin:48px 0 12px}
p,ul{margin:0 0 16px}
ul{padding-left:22px}
li{margin:6px 0}
a{color:var(--link);text-underline-offset:3px;text-decoration-thickness:1px}
code{font:15px ui-monospace,SFMono-Regular,Menlo,monospace}
footer{max-width:680px;margin:0 auto;padding:28px 24px 56px;border-top:1px solid var(--line);display:flex;flex-wrap:wrap;gap:8px 24px;font-size:15px;color:var(--muted)}
footer a{color:var(--muted);text-decoration:none}
footer a:hover{color:var(--fg)}
"""

FOOTER = """<footer>
<a href="/privacy">Privacy</a>
<a href="/support">Support</a>
<a href="https://docs.servera.build">Documentation</a>
<a href="https://github.com/servera-build/servera">GitHub</a>
</footer>"""


def page(path: str, title: str, description: str, body: str, updated: str | None = None) -> None:
    out = ROOT / "public" / path / "index.html" if path else ROOT / "public" / "index.html"
    out.parent.mkdir(parents=True, exist_ok=True)
    stamp = f'<p class="updated">Updated {updated}</p>' if updated else ""
    out.write_text(f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{html.escape(title)} · Servera</title>
<meta name="description" content="{html.escape(description)}">
<link rel="icon" href="/favicon.svg" type="image/svg+xml">
<style>{STYLE}</style>
</head>
<body>
<main>
<header>
<a class="brand" href="https://github.com/servera-build/servera">{MARK}<span>Servera</span></a>
<div><h1>{html.escape(title)}</h1>{stamp}</div>
</header>
{body.strip()}
</main>
{FOOTER}
</body>
</html>
""")


page("privacy", "Privacy Policy", "What the Servera app, its push relay and this website do with your data.", """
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

page("support", "Support", "Help with Servera and the Servera app.", """
<p class="lead">Servera is open source and supported in the open. Most answers are in the
documentation; for everything else, the people who build it are on GitHub.</p>

<h2>Get started</h2>
<ul>
<li><a href="https://docs.servera.build">Documentation</a>: installing Servera on your server,
deploying apps and databases, domains, backups and more.</li>
<li><a href="https://docs.servera.build/guides/phones">Connect the app</a>: on your dashboard, open
Account and choose Connect a Phone under Phones, then scan the code with the app.</li>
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

page("404", "Not found", "This page does not exist.", """
<p class="lead">There is nothing here. Try the <a href="https://docs.servera.build">documentation</a>
or <a href="https://github.com/servera-build/servera">the project on GitHub</a>.</p>
""")
(ROOT / "public" / "404" / "index.html").rename(ROOT / "public" / "404.html")
(ROOT / "public" / "404").rmdir()

# The favicon is the dashboard's.
(ROOT / "public" / "favicon.svg").write_text((ROOT.parent / "web/public/favicon.svg").read_text())
print("built", ROOT / "public")

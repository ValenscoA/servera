"""Installs a function's packages next to it (ADR 0067): requirements.txt, or the inline script
metadata (PEP 723) at the top of main.py. The cache is the workspace's, shared by its functions'
prepares and never seen by a running function."""
import os
import re
import subprocess
import sys
import tomllib

app = sys.argv[1] if len(sys.argv) > 1 else "/fn/app"
target = os.path.join(app, ".servera", "py")
cmd = ["uv", "pip", "install", "--quiet", "--target", target, "--python", sys.executable]
env = {**os.environ, "UV_CACHE_DIR": "/fn/cache/uv", "UV_LINK_MODE": "copy"}

req = os.path.join(app, "requirements.txt")
main = os.path.join(app, "main.py")
deps: list[str] = []
if os.path.exists(main):
    with open(main, encoding="utf-8") as f:
        m = re.search(r"(?m)^# /// script$\s(?P<body>(^#(| .*)$\s)+)^# ///$", f.read())
    if m:
        body = "".join(line[2:] if line.startswith("# ") else line[1:] for line in m.group("body").splitlines(keepends=True))
        deps = tomllib.loads(body).get("dependencies", [])

if os.path.exists(req):
    subprocess.run(cmd + ["-r", req], env=env, check=True)
    print("Installed requirements.txt")
elif deps:
    subprocess.run(cmd + deps, env=env, check=True)
    print("Installed " + ", ".join(deps))
else:
    print("Nothing to install")

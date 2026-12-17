# servera.build

The project's own pages at `servera.build`: the privacy policy and the support page the App Store
links to. The site root sends visitors to the repository.

| Path | Page |
|---|---|
| `/privacy` | Privacy policy for the app, the push relay and this site |
| `/support` | Where to get help |

The pages are plain HTML in `public/`, written by `build.py` from the text in it and the mark in
`web/src/app/mark.ts`; edit `build.py`, not the HTML:

```bash
python3 www/build.py
```

It runs as a Servera service on the project's own installation (nginx, `Dockerfile`, root directory
`www`), with the custom domain `servera.build`. It deploys on its own when a push to `main` changes
a file under `www/` (watch path `/www/**`); pushes that touch only the rest of the repository leave
it alone.

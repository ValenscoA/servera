// Serves or runs a function's entry on Node (ADR 0067). serve: a default export with
// fetch(request) answers HTTP on PORT through the web-standard Request and Response; an entry that
// starts its own server is left to it. run: a default export with scheduled() is called once.
import http from 'node:http'
import { Readable } from 'node:stream'
import { pathToFileURL } from 'node:url'

const [mode, entry] = process.argv.slice(2)
const mod = await import(pathToFileURL(entry).href)
const def = mod.default

if (mode === 'serve' && def && typeof def.fetch === 'function') {
  const port = Number(process.env.PORT ?? 8080)
  const server = http.createServer(async (req, res) => {
    try {
      const headers = new Headers()
      for (const [k, v] of Object.entries(req.headers)) {
        for (const one of Array.isArray(v) ? v : [v]) if (one !== undefined) headers.append(k, one)
      }
      const hasBody = req.method !== 'GET' && req.method !== 'HEAD'
      const request = new Request(`http://${req.headers.host ?? 'localhost'}${req.url}`, {
        method: req.method,
        headers,
        body: hasBody ? Readable.toWeb(req) : undefined,
        duplex: hasBody ? 'half' : undefined,
      })
      const response = await def.fetch(request, process.env)
      const out = []
      for (const [k, v] of response.headers) if (k !== 'set-cookie') out.push(k, v)
      for (const c of response.headers.getSetCookie()) out.push('set-cookie', c)
      res.writeHead(response.status, out)
      if (response.body && req.method !== 'HEAD') Readable.fromWeb(response.body).pipe(res)
      else res.end()
    } catch (err) {
      console.error(err)
      if (!res.headersSent) res.writeHead(500, { 'content-type': 'text/plain' })
      res.end('Internal Server Error')
    }
  })
  server.listen(port, '0.0.0.0', () => console.log(`Listening on ${port}`))
  process.on('SIGTERM', () => server.close(() => process.exit(0)))
} else if (mode === 'run') {
  if (def && typeof def.scheduled === 'function') await def.scheduled({ scheduledTime: Date.now() })
  process.exit(0)
}

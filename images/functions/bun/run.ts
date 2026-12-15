// Serves or runs a function's entry (ADR 0067). serve: a default export with fetch() is served on
// PORT, as `bun run` would; an entry that starts its own server is left to it. run: a default
// export with scheduled() is called once; otherwise importing the entry was the run.
const [mode, entry] = process.argv.slice(2);
const mod = await import(entry);
const def = mod.default;
if (mode === "serve") {
  if (def && typeof def.fetch === "function") {
    const server = Bun.serve({ ...def, port: Number(process.env.PORT ?? 8080), hostname: "0.0.0.0" });
    console.log(`Listening on ${server.port}`);
  }
} else if (mode === "run") {
  if (def && typeof def.scheduled === "function") await def.scheduled({ scheduledTime: Date.now() });
  process.exit(0);
}

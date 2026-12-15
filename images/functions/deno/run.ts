// Serves or runs a function's entry on Deno (ADR 0067). serve: a default export with fetch() is
// served on PORT; an entry that starts its own server (Deno.serve) is left to it. run: a default
// export with scheduled() is called once; otherwise importing the entry was the run.
const [mode, entry] = Deno.args;
// No import of its own: the runtime runs offline, with only what the function imports cached.
const mod = await import(new URL("file://" + entry).href);
const def = mod.default;
if (mode === "serve") {
  if (def && typeof def.fetch === "function") {
    const port = Number(Deno.env.get("PORT") ?? 8080);
    Deno.serve({ port, hostname: "0.0.0.0", onListen: () => console.log(`Listening on ${port}`) }, (req, info) => def.fetch(req, info));
  }
} else if (mode === "run") {
  if (def && typeof def.scheduled === "function") await def.scheduled({ scheduledTime: Date.now() });
  Deno.exit(0);
}

// Installs what a function imports (ADR 0067), without running the function: its files are scanned
// for package imports ("dayjs", "nanoid@5"), and importing just those makes Bun download them into
// the function's own cache, which the running function then reads offline.
import { Glob } from "bun";

const app = process.argv[2] ?? "/fn/app";
const transpiler = new Bun.Transpiler({ loader: "tsx" });
const packages = new Set<string>();
for await (const path of new Glob("**/*.{ts,tsx,js,jsx,mjs,cjs}").scan({ cwd: app, onlyFiles: true })) {
  if (path.startsWith(".servera/") || path.startsWith("node_modules/")) continue;
  const code = await Bun.file(`${app}/${path}`).text();
  let imports: { path: string }[];
  try {
    imports = transpiler.scanImports(code);
  } catch (err) {
    console.error(`${path}: ${(err as Error).message}`);
    process.exit(1);
  }
  for (const i of imports) {
    const p = i.path;
    if (p.startsWith(".") || p.startsWith("/") || p.startsWith("bun:") || p.startsWith("node:")) continue;
    packages.add(p);
  }
}
if (packages.size === 0) {
  console.log("Nothing to install");
  process.exit(0);
}
const loader = `${app}/.servera/prepare.ts`;
await Bun.write(loader, [...packages].map((p) => `import ${JSON.stringify(p)};`).join("\n") + "\n");
const proc = Bun.spawn(["bun", "--install=force", loader], { cwd: app, stdout: "inherit", stderr: "inherit", env: process.env });
const code = await proc.exited;
await Bun.file(loader).delete();
if (code !== 0) process.exit(code);
console.log(`Installed ${[...packages].sort().join(", ")}`);

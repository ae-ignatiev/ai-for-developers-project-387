import assert from "node:assert/strict";
import { waitForHealth } from "./smoke-health.mjs";

const base = new URL(process.argv[2]);
await waitForHealth(base);

const page = await fetch(base, { signal: AbortSignal.timeout(3000) });
assert.equal(page.status, 200);
assert.match(page.headers.get("content-type") ?? "", /^text\/html\b/);
const html = await page.text();
assert.ok(html.includes("Регистратура"));
const assets = [...html.matchAll(/src="([^"]+\.js)"/g)];
assert.ok(assets.length > 0, "No production JavaScript referenced by the HTML");
for (const [, path] of assets) {
  const url = new URL(path, base);
  assert.equal(url.origin, base.origin);
  const asset = await fetch(url, { signal: AbortSignal.timeout(3000) });
  assert.equal(asset.status, 200);
  assert.match(asset.headers.get("content-type") ?? "", /^(text|application)\/javascript\b/);
  assert.ok((await asset.text()).length > 0);
}
for (const path of ["/owner", "/owner/calendar", "/i/exampleToken"]) {
  const response = await fetch(new URL(path, base), { signal: AbortSignal.timeout(3000) });
  assert.equal(response.status, 200, path);
  assert.match(response.headers.get("content-type") ?? "", /^text\/html\b/, path);
  assert.ok((await response.text()).includes("Регистратура"), path);
}
for (const path of ["/assets/missing.js", "/missing.css"]) {
  const response = await fetch(new URL(path, base), { signal: AbortSignal.timeout(3000) });
  assert.equal(response.status, 404, path);
}
for (const path of ["/api/", "/api/healthz/"]) {
  const response = await fetch(new URL(path, base), { signal: AbortSignal.timeout(3000) });
  assert.equal(response.status, 404, path);
  assert.match(response.headers.get("content-type") ?? "", /^application\/json\b/, path);
  assert.ok((await response.json()).error, path);
}
console.log("Docker smoke passed: health, assets, and SPA/API routing boundaries.");

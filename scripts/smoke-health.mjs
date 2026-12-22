import assert from "node:assert/strict";
import { setTimeout } from "node:timers/promises";

export async function waitForHealth(base) {
  const deadline = Date.now() + 15_000;
  let health;
  while (Date.now() < deadline) {
    try {
      health = await fetch(new URL("/api/healthz", base), {
        signal: AbortSignal.timeout(1000),
      });
      if (health.ok) break;
    } catch {
      // The container may still be starting; the deadline bounds retries.
    }
    await setTimeout(100);
  }
  assert.ok(health, "Application did not answer before the readiness deadline");
  assert.equal(health.status, 200);
  assert.match(health.headers.get("content-type") ?? "", /^application\/json\b/);
  assert.deepEqual(await health.json(), { status: "ok" });
}

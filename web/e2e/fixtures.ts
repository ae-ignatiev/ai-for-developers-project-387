import { spawn } from "node:child_process";
import { once } from "node:events";
import { expect, test as base } from "@playwright/test";

export const test = base.extend({
  baseURL: async ({ browserName }, use, info) => {
    // Each test starts with an empty real Store. A worker reuses its port only
    // after the previous test's process has exited.
    const port = Number(process.env.E2E_PORT ?? 18787) + info.parallelIndex;
    const origin = `http://127.0.0.1:${port}`;
    const env: NodeJS.ProcessEnv = { ...process.env, PORT: String(port) };
    delete env.REGISTRATURA_CONFIG;
    const server = spawn("./build/registratura", { env, stdio: ["ignore", "ignore", "pipe"] });
    const closed = once(server, "close");
    let output = "";
    server.stderr.on("data", (chunk: Buffer) => {
      output += chunk.toString();
    });

    try {
      await Promise.race([
        closed.then(() => {
          throw new Error(`Production Go process exited during startup:\n${output}`);
        }),
        expect
          .poll(
            async () => {
              const response = await fetch(`${origin}/api/healthz`, {
                signal: AbortSignal.timeout(1000),
              }).catch(() => undefined);
              return response?.status;
            },
            { message: `Wait for production Go on ${origin} for ${browserName}` },
          )
          .toBe(200),
      ]).catch((error: unknown) => {
        info.annotations.push({ type: "app-start-failed" });
        throw error;
      });
      info.annotations.push({ type: "app-ready" });
      await use(origin);
    } finally {
      server.kill();
      await closed;
    }
  },
});

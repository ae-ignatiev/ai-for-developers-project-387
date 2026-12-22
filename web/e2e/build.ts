import { execFileSync } from "node:child_process";

export default function buildProductionApp() {
  execFileSync("npm", ["run", "build"], { stdio: "inherit" });
  execFileSync("go", ["build", "-trimpath", "-o", "build/registratura", "./cmd/registratura"], {
    stdio: "inherit",
  });
}

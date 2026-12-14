import path from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "@playwright/test";

const webDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(webDir, "../../..");
const baseURL = "http://127.0.0.1:4178";

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 1 : 0,
  reporter: "list",
  outputDir: path.join(webDir, "test-results"),
  use: {
    baseURL,
    browserName: "chromium",
    headless: true,
    screenshot: "only-on-failure",
    trace: "retain-on-failure",
  },
  webServer: {
    command: "go run ./internal/viewer/web/e2e/testserver",
    cwd: repoRoot,
    url: `${baseURL}/playwright-test/`,
    reuseExistingServer: false,
    timeout: 120_000,
  },
});

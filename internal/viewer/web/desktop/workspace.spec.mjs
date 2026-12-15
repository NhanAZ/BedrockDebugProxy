import { test, expect } from "@playwright/test";
import { resolve, basename } from "node:path";
import { readdirSync } from "node:fs";
const dist = resolve(import.meta.dirname, "../../../../desktop/dist");
const assetNames = new Set(readdirSync(resolve(dist, "assets")));
const base = "http://127.0.0.1:4178";
async function setup(page) {
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  page.on("console", (m) => {
    if (m.type() === "error") errors.push(m.text() + " " + m.location().url);
  });
  await page.route(base + "/**", async (route) => {
    const url = new URL(route.request().url());
    if (url.pathname.startsWith("/api/")) {
      const res = await route.fetch({ url: base + "/playwright-test" + url.pathname + url.search });
      return route.fulfill({ response: res });
    }
    if (url.pathname === "/") return route.fulfill({ path: resolve(dist, "index.html") });
    if (assetNames.has(basename(url.pathname)))
      return route.fulfill({ path: resolve(dist, "assets", basename(url.pathname)) });
    return route.abort();
  });
  await page.addInitScript(() => {
    window.runs = [];
    let job = { Running: false };
    window.go = {
      main: {
        Desktop: {
          Setup: async () => ({
            Version: "1.26.70",
            Protocol: 2259,
            Library: "C:\\Sessions",
            Proxy: "C:\\Tools\\bedrock-debug-proxy.exe",
          }),
          Sessions: async () => ({
            Sessions: [
              {
                Name: "playwright-synthetic",
                Events: 2,
                Bytes: 6,
                Path: "C:\\Sessions\\sample",
                Status: "closed",
                Target: "",
                Started: "2026-12-15T00:26:38Z",
              },
            ],
            Skipped: 0,
          }),
          Accounts: async () => [],
          Status: async () => job,
          Start: async (q) => {
            window.runs.push(q);
            job = { Running: false, Command: q.Command, Log: "Done", Started: 1, Finished: 2 };
          },
          OpenCapture: async () => {},
          CloseCapture: async () => {},
          Pick: async () => "",
        },
      },
    };
  });
  await page.goto(base + "/");
  await expect(page.getByRole("heading", { name: "Start a capture" })).toBeVisible();
  return errors;
}
test("desktop navigation and packet inspector use the same viewer API", async ({ page }) => {
  const errors = await setup(page);
  await page.setViewportSize({ width: 1320, height: 835 });
  if (process.env.BDP_DESKTOP_SCREENSHOT) await page.screenshot({ path: process.env.BDP_DESKTOP_SCREENSHOT });
  await page.getByRole("button", { name: "View packets" }).click();
  await page.getByRole("row").filter({ hasText: "LevelChunk" }).click();
  await page.getByRole("tab", { name: "Blob Bytes" }).click();
  await expect(page.locator("#hex-view")).toContainText("00 01 02 03");
  await page.getByRole("button", { name: "Back to workspace" }).click();
  await page.getByRole("button", { name: "Switch theme" }).click();
  await expect(page.locator("html")).not.toHaveClass(/dark/);
  await page.setViewportSize({ width: 840, height: 610 });
  for (const button of await page.locator("nav button").all()) {
    await button.click();
    await expect(page.locator(".stack")).toBeVisible();
    expect(
      await page.evaluate(
        () => document.querySelector(".content").scrollWidth - document.querySelector(".content").clientWidth,
      ),
    ).toBeLessThanOrEqual(1);
  }
  await page.keyboard.press("Control+k");
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.keyboard.press("Escape");
  expect(errors).toEqual([]);
});
test("form options and ordered world overlays preserve arguments", async ({ page }) => {
  const errors = await setup(page);
  await page.getByRole("button", { name: "Start proxy" }).click();
  await expect(page.getByRole("alert")).toContainText("upstream");
  await page.getByLabel("Upstream server").fill("127.0.0.1:19149");
  await page.getByRole("combobox", { name: "Authentication" }).click();
  await page.getByRole("option", { name: "Offline" }).click();
  await page.getByRole("button", { name: "Configure" }).click();
  await page.getByRole("switch", { name: /RakNet/ }).click();
  await page.getByRole("button", { name: "Start proxy" }).click();
  await expect
    .poll(() => page.evaluate(() => window.runs[0]?.Args))
    .toEqual(
      expect.arrayContaining(["--raknet-datagrams=true", "--auth=none", "--upstream=127.0.0.1:19149"]),
    );
  await page.getByRole("button", { name: "World export" }).click();
  await page.getByLabel("Source capture", { exact: true }).fill("C:\\A B");
  await page.getByRole("button", { name: "Export world" }).click();
  await expect(page.getByRole("alert")).toContainText("output");
  await page.getByLabel("Save full output", { exact: true }).fill("C:\\World.mcworld");
  await page.getByLabel("Network NBT palette", { exact: true }).fill("C:\\block.nbt");
  await page.getByLabel("Overlay captures in order", { exact: true }).fill("C:\\Next\nC:\\Last");
  await page.getByRole("button", { name: "Export world" }).click();
  await expect
    .poll(() => page.evaluate(() => window.runs[1]))
    .toEqual({
      Command: "inspect",
      Args: ["--format=mcworld", "--block-palette=C:\\block.nbt", "C:\\A B", "C:\\Next", "C:\\Last"],
      Output: "C:\\World.mcworld",
    });
  expect(errors).toEqual([]);
});

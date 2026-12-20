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
    let max = false;
    window.actions = [];
    window.runtime = {
      WindowSetSize: (w, h) => (window.bounds = [w, h]),
      WindowCenter: () => {},
      WindowIsMaximised: async () => max,
      WindowToggleMaximise: () => {
        max = !max;
        window.actions.push("toggle");
        window.dispatchEvent(new Event("resize"));
      },
      WindowMinimise: () => window.actions.push("min"),
      Quit: () => window.actions.push("quit"),
    };
    let job = { Running: false };
    window.go = {
      main: {
        Desktop: {
          Setup: async () => ({
            Version: "1.26.70",
            Protocol: 2259,
            Library: "C:\\Sessions",
            Proxy: "C:\\Tools\\bedrock-engineering-suite.exe",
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
  if (process.env.BDP_DESKTOP_SCREENSHOT)
    await page.screenshot({ animations: "disabled", path: process.env.BDP_DESKTOP_SCREENSHOT + ".light.png" });
  await page.setViewportSize({ width: 840, height: 610 });
  for (const button of await page.locator("nav button").all()) {
    await button.click();
    await expect(page.locator(".stack")).toBeVisible();
    await expect(page.locator(".caption")).toBeInViewport({ ratio: 1 });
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

test("window controls stay available in both views and use the bundled logo", async ({ page }) => {
  const errors = await setup(page);
  const button = (name) => page.getByRole("button", { name, exact: true });
  await expect(page.locator(".brand-name span")).toHaveText(["Bedrock", "Engineering Suite"]);
  await expect(page.locator(".brand-name")).toHaveCSS("white-space", "nowrap");
  await expect(page.locator(".brand-name span:last-child")).toHaveCSS("text-transform", "uppercase");
  await expect(page.locator(".brand img")).toHaveAttribute("src", "./assets/original-logo.png", {
    timeout: 2000,
  });
  await expect.poll(() => page.locator(".brand img").evaluate((img) => img.naturalWidth)).toBeGreaterThan(0);
  await button("Maximize").click();
  await button("Restore").click();
  await button("Minimize").click();
  await button("View packets").click();
  await button("Maximize").click();
  await button("Restore").click();
  await button("Close").click();
  expect(await page.evaluate(() => window.actions)).toEqual([
    "toggle",
    "toggle",
    "min",
    "toggle",
    "toggle",
    "quit",
  ]);
  expect(errors).toEqual([]);
});

test("saved servers persist and MCP access modes isolate host arguments", async ({ page }) => {
  const errors = await setup(page);
  const button = (name) => page.getByRole("button", { name, exact: true });
  await button("Servers").click();
  await page.getByLabel("Server name").fill("Disposable");
  await page.getByLabel("Server address").fill("127.0.0.1:19149");
  await button("Add").click();
  await page.reload();
  await button("Servers").click();
  await button("Configure proxy").click();
  await expect(page.getByLabel("Upstream server")).toHaveValue("127.0.0.1:19149");
  await button("MCP").click();
  await button("Start MCP").click();
  await expect(page.getByRole("alert")).toContainText("target");
  await page.getByLabel("Capture directory", { exact: true }).fill("sample");
  await expect(page.locator(".panel pre")).toContainText("--capture=sample");
  await page.getByRole("combobox", { name: "Access mode" }).click();
  await page.getByRole("option", { name: "Simulation" }).click();
  await page.getByLabel("GolemAgent mailbox", { exact: true }).fill("mailbox");
  await expect(page.locator(".panel pre")).toContainText("--data=mailbox");
  await expect(page.locator(".panel pre")).not.toContainText("--capture");
  await button("Start MCP").click();
  await expect.poll(() => page.evaluate(() => window.runs[0]?.Args)).toEqual(["--data=mailbox"]);
  expect(errors).toEqual([]);
});

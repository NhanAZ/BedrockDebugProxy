import { expect, test } from "@playwright/test";

const viewports = [
  { name: "small phone", width: 320, height: 720 },
  { name: "phone", width: 390, height: 844 },
  { name: "tablet", width: 768, height: 1024 },
  { name: "desktop breakpoint", width: 1024, height: 768 },
  { name: "desktop", width: 1440, height: 900 },
];

test("reflows the event stream and inspector without page overflow", async ({ page }) => {
  const pageErrors = [];
  page.on("pageerror", (error) => pageErrors.push(error.message));
  page.on("console", (message) => {
    if (message.type() === "error") pageErrors.push(message.text());
  });

  await page.goto("/playwright-test/");
  await expect(page.getByRole("heading", { name: "Event Stream" })).toBeVisible();
  await expect(page.getByText("Verified", { exact: true })).toBeVisible();

  const eventStream = page.locator('section[aria-labelledby="events-heading"]');
  const inspector = page.locator('aside[aria-labelledby="details-heading"]');

  for (const viewport of viewports) {
    await test.step(`${viewport.name} at ${viewport.width}px`, async () => {
      await page.setViewportSize({ width: viewport.width, height: viewport.height });
      await expect.poll(() => page.evaluate(() => matchMedia("(min-width: 1024px)").matches))
        .toBe(viewport.width >= 1024);

      const documentWidth = await page.evaluate(() => ({
        client: document.documentElement.clientWidth,
        document: document.documentElement.scrollWidth,
        body: document.body.scrollWidth,
      }));
      expect(documentWidth.document, `${viewport.name} document width`).toBeLessThanOrEqual(documentWidth.client);
      expect(documentWidth.body, `${viewport.name} body width`).toBeLessThanOrEqual(documentWidth.client);

      const streamBox = await eventStream.boundingBox();
      const inspectorBox = await inspector.boundingBox();
      expect(streamBox, "event stream is rendered").not.toBeNull();
      expect(inspectorBox, "event inspector is rendered").not.toBeNull();
      if (viewport.width < 1024) {
        expect(inspectorBox.y).toBeGreaterThanOrEqual(streamBox.y + streamBox.height - 1);
        const inspectorHeading = page.getByRole("heading", { name: "Event Inspector" });
        await inspectorHeading.scrollIntoViewIfNeeded();
        await expect(inspectorHeading).toBeInViewport();
      } else {
        expect(inspectorBox.x).toBeGreaterThanOrEqual(streamBox.x + streamBox.width - 1);
      }

      if (viewport.width < 600) {
        const tableScroll = await eventStream.locator(".themed-scroll").evaluate((element) => ({
          client: element.clientWidth,
          content: element.scrollWidth,
        }));
        expect(tableScroll.content).toBeGreaterThan(tableScroll.client);
      }
    });
  }

  expect(pageErrors).toEqual([]);
});

test("opens a captured event and its blob preview", async ({ page }) => {
  const pageErrors = [];
  page.on("pageerror", (error) => pageErrors.push(error.message));
  page.on("console", (message) => {
    if (message.type() === "error") pageErrors.push(message.text());
  });

  await page.goto("/playwright-test/");
  await expect(page.getByRole("heading", { name: "Event Stream" })).toBeVisible();
  await page.getByRole("row").filter({ hasText: "LevelChunk" }).click();

  await expect(page.getByRole("heading", { name: "LevelChunk" })).toBeVisible();
  await expect(page.locator("#event-details")).toContainText("synthetic level chunk");
  await page.getByRole("tab", { name: "Blob Bytes" }).click();
  await expect(page.locator("#hex-view")).toBeVisible();
  await expect(page.locator("#hex-view")).toContainText("00 01 02 03");

  expect(pageErrors).toEqual([]);
});

test("uses custom viewer menus for every dropdown", async ({ page }) => {
  const pageErrors = [];
  page.on("pageerror", (error) => pageErrors.push(error.message));
  page.on("console", (message) => {
    if (message.type() === "error") pageErrors.push(message.text());
  });

  await page.route("**/api/events/1", async (route) => {
    const response = await route.fetch();
    const detail = await response.json();
    detail.wire_fields = {
      sequence: 1,
      size: 6,
      packet: "LevelChunk",
      linked_bytes: 6,
      spans: [{ path: "position.x", offset: 0, length: 1, encoding: "varint", value: "8" }],
    };
    await route.fulfill({ response, json: detail });
  });

  await page.goto("/playwright-test/");
  await expect(page.getByRole("heading", { name: "Event Stream" })).toBeVisible();
  await expect(page.locator("select")).toHaveCount(0);

  const checkSelectMenu = async (name, firstOption) => {
    const trigger = page.getByRole("combobox", { name });
    await trigger.scrollIntoViewIfNeeded();
    await trigger.click();
    const menu = page.locator('[data-slot="select-content"][data-state="open"]');
    await expect(menu).toBeVisible();
    await expect(menu.getByRole("option").first()).toContainText(firstOption);
    await page.keyboard.press("Escape");
  };

  await checkSelectMenu("Direction", "All directions");
  await checkSelectMenu("Channel", "All channels");

  for (const name of ["Packet", "Kind"]) {
    const trigger = page.getByRole("combobox", { name });
    await trigger.click();
    const menu = page.locator('[data-slot="popover-content"][data-state="open"]');
    await expect(menu).toBeVisible();
    await expect(menu.locator('[data-slot="command-input"]')).toBeVisible();
    await page.keyboard.press("Escape");
    // Wait for the previous popover to restore focus before opening the next one.
    await expect(trigger).toBeFocused();
  }

  await page.getByRole("button", { name: "Exact filters" }).click();
  await expect(page.locator('[data-slot="popover-content"][data-state="open"]')).toBeVisible();
  await page.keyboard.press("Escape");

  await page.getByRole("button", { name: "Mark event #1" }).click();
  await page.getByRole("button", { name: "Marked 1" }).click();
  await expect(page.locator('[data-slot="popover-content"][data-state="open"]')).toContainText("Marked events");
  await page.keyboard.press("Escape");

  await checkSelectMenu("Rows per page", "50");

  await page.getByRole("button", { name: "Traffic" }).click();
  await expect(page.getByRole("heading", { name: "Traffic statistics" })).toBeVisible();
  await checkSelectMenu("Traffic group", "packet.decoded");
  await page.getByRole("button", { name: "Close" }).click();
  await expect(page.getByRole("heading", { name: "Traffic statistics" })).not.toBeVisible();

  await page.getByRole("row").filter({ hasText: "LevelChunk" }).click();
  await page.getByRole("tab", { name: "Blob Bytes" }).click();
  await checkSelectMenu("Highlight wire field", "Choose a field to highlight");
  const fieldSelect = page.getByRole("combobox", { name: "Highlight wire field" });
  await fieldSelect.click();
  await page.getByRole("option", { name: /position\.x/ }).click();
  await expect(fieldSelect).toContainText("position.x");
  await expect(page.locator("#hex-view mark")).toHaveCount(2);
  await expect(page.locator("select")).toHaveCount(0);
  expect(pageErrors).toEqual([]);
});

test("keeps filters inside a narrow desktop stream panel", async ({ page }) => {
  await page.setViewportSize({ width: 1812, height: 900 });
  await page.goto("/playwright-test/");
  await expect(page.getByRole("heading", { name: "Event Stream" })).toBeVisible();

  const panelGroup = page.locator('[data-slot="resizable-panel-group"]');
  const handle = page.locator('[data-slot="resizable-handle"]');
  const groupBox = await panelGroup.boundingBox();
  expect(groupBox).not.toBeNull();
  await handle.dragTo(panelGroup, {
    targetPosition: { x: groupBox.width * 0.25, y: groupBox.height / 2 },
    steps: 8,
  });

  const filters = page.getByRole("region", { name: "Event filters" });
  await expect.poll(async () => {
    const filterBox = await filters.boundingBox();
    return filterBox.width / groupBox.width;
  }).toBeLessThan(0.4);

  const filterColumns = await filters.getByTestId("event-filter-grid").evaluate((element) =>
    getComputedStyle(element).gridTemplateColumns.trim().split(/\s+/).length,
  );
  expect(filterColumns, "narrow panels use two columns for filters").toBe(2);

  const measurements = await filters.evaluate((element) => {
    const bounds = element.getBoundingClientRect();
    return {
      clientWidth: element.clientWidth,
      scrollWidth: element.scrollWidth,
      controls: [...element.querySelectorAll('button[role="combobox"]')].map((control) => {
        const rect = control.getBoundingClientRect();
        return {
          label: control.getAttribute("aria-label"),
          right: rect.right - bounds.left,
          clientWidth: control.clientWidth,
          scrollWidth: control.scrollWidth,
        };
      }),
    };
  });

  expect(measurements.scrollWidth, "filter bar has no horizontal overflow").toBeLessThanOrEqual(measurements.clientWidth);
  for (const control of measurements.controls) {
    expect(control.right, `${control.label} stays inside the filter bar`).toBeLessThanOrEqual(measurements.clientWidth);
    expect(control.scrollWidth, `${control.label} content fits or truncates`).toBeLessThanOrEqual(control.clientWidth + 1);
  }
});

test("keeps the focused event, inspector and mark controls in sync", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 640 });
  await page.goto("/playwright-test/");
  const first = page.locator('[data-sequence="1"]');
  const last = page.locator('[data-sequence="2"]');
  await expect(first).toBeInViewport();
  await expect(page.getByText("Verified", { exact: true })).toBeInViewport({ ratio: 1 });
  await expect(first.getByText("LevelChunk", { exact: true })).toBeInViewport();
  const defaultsFit = await page.getByTestId("event-filter-grid").evaluate(grid =>
    [...grid.querySelectorAll("button span")].every(el => !el.clientWidth || el.scrollWidth <= el.clientWidth + 1));
  expect(defaultsFit).toBe(true);
  await page.getByRole("combobox", { name: "Channel" }).focus();
  await page.keyboard.press("Tab");
  await expect(first).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(last).toBeFocused();
  await expect(last).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("Alt+ArrowUp");
  await expect(last).toBeFocused();
  await page.keyboard.press("Home");
  await expect(first).toBeFocused();
  await page.keyboard.press("End");
  await expect(last).toBeFocused();
  await page.keyboard.press("Tab");
  const mark = page.getByRole("button", { name: "Mark event #2" });
  await expect(mark).toBeFocused();
  await page.keyboard.press("Space");
  await expect(mark).toHaveAttribute("aria-pressed", "true");
  await page.keyboard.press("Shift+Tab");
  await page.keyboard.press("ArrowUp");
  await expect(first).toBeFocused();
  await page.keyboard.press("Enter");
  const inspector = page.getByRole("complementary");
  await expect(inspector).toBeFocused();
  await expect(inspector.locator("#event-details")).toContainText("synthetic level chunk");
  await page.keyboard.press("3");
  await expect(page.locator("#hex-view")).toBeVisible();
  await expect(page.getByRole("tab", { name: /Blob Bytes/ })).toBeInViewport({ ratio: 1 });
  await page.keyboard.press("Escape");
  await expect(first).toBeFocused();
  await expect(first).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("Escape");
  await expect(first).toHaveAttribute("aria-selected", "false");
  await page.keyboard.press("Control+f");
  const search = page.getByRole("searchbox");
  await expect(search).toBeFocused();
  await search.press("ArrowDown");
  await expect(search).toBeFocused();
});

test("keeps diagnostics readable and restores focus to the opening control", async ({ page }) => {
  const token = "synthetic".repeat(30);
  await page.route("**/api/session", async (route) => {
    const response = await route.fetch();
    const json = await response.json();
    json.verification = "failed";
    json.verification_issues = [token];
    json.manifest.completeness = { complete: false, limitations: [token] };
    json.manifest.options.values = { [token]: token };
    await route.fulfill({ response, json });
  });
  await page.setViewportSize({ width: 320, height: 640 });
  await page.goto("/playwright-test/");
  const opener = page.getByRole("button", { name: "Inspect issues" });
  await opener.focus();
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog.getByText("Incomplete", { exact: true })).toBeVisible();
  const scroller = dialog.getByRole("region", { name: "Session diagnostics" });
  await expect(scroller).toBeFocused();
  expect(await scroller.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true);
  await page.keyboard.press("Control+f");
  await expect(scroller).toBeFocused();
  await page.keyboard.press("End");
  await expect(dialog.getByText(token, { exact: true }).last()).toBeInViewport();
  await page.keyboard.press("Escape");
  await expect(opener).toBeFocused();

  await page.setViewportSize({ width: 640, height: 320 });
  const help = page.getByRole("button", { name: "Keyboard shortcuts" });
  await help.press("Enter");
  await expect(dialog).toBeInViewport({ ratio: 1 });
  await page.keyboard.press("Escape");
  await expect(help).toBeFocused();
});

test("announces verification transitions without moving keyboard focus", async ({ page }) => {
  let verifying = true;
  await page.route("**/api/session", async (route) => {
    const response = await route.fetch();
    const json = await response.json();
    if (verifying) {
      json.verification = "verifying";
      json.verification_progress = { phase: "events", events: 2, blobs: 1 };
    }
    await route.fulfill({ response, json });
  });
  await page.goto("/playwright-test/");
  const status = page.getByRole("banner").getByRole("status");
  await expect(status).toHaveText("Verifying capture");
  await expect(page.locator("#viewer-status")).toHaveAttribute("aria-live", "off");
  const search = page.getByRole("searchbox");
  await search.focus();
  verifying = false;
  await expect(status).toHaveText("Capture verified");
  await expect(page.locator("#viewer-status")).toHaveAttribute("aria-live", "polite");
  await expect(search).toBeFocused();
});

test("discards stale exact fields when reopened during the exit animation", async ({ page }) => {
  await page.goto("/playwright-test/");
  const rows = page.locator("[data-sequence]");
  await expect(rows).toHaveCount(2);
  const open = page.getByRole("button", { name: "Exact filters" });
  const dialog = page.getByRole("dialog", { name: "Exact filters" });
  const packetID = dialog.getByLabel("Packet ID", { exact: true });
  await open.click();
  await packetID.fill("0");
  // Hold the closing animation so the test also covers a slow device.
  await dialog.evaluate(el => {
    el.addEventListener("animationstart", () => {
      if (el.dataset.state === "closed") el.getAnimations().forEach(animation => animation.pause());
    });
  });
  await dialog.getByRole("button", { name: "Apply filters" }).click();
  await expect(rows).toHaveCount(0);
  await page.getByRole("button", { name: /^Reset/ }).first().click();
  await expect(rows).toHaveCount(2);
  await open.click();
  await expect(packetID).toHaveValue("");
  await dialog.getByLabel("Minimum bytes").fill("6");
  await dialog.getByLabel("Maximum bytes").fill("6");
  await dialog.getByRole("button", { name: "Apply filters" }).click();
  await expect(rows).toHaveCount(1);
  await expect(rows).toHaveAttribute("data-sequence", "1");
});

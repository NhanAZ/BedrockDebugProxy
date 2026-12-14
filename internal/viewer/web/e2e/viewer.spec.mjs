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

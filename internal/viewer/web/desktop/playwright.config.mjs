import current from "../playwright.config.mjs";
export default {
  ...current,
  testDir: import.meta.dirname,
  testMatch: "workspace.spec.mjs",
  fullyParallel: false,
};

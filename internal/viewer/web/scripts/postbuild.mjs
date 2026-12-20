import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const webDir = path.resolve(scriptDir, "..");
const assetsDir = path.resolve(webDir, "../assets");
const nodeModulesDir = path.join(webDir, "node_modules");

function normalizeTextFile(filePath) {
  if (!fs.existsSync(filePath)) return;
  const raw = fs.readFileSync(filePath, "utf8");
  const normalized = raw
    .replace(/\r\n/g, "\n")
    .replace(/\r/g, "\n")
    .split("\n")
    .map((line) => line.replace(/[ \t]+$/g, ""))
    .join("\n")
    .replace(/\n*$/, "\n");
  fs.writeFileSync(filePath, normalized, "utf8");
}

// Vite places built assets under outDir/assets/ when base is "./". Move built
// app.js, app.css, and fonts up into internal/viewer/assets/ so the Go embed
// layout serves /assets/app.js, /assets/app.css, and /assets/fonts/* directly.
const nestedAssets = path.join(assetsDir, "assets");
if (fs.existsSync(nestedAssets)) {
  for (const entry of fs.readdirSync(nestedAssets, { withFileTypes: true })) {
    const src = path.join(nestedAssets, entry.name);
    const dest = path.join(assetsDir, entry.name);
    if (entry.isDirectory()) {
      fs.mkdirSync(dest, { recursive: true });
      for (const child of fs.readdirSync(src)) {
        fs.copyFileSync(path.join(src, child), path.join(dest, child));
      }
      fs.rmSync(src, { recursive: true, force: true });
    } else {
      fs.copyFileSync(src, dest);
      fs.rmSync(src, { force: true });
    }
  }
  fs.rmSync(nestedAssets, { recursive: true, force: true });
}

// Write OFL-1.1.txt for bundled Inter & JetBrains Mono variable fonts.
const fontPackages = [
  { name: "Inter Variable", pkg: "@fontsource-variable/inter" },
  { name: "JetBrains Mono Variable", pkg: "@fontsource-variable/jetbrains-mono" },
];
const oflSections = [];
for (const font of fontPackages) {
  const licPath = path.join(nodeModulesDir, font.pkg, "LICENSE");
  if (fs.existsSync(licPath)) {
    const text = fs.readFileSync(licPath, "utf8").trim();
    oflSections.push(`${font.name} (${font.pkg})\n${"=".repeat(72)}\n${text}`);
  }
}
if (oflSections.length > 0) {
  fs.mkdirSync(path.join(assetsDir, "fonts"), { recursive: true });
  fs.writeFileSync(path.join(assetsDir, "fonts", "OFL-1.1.txt"), oflSections.join("\n\n"), "utf8");
}

// Write FRONTEND_LICENSES.txt for bundled runtime JS/CSS libraries.
const lockPath = path.join(webDir, "package-lock.json");
if (fs.existsSync(lockPath)) {
  const lock = JSON.parse(fs.readFileSync(lockPath, "utf8"));
  const runtimePackages = Object.entries(lock.packages || {})
    .filter(([key, meta]) => key.startsWith("node_modules/") && (!meta.dev || key === "node_modules/tailwindcss" || key === "node_modules/tw-animate-css"))
    .map(([key, meta]) => ({
      name: key.replace(/^node_modules\//, ""),
      version: meta.version || "",
      license: meta.license || "",
    }))
    .filter((entry) => !entry.name.startsWith("@types/") && !entry.name.startsWith("@fontsource-variable/"))
    .sort((a, b) => a.name.localeCompare(b.name));

  const sections = [
    "Bedrock Engineering Suite embedded web-viewer frontend third-party notices",
    "This file lists the licenses and copyright notices of third-party packages bundled into internal/viewer/assets/app.js and app.css.",
  ];

  for (const pkg of runtimePackages) {
    const pkgDir = path.join(nodeModulesDir, pkg.name);
    if (!fs.existsSync(pkgDir)) continue;
    const files = fs.readdirSync(pkgDir);
    const licFile = files.find((f) => /^(LICENSE|LICENCE|NOTICE)/i.test(f));
    sections.push("");
    sections.push("================================================================================");
    sections.push(`Package ${pkg.name} ${pkg.version} (${pkg.license})`);
    sections.push("================================================================================");
    if (licFile) {
      sections.push(fs.readFileSync(path.join(pkgDir, licFile), "utf8").trim());
    } else {
      sections.push(`Declared license: ${pkg.license}`);
    }
  }
  fs.writeFileSync(path.join(assetsDir, "FRONTEND_LICENSES.txt"), sections.join("\n"), "utf8");
}

for (const file of [
  path.join(assetsDir, "index.html"),
  path.join(assetsDir, "app.js"),
  path.join(assetsDir, "app.css"),
  path.join(assetsDir, "fonts", "OFL-1.1.txt"),
  path.join(assetsDir, "FRONTEND_LICENSES.txt"),
]) {
  normalizeTextFile(file);
}

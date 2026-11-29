import { execFileSync, spawnSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..");
const out = path.join(root, "dist", "npm");
const dryRun = process.argv.includes("--dry-run");
const npm = process.platform === "win32" ? "npm.cmd" : "npm";

function alreadyPublished(name, version) {
  const r = spawnSync(npm, ["view", `${name}@${version}`, "version"], { encoding: "utf8" });
  return r.status === 0 && r.stdout.trim() === version;
}

function main() {
  if (!fs.existsSync(out)) {
    console.error("dist/npm not found. Run: node scripts/npm/build.mjs");
    process.exit(1);
  }
  const dirs = fs.readdirSync(out).filter((d) => fs.existsSync(path.join(out, d, "package.json")));
  const ordered = [...dirs.filter((d) => d !== "command-shortner"), ...dirs.filter((d) => d === "command-shortner")];
  if (!ordered.includes("command-shortner") || ordered.length < 2) {
    console.error("expected the main package and the platform packages in dist/npm");
    process.exit(1);
  }
  for (const dir of ordered) {
    const pkg = JSON.parse(fs.readFileSync(path.join(out, dir, "package.json"), "utf8"));
    if (alreadyPublished(pkg.name, pkg.version)) {
      console.log(`skip ${pkg.name}@${pkg.version} (already on npm)`);
      continue;
    }
    const args = ["publish", "--access", "public"];
    if (pkg.version.includes("-")) {
      args.push("--tag", "next");
    }
    if (dryRun) {
      args.push("--dry-run");
    }
    console.log(`publish ${pkg.name}@${pkg.version}`);
    execFileSync(npm, args, { cwd: path.join(out, dir), stdio: "inherit" });
  }
  console.log(dryRun ? "\ndry run finished, nothing was published" : "\nall packages published");
}

main();

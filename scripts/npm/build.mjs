import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..");
const out = path.join(root, "dist", "npm");

export const targets = [
  { goos: "linux", goarch: "amd64", os: "linux", cpu: "x64" },
  { goos: "linux", goarch: "arm64", os: "linux", cpu: "arm64" },
  { goos: "darwin", goarch: "amd64", os: "darwin", cpu: "x64" },
  { goos: "darwin", goarch: "arm64", os: "darwin", cpu: "arm64" },
  { goos: "windows", goarch: "amd64", os: "win32", cpu: "x64" },
  { goos: "windows", goarch: "arm64", os: "win32", cpu: "arm64" },
];

const shared = {
  author: "Sajid Hussain",
  license: "GPL-3.0",
  bugs: { url: "https://github.com/Sajid-tech/command-shortner-cli/issues" },
  repository: { type: "git", url: "git+https://github.com/Sajid-tech/command-shortner-cli.git" },
};

function readMetadata() {
  return JSON.parse(fs.readFileSync(path.join(root, "npm", "metadata.json"), "utf8"));
}

function packageName(t) {
  return `command-shortner-${t.os}-${t.cpu}`;
}

function writeJSON(file, data) {
  fs.writeFileSync(file, JSON.stringify(data, null, 2) + "\n");
}

function main() {
  const args = process.argv.slice(2);
  const version = args.find((a) => !a.startsWith("--")) || fs.readFileSync(path.join(root, "VERSION"), "utf8").trim();
  const skipBuild = args.includes("--skip-build");
  const only = args.includes("--current") ? targets.filter((t) => t.os === process.platform && t.cpu === process.arch) : targets;
  if (!version || !/^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$/.test(version)) {
    console.error("usage: node scripts/npm/build.mjs [version] [--skip-build] [--current]");
    console.error("the version defaults to the VERSION file, for example 3.0.0");
    process.exit(1);
  }

  fs.rmSync(out, { recursive: true, force: true });
  fs.mkdirSync(out, { recursive: true });

  for (const t of only) {
    const name = packageName(t);
    const dir = path.join(out, name);
    const exe = t.goos === "windows" ? "boost.exe" : "boost";
    fs.mkdirSync(path.join(dir, "bin"), { recursive: true });
    if (!skipBuild) {
      console.log(`building ${name}`);
      execFileSync(
        "go",
        ["build", "-trimpath", "-ldflags", `-s -w -X github.com/Sajid-tech/command-shortner-cli/version.Version=${version}`, "-o", path.join(dir, "bin", exe), "./cmd/boost"],
        { cwd: root, stdio: "inherit", env: { ...process.env, CGO_ENABLED: "0", GOOS: t.goos, GOARCH: t.goarch } },
      );
    }
    writeJSON(path.join(dir, "package.json"), {
      name,
      version,
      description: `The ${t.os} ${t.cpu} binary for command-shortner (boost).`,
      os: [t.os],
      cpu: [t.cpu],
      files: ["bin"],
      preferUnplugged: true,
      homepage: readMetadata().homepage,
      ...shared,
    });
    fs.writeFileSync(
      path.join(dir, "README.md"),
      `# ${name}\n\nThis is the ${t.os} ${t.cpu} binary for [command-shortner](https://www.npmjs.com/package/command-shortner).\nYou don't need to install it yourself. Run \`npm install -g command-shortner\` instead.\n`,
    );
    fs.copyFileSync(path.join(root, "LICENSE"), path.join(dir, "LICENSE"));
  }

  const meta = readMetadata();
  const mainDir = path.join(out, "command-shortner");
  fs.cpSync(path.join(root, "npm", "command-shortner"), mainDir, { recursive: true });
  fs.chmodSync(path.join(mainDir, "bin", "boost"), 0o755);
  fs.copyFileSync(path.join(root, "README.md"), path.join(mainDir, "README.md"));
  fs.copyFileSync(path.join(root, "LICENSE"), path.join(mainDir, "LICENSE"));
  const optionalDependencies = {};
  for (const t of targets) {
    optionalDependencies[packageName(t)] = version;
  }
  writeJSON(path.join(mainDir, "package.json"), {
    name: "command-shortner",
    version,
    description: meta.description,
    keywords: meta.keywords,
    homepage: meta.homepage,
    bin: { boost: "bin/boost", "command-shortner": "bin/boost" },
    scripts: { postinstall: "node install.js" },
    files: ["bin", "install.js", "README.md", "LICENSE"],
    optionalDependencies,
    engines: { node: ">=14" },
    ...shared,
  });
  console.log(`\nnpm packages for ${version} are ready in ${path.relative(root, out)}`);
}

main();

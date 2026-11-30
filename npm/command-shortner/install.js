"use strict";

const fs = require("fs");
const path = require("path");
const { execFileSync } = require("child_process");

const PLATFORMS = {
  "linux x64": "command-shortner-linux-x64",
  "linux arm64": "command-shortner-linux-arm64",
  "darwin x64": "command-shortner-darwin-x64",
  "darwin arm64": "command-shortner-darwin-arm64",
  "win32 x64": "command-shortner-win32-x64",
  "win32 arm64": "command-shortner-win32-arm64",
};

const env = Object.assign({}, process.env, { BOOST_NO_UPDATE_CHECK: "1" });

function platformBinary() {
  const pkg = PLATFORMS[process.platform + " " + process.arch];
  if (!pkg) {
    return null;
  }
  const exe = process.platform === "win32" ? "boost.exe" : "boost";
  try {
    return require.resolve(pkg + "/bin/" + exe);
  } catch (e) {
    return null;
  }
}

function useNativeBinary(source) {
  if (process.platform === "win32") {
    return source;
  }
  const target = path.join(__dirname, "bin", "boost");
  const temp = target + ".tmp-" + process.pid;
  try {
    try {
      fs.linkSync(source, temp);
    } catch (e) {
      fs.copyFileSync(source, temp);
    }
    fs.chmodSync(temp, 0o755);
    const out = execFileSync(temp, ["--version"], { encoding: "utf8", env: env, timeout: 10000 });
    if (!out.startsWith("boost")) {
      throw new Error("unexpected output");
    }
    fs.renameSync(temp, target);
    return target;
  } catch (e) {
    try {
      fs.unlinkSync(temp);
    } catch (ignored) {}
    return source;
  }
}

function quietInstall() {
  const level = String(process.env.npm_config_loglevel || "").toLowerCase();
  return Boolean(process.env.CI) || level === "silent" || level === "error";
}

function welcomeAndShellSetup(binary) {
  const runEnv = Object.assign({}, process.env);
  if (quietInstall()) {
    runEnv.BOOST_NO_BANNER = "1";
  }
  try {
    execFileSync(binary, ["__welcome", "--tty", "--install"], { stdio: "ignore", env: runEnv, timeout: 20000 });
  } catch (ignored) {}
}

const source = platformBinary();
if (source) {
  welcomeAndShellSetup(useNativeBinary(source));
}

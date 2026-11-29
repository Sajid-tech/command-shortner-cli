"use strict";

const fs = require("fs");
const path = require("path");
const { execFileSync } = require("child_process");

const PLATFORMS = {
  "linux x64": "command-shortner-linux-x64",
  "linux arm64": "command-shortner-linux-arm64",
  "darwin x64": "command-shortner-darwin-x64",
  "darwin arm64": "command-shortner-darwin-arm64",
};

function useNativeBinary() {
  const pkg = PLATFORMS[process.platform + " " + process.arch];
  if (!pkg) {
    return;
  }
  let source;
  try {
    source = require.resolve(pkg + "/bin/boost");
  } catch (e) {
    return;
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
    const out = execFileSync(temp, ["--version"], {
      encoding: "utf8",
      env: Object.assign({}, process.env, { BOOST_NO_UPDATE_CHECK: "1" }),
      timeout: 10000,
    });
    if (!out.startsWith("boost")) {
      throw new Error("unexpected output");
    }
    fs.renameSync(temp, target);
  } catch (e) {
    try {
      fs.unlinkSync(temp);
    } catch (ignored) {}
  }
}

useNativeBinary();

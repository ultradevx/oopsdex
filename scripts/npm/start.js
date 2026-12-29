#!/usr/bin/env node
// Starts the program of Oopsdex for this system. npm only installs the package that fits, so
// this works without install scripts.
"use strict";
const { spawn } = require("node:child_process");

const windows = process.platform === "win32";
const system = `${windows ? "windows" : process.platform}-${process.arch}`;
let program;
try {
  program = require.resolve(`oopsdex-${system}/oopsdex${windows ? ".exe" : ""}`);
} catch {
  console.error(`The package oopsdex-${system} isn't installed. Maybe npm left out the optional packages (--omit=optional),
or there is no Oopsdex for this system yet. Other ways to install it: https://oopsdex.ultradevx.dev/install/`);
  process.exit(2);
}

const child = spawn(program, process.argv.slice(2), { stdio: "inherit" });
// Ctrl+C reaches the program too. It decides what happens then, and this waits for it.
process.on("SIGINT", () => {});
for (const signal of ["SIGTERM", "SIGHUP"]) process.on(signal, () => child.kill(signal));
child.on("error", (error) => {
  console.error(`Can't start Oopsdex: ${error.message}`);
  process.exit(2);
});
child.on("exit", (code, signal) => {
  if (!signal) process.exit(code);
  process.removeAllListeners(signal);
  process.kill(process.pid, signal);
});

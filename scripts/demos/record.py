"""Runs the real commands of the demos and keeps what Oopsdex prints, with the timing.

Usage: python3 record.py <oopsdex program> <empty work folder>
Writes scenes.json in the work folder. See README.md.
"""
import json, os, signal, subprocess, sys, threading, time

oopsdex, work = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
os.chdir(work)


def run(*args):
    return subprocess.run([oopsdex, *args], capture_output=True, text=True).stdout.rstrip("\n").split("\n")


scenes = {}

# 1. Explain an error that somebody pastes.
cmd = 'oopsdex explain "SQLSTATE[HY000] [2002] Connection refused"'
out = run("explain", "SQLSTATE[HY000] [2002] Connection refused")
scenes["explain"] = dict(caption="Paste an error. Get the cause and the fix.", cmd=cmd,
                         paste=[cmd.index('"'), len(cmd) - 1], out=[[0.25, line] for line in out], hold=6.5)

# 2. Run a build that fails, because a package isn't installed. npm and Node.js print their
# real output, with the real timing. Only the folder is shortened, so it doesn't show where
# the demo was made.
os.makedirs("shop/scripts")
with open("shop/package.json", "w") as f:
    f.write('{ "name": "shop", "version": "1.0.0", "private": true, "scripts": { "build": "node scripts/build.js" } }\n')
with open("shop/scripts/build.js", "w") as f:
    f.write('const esbuild = require("esbuild");\n\nesbuild.buildSync({ entryPoints: ["src/app.js"], bundle: true, outdir: "dist" });\n')
start, lines = time.time(), []
p = subprocess.Popen([oopsdex, "run", "--", "npm", "run", "build"], cwd="shop", stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
for line in iter(p.stdout.readline, b""):
    lines.append([round(time.time() - start, 2), line.decode().rstrip("\n").replace(os.path.join(work, "shop"), "/home/you/shop")])
p.wait(30)
scenes["run"] = dict(caption="Put it before a command. If it fails, you see why.", cmd="oopsdex run -- npm run build",
                     out=lines, rows=23, hold=7.0, timed=True)  # the real timing, like follow

# 3. Check a small project with one unsafe line.
os.makedirs("shop/src")
with open("shop/src/orders.js", "w") as f:
    f.write("""import express from 'express';
const app = express();

app.get('/orders', async (req, res) => {
  const rows = await db.query("SELECT * FROM orders WHERE user_id=" + req.query.user);
  res.json(rows);
});
""")
scenes["check"] = dict(caption="Check your code for security problems before you ship it.", cmd="oopsdex check shop/",
                       out=[[0.35, line] for line in run("check", "shop")], hold=6.5)

# 4. Follow the log of a Laravel app while it writes new lines. The times are the real ones.
log = "storage/logs/laravel.log"
os.makedirs(os.path.dirname(log))
open(log, "w").close()
start, events = time.time(), []
p = subprocess.Popen([oopsdex, "explain", "--follow", log], stdout=subprocess.PIPE, stderr=subprocess.STDOUT)


def read():
    for line in iter(p.stdout.readline, b""):
        events.append(["out", round(time.time() - start, 2), line.decode().rstrip("\n")])


reader = threading.Thread(target=read, daemon=True)
reader.start()
for at, line in [
    (1.5, "[2026-12-26 11:04:02] local.INFO: GET /orders 200"),
    (3.0, "[2026-12-26 11:04:05] local.ERROR: SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, SQL: select * from `orders`)"),
    (5.5, "[2026-12-26 11:04:09] local.ERROR: SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, SQL: select * from `orders`)"),
    (8.0, "[2026-12-26 11:04:14] local.ERROR: Vite manifest not found at: /var/www/public/build/manifest.json"),
]:
    time.sleep(max(0, at - (time.time() - start)))
    with open(log, "a") as f:
        f.write(line + "\n")
    events.append(["log", round(time.time() - start, 2), line])
time.sleep(2.5)
p.send_signal(signal.SIGINT)
p.wait(5)
reader.join(2)
scenes["follow"] = dict(caption="Keep it running next to your app. Each new error is explained once.",
                        cmd=f"oopsdex explain --follow {log}", logfile=log, rows=21, hold=3.0,
                        out=[[t, s] for kind, t, s in events if kind == "out"],
                        log=[[t, s] for kind, t, s in events if kind == "log"])

for name, s in scenes.items():
    s.setdefault("rows", len(s["out"]) + 2)  # the command, the output and the next prompt
    s["prompt_after"] = name != "follow"
    longest = max([len(s["cmd"]) + 2] + [len(line) for _, line in s["out"]])
    s["width"] = max(860 if name == "follow" else 0, min(980, int(longest * 8.72) + 106))
json.dump(scenes, open("scenes.json", "w"), ensure_ascii=False)

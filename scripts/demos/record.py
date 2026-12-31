"""Runs the real commands of the demos in a terminal, and keeps what Oopsdex prints, with the timing.

Usage: python3 record.py <oopsdex program> <empty work folder>
Writes scenes.json in the work folder. See README.md.
"""
import codecs, fcntl, json, os, pty, select, signal, struct, subprocess, sys, termios, time

oopsdex, work = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
os.chdir(work)
COLUMNS, ROWS = 90, 34

env = {k: v for k, v in os.environ.items() if k != "NO_COLOR"}
env.update(TERM="xterm-256color", COLORTERM="truecolor", NPM_CONFIG_UPDATE_NOTIFIER="false")


def record(*command, folder=".", rows=ROWS, steps=(), end=None):
    """Runs a command, and returns [seconds, text] for everything it prints.

    steps are [seconds, what]: text is typed, and a function is called. The recording stops
    when the command does, or after end seconds.
    """
    pid, fd = pty.fork()
    if pid == 0:
        os.chdir(folder)
        fcntl.ioctl(1, termios.TIOCSWINSZ, struct.pack("HHHH", rows, COLUMNS, 0, 0))
        os.execvpe(command[0], command, env)
    decoder = codecs.getincrementaldecoder("utf-8")("replace")
    start, out, steps = time.time(), [], list(steps)
    while end is None or time.time() - start < end:
        while steps and time.time() - start >= steps[0][0]:
            what = steps.pop(0)[1]
            if callable(what):
                what(pid, time.time() - start)
            else:
                os.write(fd, what.encode())
        if not select.select([fd], [], [], 0.01)[0]:
            continue
        try:
            text = decoder.decode(os.read(fd, 1 << 16))
        except OSError:  # the command has ended
            break
        # The path of the work folder says nothing, and shows where the demo was made.
        out.append([round(time.time() - start, 3), text.replace(os.path.join(work, "shop"), "/home/you/shop")])
    else:
        os.kill(pid, signal.SIGKILL)
    os.waitpid(pid, 0)
    os.close(fd)
    return out


def write(name, text):
    os.makedirs(os.path.dirname(name), exist_ok=True)
    with open(name, "w") as f:
        f.write(text)


scenes = {}

# 1. The start screen: paste an error, and get the answer.
write("start/shop/composer.json", '{ "require": { "laravel/framework": "^12.0" } }\n')
write("start/shop/package.json", '{ "dependencies": { "vue": "^3.5.0" } }\n')
subprocess.run(["git", "init", "-q", "start/shop"], check=True)
error = "SQLSTATE[42S02]: Base table or view not found: 1146 Table 'shop.posts' doesn't exist"
scenes["start"] = dict(caption="Paste an error. Get the cause and the fix.", cmd="oopsdex", hold=6.0,
                       out=record(oopsdex, folder="start/shop", end=4.6,
                                  steps=[[2.4, "\x1b[200~" + error + "\x1b[201~"], [3.9, "\r"]]))

# 2. Run a build that fails, because a package isn't installed.
write("shop/package.json", '{ "name": "shop", "version": "1.0.0", "private": true, "scripts": { "build": "node scripts/build.js" } }\n')
write("shop/scripts/build.js", 'const esbuild = require("esbuild");\n\nesbuild.buildSync({ entryPoints: ["src/app.js"], bundle: true, outdir: "dist" });\n')
scenes["run"] = dict(caption="Put it before a command. If it fails, you see why.", cmd="oopsdex run -- npm run build",
                     out=record(oopsdex, "run", "--", "npm", "run", "build", folder="shop"), hold=7.0, prompt=True)

# 3. Follow the log of a Laravel app while it writes new lines.
log, lines = "storage/logs/laravel.log", []
write(log, "")


def app(line):
    def step(_, now):
        with open(log, "a") as f:
            f.write(line + "\n")
        lines.append([round(now, 2), line])
    return step


scenes["follow"] = dict(caption="Keep it running next to your app. Each new error is explained once.",
                        cmd=f"oopsdex explain --follow {log}", logfile=log, log=lines, rows=ROWS - 5, hold=3.0,
                        out=record(oopsdex, "explain", "--follow", log, rows=ROWS - 5, steps=[
                            [1.0, app("[2026-12-26 11:03:58] local.INFO: Order 1041 created")],
                            [2.5, app("[2026-12-26 11:04:02] local.ERROR: SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, SQL: select * from `orders`)")],
                            [5.5, app("[2026-12-26 11:04:09] local.ERROR: SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, SQL: select * from `orders`)")],
                            [8.0, app("[2026-12-26 11:04:14] local.ERROR: Vite manifest not found at: /var/www/public/build/manifest.json")],
                            [10.5, lambda pid, _: os.kill(pid, signal.SIGINT)],
                        ]))

# 4. Check a small project with one unsafe line.
write("shop/src/orders.js", """import express from 'express';
const app = express();

app.get('/orders', async (req, res) => {
  const rows = await db.query("SELECT * FROM orders WHERE user_id=" + req.query.user);
  res.json(rows);
});
""")
scenes["check"] = dict(caption="Check your code for security problems before you ship it.", cmd="oopsdex check shop/",
                       out=record(oopsdex, "check", "shop"), hold=6.5, prompt=True)

# The GIF of the README shows them in this order: security first, then the errors.
scenes = {name: scenes[name] for name in ["check", "start", "run", "follow"]}
for s in scenes.values():
    s["columns"] = COLUMNS
    s.setdefault("rows", ROWS)
json.dump(scenes, open("scenes.json", "w"), ensure_ascii=False)

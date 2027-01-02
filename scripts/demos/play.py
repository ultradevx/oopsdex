"""Plays one demo in the window of the terminal where it runs: it types a real command into a real shell.

Usage: python3 play.py <scene> <file to write when the demo has ended>
"""
import codecs, fcntl, os, pty, select, signal, struct, sys, termios, time

scene, done = sys.argv[1], sys.argv[2]
home = os.path.expanduser("~")
folder = home + "/shop"
log = "storage/logs/laravel.log"
size = struct.unpack("HHHH", fcntl.ioctl(1, termios.TIOCGWINSZ, b"\0" * 8))


def app(line):
    def step():
        with open(os.path.join(folder, log), "a") as f:
            f.write(line + "\n")
    return step


refused = "local.ERROR: SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, SQL: select * from `orders`)"
error = "SQLSTATE[42S02]: Base table or view not found: 1146 Table 'shop.posts' doesn't exist"
# The command, what happens after it in seconds, and how long the demo goes on after it.
scenes = {
    # Enter opens the list of the problems. Then it goes to the next one.
    "check": ("oopsdex check", [(4.0, "\r"), (8.5, "\x1b[B")], 13.0),
    "start": ("oopsdex", [(2.4, "\x1b[200~" + error + "\x1b[201~"), (3.9, "\r")], 10.5),
    "run": ("oopsdex run -- npm run build", [], 8.5),
    "follow": ("oopsdex explain --follow " + log, [
        (1.0, app("[2026-12-26 11:03:58] local.INFO: Order 1041 created")),
        (2.5, app("[2026-12-26 11:04:02] " + refused)),
        (5.5, app("[2026-12-26 11:04:09] " + refused)),
        (8.0, app("[2026-12-26 11:04:14] local.ERROR: Vite manifest not found at: /var/www/public/build/manifest.json")),
    ], 12.5),
}
command, steps, hold = scenes[scene]
open(os.path.join(folder, log), "w").close()

pid, fd = pty.fork()
if pid == 0:
    os.chdir(folder)
    fcntl.ioctl(1, termios.TIOCSWINSZ, struct.pack("HHHH", *size))
    env = {k: os.environ[k] for k in ("TERM", "LANG", "HOME", "USER", "TMPDIR", "TERM_PROGRAM") if k in os.environ}
    env.update(PATH=os.environ["DEMO_PATH"], ZDOTDIR=os.environ["DEMO_ZSH"], NPM_CONFIG_UPDATE_NOTIFIER="false", LANG="en_US.UTF-8")
    os.execve("/bin/zsh", ["zsh", "-i"], env)

sys.stdout.write("\x1b[H\x1b[2J\x1b[3J")
sys.stdout.flush()
open(done + ".ready", "w").close()
while not os.path.exists(done + ".go"):  # the recorder has begun
    time.sleep(0.02)
start = time.time() + 1.2  # when it begins to type
todo = [(start + 0.06 * i + (0.05 if i % 5 == 0 else 0), c) for i, c in enumerate(command)]
enter = todo[-1][0] + 0.45
todo += [(enter, "\r")] + [(enter + at, what) for at, what in steps]
end = enter + hold
decoder = codecs.getincrementaldecoder("utf-8")("replace")
held = ""  # the name of the person can come in two parts


def say(text, last=False):
    global held
    text = (held + text).replace(home, "/Users/you")
    keep = 0 if last else max((n for n in range(1, len(home)) if text.endswith(home[:n])), default=0)
    held = text[len(text) - keep:] if keep else ""
    sys.stdout.write(text[:len(text) - keep] if keep else text)
    sys.stdout.flush()


while time.time() < end:
    while todo and time.time() >= todo[0][0]:
        what = todo.pop(0)[1]
        what() if callable(what) else os.write(fd, what.encode())
    if select.select([fd], [], [], 0.01)[0]:
        say(decoder.decode(os.read(fd, 1 << 16)))
    elif held:
        say("", last=True)
open(done, "w").close()
time.sleep(3)  # the recorder stops first
os.kill(pid, signal.SIGKILL)

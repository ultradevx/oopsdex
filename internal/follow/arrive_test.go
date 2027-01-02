package follow

import (
	"regexp"
	"strings"
	"testing"
)

var (
	command = Rules{
		From: regexp.MustCompile(`^req\.(?:query|body|params)$`),
		Safe: regexp.MustCompile(`^Number$`),
		Into: regexp.MustCompile(`^(?:cp\.)?exec$`),
	}
	file = Rules{
		From:    command.From,
		Safe:    regexp.MustCompile(`^Number$|\.basename$`),
		Into:    regexp.MustCompile(`^(?:res\.sendFile|fs\.\w+)$`),
		Checked: regexp.MustCompile(`\.startsWith$|\.relative$`),
		Unless:  regexp.MustCompile(`\.sendFile\.root$`),
	}
	address = Rules{
		From:    command.From,
		Safe:    command.Safe,
		Into:    regexp.MustCompile(`^(?:fetch|axios)$|\.redirect$|\.redirect#2$`),
		Before:  regexp.MustCompile(`^(?:https?:)?(?://)?$`),
		Checked: regexp.MustCompile(`\.startsWith$|^URL$`),
	}
)

// "<" marks the lines that must be found, like in TestFound. The others must not be.
func TestWithoutText(t *testing.T) {
	for _, tt := range []struct {
		rules *Rules
		name  string
		code  string
	}{
		{&command, "over several lines", `function a(req) {
			const host = req.query.host;
			const cmd = "ping -c 1 " + host;
			exec(cmd); // <
			cp.exec(req.body.cmd, done); // <
			cp.exec("a", { env: req.query }); }`},
		{&command, "a number, a checked one, and fixed text", `const DIR = "/srv"; function a(req) {
			const n = Number(req.query.n); exec("a " + n);
			const b = req.query.b; if (!allowed.includes(b)) return; exec("a " + b);
			exec("ls " + DIR); }`},
		{&command, "another exec", `function a(req) { /a/.exec(req.query.a); pattern.exec(req.query.a); Users.find(req.query).exec(req.query.a); }`},
		{&command, "any text is no answer", `function a(req) {
			const a = req.query.a; if (typeof a !== "string") return; exec(a); // <
			if (typeof req.query.b === "string") exec(req.query.b); // <
			const c = req.query.c; if (typeof c !== "number") return; exec(c); }`},
		{&command, "one field of an object", `function a(req, user) { user.name = req.body.name; exec(user.command); }`},

		{&file, "a path", `function a(req, res) {
			const name = req.query.name;
			const one = path.join(__dirname, name); res.sendFile(one); // <
			const two = path.resolve("files", name); fs.readFile(two, done); // <
			fs.writeFile("a", name, done);
			for (const f of req.body.files) fs.unlink(f, done); } // <`},
		{&file, "only the last part", `function a(req) { const name = path.basename(req.query.name); fs.readFile("files/" + name, done); }`},
		{&file, "a root", `function a(req, res) {
			const name = req.query.name;
			const options = { maxAge: 1, root: "files" }, typed: Options = { "root": "files" }, other = { maxAge: 1 };
			const more = { ...options, dotfiles: "deny" }, later = {}; later.root = "files";
			res.sendFile(name, { root: "files" });
			res.sendFile(name, { maxAge: 1, root }, (error) => { if (error) next(error); });
			res.sendFile(name, options); res.sendFile(name, typed, next); res.sendFile(name, more); res.sendFile(name, later);
			res.sendFile(name, other); // <
			res.sendFile(name, { maxAge: root }); // <
			res.sendFile(name, (error) => { use({ root: error }); }); // <
			fs.readFile(name, options); } // <`},
		{&file, "a checked path", `function a(req) {
			const one = path.join(root, req.query.a); if (!one.startsWith(root)) return; fs.readFile(one, done);
			const two = path.join(root, req.query.b); const way = path.relative(root, two); if (way[0] === ".") return; fs.readFile(two, done);
			const c = path.join(root, req.query.c); fs.readFile(c, done); // <
			if (c.startsWith(root)) use(c); }`},

		{&address, "the start of an address", "function a(req) {\n" + `
			const url = req.query.url; fetch(url); // <
			const host = req.query.host; fetch("https://" + host + "/status"); // <` + "\n" +
			"const b = `http://${host}`; fetch(b); // <\n" +
			"const c = `https://shop.example/${host}`; fetch(c);\n" +
			"const d = `${BASE}/${host}`; fetch(d);\n" +
			"const e = `${host}/a`; fetch(e); // <\n" + `
			let f = "https://"; f += host; fetch(f); // <
			let g = "https://shop.example/"; g += host; fetch(g);
			fetch("https://".concat(host)); // <
			fetch("https://shop.example/".concat(host));
			fetch(["https://shop.example", host].join("/"));
			fetch([host, "a"].join("/")); // <
			const parts = ["https://shop.example"]; parts.push(host); fetch(parts.join("/"));
			const https = "https://"; fetch(https + host); // <
			fetch("" + host); // <
			fetch(1 + host); fetch(base() + host); }`},
		{&address, "an object", `function a(req) {
			axios({ url: req.query.url }); // <
			axios({ url: "https://shop.example", text: req.query.text, query: req.query.q, params: req.query }); }`},
		{&address, "one of two arguments", `function a(req, res) {
			const to = req.query.to || "/";
			res.redirect(to); // <
			res.redirect(302, to); // <
			res.redirect(302, "/orders/" + to);
			res.redirect("/", 302, to); fetch("/", to);
			res.redirect(to ? "/a" : "/b"); }`},
		{&address, "one of two addresses", `function a(req, res) {
			let to = "/"; if (req.query.to) to = req.query.to; res.redirect(to); // <
			let b = "/orders/"; if (req.query.b) b += req.query.b; res.redirect(b);
			res.redirect(req.query.c ? "/orders/" + req.query.c : req.query.d); } // <`},
		{&address, "checked in another block", `function a(req, res) {
			let to = req.query.to; if (to) { try { to = check(to); } catch (e) { return; } } res.redirect(to);
			let b = req.query.b; if (!b) { b = "/"; } res.redirect(b); } // <`},
		{&address, "an address that is looked at", `function a(req) {
			const url = req.query.url; const u = new URL(url); if (!hosts.has(u.hostname)) return; fetch(url); fetch(u);
			const b = req.query.b; if (!b.startsWith("https://shop.example/")) return; fetch(b);
			const c = req.query.c; fetch(c); } // <`},
	} {
		check(t, tt.name, tt.code, *tt.rules)
	}
}

// A line with a safe text isn't fine if the value reaches the function beside of it.
func TestSafeWithoutText(t *testing.T) {
	for code, want := range map[string]bool{
		`exec("ls " + DIR)`:                           true,
		`exec("ls " + id)`:                            false,
		`exec("ls " + Number(req.query.n))`:           true,
		`exec(req.query.a, "b" + DIR)`:                false,
		`const a = path.join("b" + DIR, req.query.a)`: false,
		`const a = load(req.query.a, "b" + DIR)`:      false,
	} {
		r, ok := JavaScript([]byte("const DIR = 'a';\nfunction a(req, id) {\n"+code+"\n}"), command)
		if !ok || r.Safe[3] != want {
			t.Errorf("%s: safe is %v (%v), want %v", code, r.Safe[3], ok, want)
		}
	}
}

func TestFastWithoutText(t *testing.T) {
	everything := address
	everything.Unless = regexp.MustCompile(`\.root$`)
	const size = 1 << 19
	for _, tt := range []struct{ start, again, end string }{
		{"a = { ", "b: c, ", "}; fetch(req.query.a, a)"}, {"", "fetch(req.query.a, a); ", "a = { b: c }"}, {"let a = req.query.a; ", "a += 'b'; ", "fetch(a)"},
		{"let a = 'b'; ", "a += a; ", "fetch(a)"}, {"a = {", "...a, ", "}"}, {"", "a = { ...a }; ", "fetch(req.query.a, a)"}, {"fetch(req.query.a, ", "a, ", "b)"},
		{"fetch(", "'a' + ", "req.query.a)"}, {"", "a.startsWith(a, b); ", ""}, {"", "typeof a === 'string' || ", "a"}, {"typeof a", ".b", " === 'string'"},
	} {
		code := tt.start + strings.Repeat(tt.again, size/len(tt.again)) + tt.end
		fast(t, tt.start+tt.again, code, everything)
	}
}

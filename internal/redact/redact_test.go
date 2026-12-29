package redact

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

func load(t *testing.T) ([]handbook.Entry, []handbook.Check) {
	t.Helper()
	entries, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return entries, checks
}

func TestLine(t *testing.T) {
	_, checks := load(t)
	for _, tt := range []struct{ in, want string }{
		// secrets with a name, or with a shape that is known
		{"password=Winter2024", "password=" + Hidden},
		{`{"user":"ana","api_key":"9c1d7e3b4a5f6c8d9e0f"}`, `{"user":"ana","api_key":` + Hidden + `}`},
		{"Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.c2lnbmF0dXJl", "Authorization: Bearer " + Hidden},
		{"STRIPE_SECRET_KEY=sk_" + "live_51HxAbCdEfGhIjKlMnOpQrStUv", "STRIPE_SECRET_KEY=" + Hidden},
		{"key: AKIA0123456789ABCDEF", "key: " + Hidden},
		{"DATABASE_URL=postgresql://shop:Winter2024@10.0.0.5:5432/shop", "DATABASE_URL=postgresql://shop:" + Hidden + "@10.0.0.5:5432/shop"},
		{"GET /reset?token=8f2a9c1d7e3b4a5f6c8d HTTP/1.1", "GET /reset?token=" + Hidden + " HTTP/1.1"},
		// personal data
		{"Login failed for Ana.Lopez@gmail.com", "Login failed for [email-1]"},
		{"GET /?email=ana%40shop.io", "GET /?email=[email-1]"},
		{"from 85.12.34.56 and 2a02:8109:9a00:1234::42", "from [ip-1] and [ip-2]"},
		{"open '/home/analopez/shop/.env'", "open '/home/[user]/shop/.env'"},
		{`at C:\Users\AnaLopez\shop\server.js:12:5`, `at C:\Users\[user]\shop\server.js:12:5`},
		{`"path": "C:\\Users\\AnaLopez\\shop"`, `"path": "C:\\Users\\[user]\\shop"`},
		{"/Users/ana/Library/Logs", "/Users/[user]/Library/Logs"},
		// what stays, because it isn't personal or helps to find the error
		{"Connection refused (Host: 127.0.0.1, 10.0.0.5, 192.168.1.20, 172.16.0.3, ::1)", "Connection refused (Host: 127.0.0.1, 10.0.0.5, 192.168.1.20, 172.16.0.3, ::1)"},
		{"listen EADDRINUSE: address already in use :::3000 at 11:04:02", "listen EADDRINUSE: address already in use :::3000 at 11:04:02"},
		{"Mozilla/5.0 Chrome/120.0.6099.109 Safari/537.36 v1.2.3.4", "Mozilla/5.0 Chrome/120.0.6099.109 Safari/537.36 v1.2.3.4"},
		{"git@github.com: Permission denied (publickey).", "git@github.com: Permission denied (publickey)."},
		{"mail ana@example.com or bob@shop.test", "mail ana@example.com or bob@shop.test"},
		{"clone https://ana@gitlab.com/shop.git", "clone https://ana@gitlab.com/shop.git"},
		{"C:\\Users\\Public\\Desktop and /home/[user]/x", "C:\\Users\\Public\\Desktop and /home/[user]/x"},
		{"version 1.2.3 of 10.0.0.0/8", "version 1.2.3 of 10.0.0.0/8"},
		{"charged with sk_" + "live_51HxAbCdEfGhIjKlMnOpQrStUv today", "charged with " + Hidden + " today"},
		{"GET /reset/8f2a9c1d7e3b4a5f6c8d9e0f1a2b3c4d5e6f HTTP/1.1", "GET /reset/" + Hidden + " HTTP/1.1"},
		{"Error: connect ECONNREFUSED ::1:3306 in std::fmt::Display", "Error: connect ECONNREFUSED ::1:3306 in std::fmt::Display"},
		{"JsonWebTokenError: jwt malformed, TokenExpiredError: jwt expired", "JsonWebTokenError: jwt malformed, TokenExpiredError: jwt expired"},
		{"password=short and a later short", "password=" + Hidden + " and a later short"},
		{"Authorization: Bearer", "Authorization: Bearer"},
		{"Access denied for user 'shop'@'10.0.0.5' (using password: YES)", "Access denied for user 'shop'@'10.0.0.5' (using password: YES)"},
		{"Cookie: laravel_session=eyJpdiI6Ik1qQ3pNRE01TkRVeE1qQXdNVFkzTnc9PSJ9; theme=dark", "Cookie: laravel_session=" + Hidden + "; theme=" + Hidden},
	} {
		if got := New(checks).Line(tt.in); got != tt.want {
			t.Errorf("Line(%q)\n got %q\nwant %q", tt.in, got, tt.want)
		}
	}
}

// mixedLog has one line for each way in which a secret or personal data gets into a log.
// Each line is tried alone, because a secret that was found once is hidden in later lines too.
var mixedLog = []struct{ in, want string }{
	// every cookie, not only the first one
	{"Cookie: _ga=GA1.2.3; connect.sid=s%3AabcDEF123456.sig; remember_me=9c1d7e3b4a5f6c8d9e0f", "Cookie: _ga=[hidden]; connect.sid=[hidden]; remember_me=[hidden]"},
	{"> cookie: theme=dark; laravel_session=abcdefgh12345678", "> cookie: theme=[hidden]; laravel_session=[hidden]"},
	{"curl -H 'Cookie: a=1; b=zz11' -H 'Accept: text/html' https://shop.io", "curl -H 'Cookie: a=[hidden]; b=[hidden]' -H 'Accept: text/html' https://shop.io"},
	{"Set-Cookie: connect.sid=s%3Aabc; Path=/; Expires=Wed, 21 Oct 2026 07:28:00 GMT; HttpOnly, rm=qq22; Path=/",
		"Set-Cookie: connect.sid=[hidden]; Path=/; Expires=Wed, 21 Oct 2026 07:28:00 GMT; HttpOnly, rm=[hidden]; Path=/"},
	{"session_cookie: Zx9qLm2vTr7wKp==", "session_cookie: [hidden]"},
	{`"Cookie":["a=b; sid=zz11"],"Host":["shop.io"]`, `"Cookie":["a=[hidden]; sid=[hidden]"],"Host":["shop.io"]`},
	{"map[Set-Cookie:[sid=zz11; Path=/; HttpOnly rm=qq22; Path=/]]", "map[Set-Cookie:[sid=[hidden]; Path=/; HttpOnly rm=[hidden]; Path=/]]"},
	{"'set-cookie': [ 'sid=zz11; Path=/', 'rm=qq22; Path=/' ]", "'set-cookie': [ 'sid=[hidden]; Path=/', 'rm=[hidden]; Path=/' ]"},
	{"    'sid=s%3Azz11; Path=/; HttpOnly; SameSite=Lax',", "    'sid=[hidden]; Path=/; HttpOnly; SameSite=Lax',"},
	{"curl https://shop.io -b 'theme=dark; sid=zz11' -v", "curl https://shop.io -b 'theme=[hidden]; sid=[hidden]' -v"},
	{"Set-Cookie: a=b password=Winter2024", "Set-Cookie: a=[hidden] password=[hidden]"},
	// each kind of login
	{"Authorization: token 0123456789abcdef0123456789abcdef01234567", "Authorization: token [hidden]"},
	{"Authorization: Bearer s3cr3t", "Authorization: Bearer [hidden]"},
	{"Proxy-Authorization: Basic YW5hOnB3", "Proxy-Authorization: Basic [hidden]"},
	{"Authorization: ApiKey bXlfaWQ6bXlfYXBpX2tleQ== HTTP/1.1", "Authorization: ApiKey [hidden] HTTP/1.1"},
	{"Authorization: Shop1 bXlfaWQ6bXlf", "Authorization: [hidden]"},
	{`Authorization: Bearer "s3cr3t"`, `Authorization: Bearer "[hidden]"`},
	{"Authorization: Bearer: s3cr3t", "Authorization: Bearer: [hidden]"},
	{`{"Authorization": ["Bearer s3cr3t"], "Host": ["shop.io"]}`, `{"Authorization": ["Bearer [hidden]"], "Host": ["shop.io"]}`},
	{"map[Authorization:[Bearer ey" + "JhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.Zx9qLm2vTr7wKp]]", "map[Authorization:[Bearer [hidden]]]"},
	{`Authorization: Digest username="ana", nonce="abc", response="6629fae49393a053" -- 401`, "Authorization: Digest [hidden] -- 401"},
	{`curl -H "Authorization: token abcd1234" -v failed: 401`, `curl -H "Authorization: token [hidden]" -v failed: 401`},
	{"map[Authorization:[Bearer s3cr3t] Cookie:[a=1; b=2]]", "map[Authorization:[Bearer [hidden]] Cookie:[a=[hidden]; b=[hidden]]]"},
	// names that end with a short word
	{"DB_PASS=Winter2024", "DB_PASS=[hidden]"},
	{"SMTP_PASS=hunter", "SMTP_PASS=[hidden]"},
	{"REDIS_AUTH=hunter22", "REDIS_AUTH=[hidden]"},
	{"RAILS_MASTER_KEY=0123456789abcdef0123456789abcdef", "RAILS_MASTER_KEY=[hidden]"},
	{"SIGNING_KEY=abcd1234efgh5678ijkl", "SIGNING_KEY=[hidden]"},
	{"X-Auth-Key: abcd1234efgh5678", "X-Auth-Key: [hidden]"},
	{"AccountName=shop;AccountKey=Zm9vYmFyMTIzNDU2Nzg5MA==;EndpointSuffix=core.windows.net", "AccountName=shop;AccountKey=[hidden];EndpointSuffix=core.windows.net"},
	{"session=abcdefgh12345678 sid=abcdefgh12345679", "session=[hidden] sid=[hidden]"},
	{"user=ana pass=winter", "user=ana pass=[hidden]"},
	{"pin: 1234", "pin: [hidden]"},
	{"recovery_code: 12ab-34cd", "recovery_code: [hidden]"},
	{"card number: 4111 1111 1111 1111 was declined", "card number: [hidden] was declined"},
	// passwords with signs
	{"DB_PASSWORD=P@ss,w0rd!x", "DB_PASSWORD=[hidden]"},
	{"DB_PASSWORD=Pa$$w0rd&more", "DB_PASSWORD=[hidden]"},
	{"DB_PASSWORD=pa(ss)word", "DB_PASSWORD=[hidden]"},
	{"export DB_PASSWORD=abc;d=ef next", "export DB_PASSWORD=[hidden] next"},
	{"DB_PASSWORD=(Tq9;Zr4&L\"m2=Xw8", "DB_PASSWORD=[hidden]"},
	{"password: k(Tq9;Zr4&Lm2,Xw8", "password: [hidden]"},
	{"password: 'it''s secret'", "password: [hidden]"},
	{"Server=db;Password=a,b(c!9;User Id=sa", "Server=db;Password=[hidden];User Id=sa"},
	{"name=ana&password=Winter2024!&city=Erbil", "name=ana&password=[hidden]&city=Erbil"},
	{"connect(host=db, password=ab,cd9!x, port=5432)", "connect(host=db, password=[hidden], port=5432)"},
	{`{"text":"the password=abc","level":"error"}`, `{"text":"the password=[hidden]","level":"error"}`},
	{"token = sign(user, key)", "token = [hidden](user, key)"},
	// known shapes
	{"npm npm" + "_abcdefghijklmnopqrstuvwxyz0123456789", "npm [hidden]"},
	{"pypi pypi" + "-AgEIcHlwaS5vcmcCJDAwMDAwMDAwLTAwMDAtMDAwMC0w", "pypi [hidden]"},
	{"mail SG" + ".abcdefghijklmnopqrstuv.abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG", "mail [hidden]"},
	{"cloud dop" + "_v1_" + strings.Repeat("0123456789abcdef", 4), "cloud [hidden]"},
	{"model hf" + "_abcdefghijklmnopqrstuvwxyzABCDEFGH", "model [hidden]"},
	{"vault hvs" + ".CAESIabcdefghijklmnopqrstuvwxyz", "vault [hidden]"},
	{"sms SK" + "0123456789abcdef0123456789abcdef", "sms [hidden]"},
	{"POST https://hooks.slack.com/" + "services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXXXXXX 404", "POST https://hooks.slack.com/services/[hidden] 404"},
	{"path=/services/T00000000/B00000000/" + "XXXXXXXXXXXXXXXXXXXXXXXX status=404", "path=/services/[hidden] status=404"},
	// command lines and encoded forms
	{"mysql -u root -pWinter2024 shop", "mysql -u root -p[hidden] shop"},
	{"app --password Winter2024 --verbose", "app --password [hidden] --verbose"},
	{"app --user ana --password winter --verbose", "app --user ana --password [hidden] --verbose"},
	{"app --token abcdefgh12345678", "app --token [hidden]"},
	{"curl -u ana:Winter2024 https://api.shop.io/v1", "curl -u ana:[hidden] https://api.shop.io/v1"},
	{"curl -sSu ana:Winter2024 https://api.shop.io/v1", "curl -sSu ana:[hidden] https://api.shop.io/v1"},
	{"Command '['mysqldump', '-u', 'root', '-pWinter2024', 'shop']' failed", "Command '['mysqldump', '-u', 'root', '-p[hidden]', 'shop']' failed"},
	{`CMD ["app", "--password", "Winter2024"]`, `CMD ["app", "--password", "[hidden]"]`},
	{`curl --user "ana:Win ter!24" https://api.shop.io/v1`, `curl --user "ana:[hidden]" https://api.shop.io/v1`},
	{"app -cookie Authorization: token Zx9qLm2vTr7wKp", "app -cookie Authorization: token [hidden]"},
	{"basic authorization: token Zx9qLm2vTr7wKp", "basic authorization: token [hidden]"},
	{"docker login -u ana -p Winter2024 registry.shop.io", "docker login -u ana -p [hidden] registry.shop.io"},
	{"sshpass -p Winter2024 ssh ana@host", "sshpass -p [hidden] ssh ana@host"},
	{"POST /login body=user%3Dana%26password%3DWinter2024%26city%3DErbil", "POST /login body=user%3Dana%26password%3D[hidden]%26city%3DErbil"},
	// personal data
	{"GET http://85.12.34.56/admin HTTP/1.1", "GET http://[ip-1]/admin HTTP/1.1"},
	{"Accepted connection from /85.12.34.56:51234", "Accepted connection from /[ip-1]:51234"},
	{"Connection refused: api.shop.io/85.12.34.56:443", "Connection refused: api.shop.io/[ip-1]:443"},
	{"85.12.34.56 and ip-85.12.34.56", "[ip-1] and ip-[ip-1]"},
	{"range 85.12.34.56-85.12.34.56", "range [ip-1]-[ip-1]"},
	{`at C:\Users\Ana Lopez\AppData\app.js:3`, `at C:\Users\[user]\AppData\app.js:3`},
	{`C:\Users\Ana Lopez> npm start`, `C:\Users\[user]> npm start`},
	{"open /Users/Ana Lopez/Library/Logs", "open /Users/[user]/Library/Logs"},
	{"open /Users/ana and /Users/bob/x or src/app.js", "open /Users/[user] and /Users/[user]/x or src/app.js"},
	{"ana.lopez+shop@mail.shop.co.uk, ana.lopez%2Bshop%40mail.shop.co.uk, email%3Dana.lopez%2Bshop%40mail.shop.co.uk", "[email-1], [email-1], email%3D[email-1]"},
}

func TestMixedLog(t *testing.T) {
	_, checks := load(t)
	all := New(checks)
	for _, tt := range mixedLog {
		if got := New(checks).Line(tt.in); got != tt.want {
			t.Errorf("Line(%q)\n got %q\nwant %q", tt.in, got, tt.want)
		}
		all.Line(tt.in)
	}
	if all.Counts.IPs != 1 || all.Counts.Emails != 1 {
		t.Errorf("one visitor has more than one name: %+v", all.Counts)
	}
}

// TestCleanLog has a log without any secret. Everything in it can be the clue to the error.
func TestCleanLog(t *testing.T) {
	_, checks := load(t)
	r := New(checks)
	for _, line := range strings.Split(cleanLog, "\n") {
		if got := r.Line(line); got != line {
			t.Errorf("changed\n%q to\n%q", line, got)
		}
	}
	if r.Counts != (Counts{}) {
		t.Errorf("counts: %+v", r.Counts)
	}
}

const cleanLog = `GET https://shop.io/services/TEXTILES/list 200, src/services/Teams.js:12:5 and /services/payments/42
[2026-12-28 10:04:07] production.ERROR: SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, Host: 10.0.0.5, Port: 3306, SQL: select * from users where id = 5 limit 1)
#0 /var/www/shop/vendor/laravel/framework/src/Illuminate/Foundation/Http/Middleware/VerifyCsrfToken.php(88): Illuminate\Foundation\Http\Middleware\VerifyCsrfToken->handle(Object(Illuminate\Http\Request), Object(Closure))
Call to undefined method App\Models\PersonalAccessToken::find()
    at verifyToken (/app/src/auth/token.js:12:5)
/app/src/auth/token.js:12:5
    at Module._compile (node:internal/modules/cjs/loader:1554:14)
JsonWebTokenError: jwt malformed
if (token === undefined) throw
TokenExpiredError: jwt expired at 2026-12-27T10:04:05.000Z
Exception in thread "main" java.lang.NullPointerException: Cannot invoke "com.shop.Session.getId()" because "session" is null
	at com.shop.auth.SessionFilter.doFilter(SessionFilter.java:42)
thread 'main' panicked at src/key.rs:12:5: called Option::unwrap() on a None value
jsonwebtoken::errors::Error: InvalidToken
Could not load file or assembly 'Newtonsoft.Json, Version=13.0.0.0, Culture=neutral, PublicKeyToken=30ad4fe6b2a6aeed' or one of its dependencies.
ERROR: No matching distribution found for types-requests==2.31.0.6
nginx/1.25.3.1 started with openssl-3.0.2.15.jar, release v1.2.3.4, version 5.6.7.8
postgresql@14-main.service: Failed with result 'exit-code'.
user@1000.service: Main process exited, code=killed, status=9/KILL
systemd-logind[812]: New session 42 of user root.
GET /assets/icon@2x.png 404, GET /assets/logo@3x.webp 404, GET /users/5 500
npm error notarget No matching version found for react@18.2.0-rc.next
npm error peer "jsonwebtoken": "^9.0.2" from passport-jwt@4.0.1
ERROR: Cannot install PyJWT==2.7.0 and flask-jwt==0.3.2
Unpacking libmhash2 (0.9.9.9-9build3) over libclucene (2.3.3.4+dfsg-1) ...
npm error 404  'left-pad@1.3.0-beta.two' is not in this registry.
/app/node_modules/.pnpm/express@4.18.2/node_modules/express/lib/router/index.js:284
ERROR 1062 (23000): Duplicate entry 'ana' for key 'users.users_email_unique'
DETAIL:  Key (id)=(1042) already exists.
Failed to open the referenced table 'orders', foreign key: orders_user_id_foreign_2024
primary_key=7f3c2a9b1d4e5f60718293a4 cache_key: products_page_2_utf8mb4 monkey=7f3c2a9b1d4e5f60718293a4
ERROR 1045 (28000): Access denied for user 'root'@'localhost' (using password: YES)
commit 9fceb02d0ae598e95dc970b74767f19372d61af8
sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
request_id=0b7e9f0e-6f1c-4d0c-9d7a-2f9f1c0a7b11 took 12ms
key: 0b7e9f0e-6f1c-4d0c-9d7a-2f9f1c0a7b11 not in cache
--- PASS: TestIPv4Parse (0.00s)
pass: test_login_2
pass: 12, fail: 1, pass=98% first pass: 12ms
auth: failed for user root, auth=basic, SMTP_AUTH=login
SSH_KEY=/etc/ssl/id_ed25519 pin: 13
unknown option --password given, use --token to log in
error: the following arguments are required: --token
  --password string   the password, or --password $DB_PASSWORD
mysql -p shop
docker run -p 8080:80 nginx
docker login failed: no basic auth credentials
Authorization: Bearer token is missing
Authorization: token expired
Authorization: Bearer undefined
Authorization: Bearer ${API_TOKEN}
Authorization: Bearer <token>
usage: app [--password PASSWORD] [--token TOKEN]
usage: app --token <token> or --password <password>
example: {{"Authorization", "Bearer <token>"}},
next: {{"id", ""}},
curl -b cookies.txt -c cookies.txt https://shop.io
state=ready; path=/tmp/a, mode=1; expires=3600
inet 10.0.0.5 netmask 255.255.255.0, route 10.0.0.0/255.255.0.0`

// A default login like postgres:postgres must not change every line about the database.
func TestShortPasswordInLink(t *testing.T) {
	_, checks := load(t)
	r := New(checks)
	for _, tt := range []struct{ in, want string }{
		{"DATABASE_URL=postgres://postgres:postgres@db:5432/shop", "DATABASE_URL=postgres://postgres:[hidden]@db:5432/shop"},
		{`FATAL: role "postgres" does not exist, is postgresql running?`, `FATAL: role "postgres" does not exist, is postgresql running?`},
		{"mysql://root:root@10.0.0.5/app", "mysql://root:[hidden]@10.0.0.5/app"},
		{"chroot: cannot change root directory to '/srv/root'", "chroot: cannot change root directory to '/srv/root'"},
		{"GET /api/items?auth=true&key=name HTTP/1.1", "GET /api/items?auth=true&key=[hidden] HTTP/1.1"},
		{"sorted by name, truename=true", "sorted by name, truename=true"},
		// A real password is still hidden everywhere, but a word only as a whole word.
		{"redis://ana:sunshine@cache:6379", "redis://ana:[hidden]@cache:6379"},
		{"wrong password sunshine, x=%3Dsunshine, sunshines", "wrong password [hidden], x=%3D[hidden], sunshines"},
		{"password=Winter2024", "password=[hidden]"},
		{"login failed: Winter2024 is wrong", "login failed: [hidden] is wrong"},
	} {
		if got := r.Line(tt.in); got != tt.want {
			t.Errorf("Line(%q)\n got %q\nwant %q", tt.in, got, tt.want)
		}
	}
}

// Only 500 secrets are remembered. One that comes again and again must not take all of them.
func TestSameSecretAgain(t *testing.T) {
	r := New(nil)
	for range 600 {
		r.Line("password=Winter2024")
	}
	r.Line("password=Summer2025")
	if got, want := r.Line("Summer2025 is wrong"), Hidden+" is wrong"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSameValueSamePlaceholder(t *testing.T) {
	_, checks := load(t)
	r := New(checks)
	lines := []string{
		"ana@shop.io from 85.12.34.56",
		"bob@shop.io from 85.12.34.57",
		"ANA@shop.io from 85.12.34.56 with api_key=9c1d7e3b4a5f6c8d9e0f",
		"9c1d7e3b4a5f6c8d9e0f again, without a name",
	}
	var got []string
	for _, l := range lines {
		got = append(got, r.Line(l))
	}
	want := []string{
		"[email-1] from [ip-1]",
		"[email-2] from [ip-2]",
		"[email-1] from [ip-1] with api_key=" + Hidden,
		Hidden + " again, without a name",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if r.Counts != (Counts{Secrets: 2, Emails: 2, IPs: 2}) {
		t.Errorf("counts: %+v", r.Counts)
	}
}

func TestPrivateKey(t *testing.T) {
	_, checks := load(t)
	r := New(checks)
	lines := []string{
		"key: -----BEGIN RSA PRIVATE KEY-----",
		"MIIEowIBAAKCAQEAvX7hZp1A2b3c4d5e6f7g8h9i0j",
		"k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6A7B8C9D0E1F",
		"-----END RSA PRIVATE KEY----- loaded from 85.12.34.56",
		"after the key",
	}
	var got []string
	for _, l := range lines {
		got = append(got, r.Line(l))
	}
	want := []string{"key: " + Hidden, Hidden, Hidden, Hidden + " loaded from [ip-1]", "after the key"}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if r.Counts.Secrets != 1 {
		t.Errorf("a key is one secret: %+v", r.Counts)
	}
}

func TestPGPKey(t *testing.T) {
	r := New(nil)
	for _, line := range []string{"-----BEGIN PGP " + "PRIVATE KEY BLOCK-----", "", "lQOYBGNabc", "-----END PGP " + "PRIVATE KEY BLOCK-----"} {
		if got := r.Line(line); got != Hidden {
			t.Errorf("%q became %q", line, got)
		}
	}
	if got := r.Line("after the key"); got != "after the key" || r.Counts.Secrets != 1 {
		t.Errorf("got %q, %+v", got, r.Counts)
	}
}

// TestExplainsTheSame makes sure that hiding never breaks the explanation: each example of
// the handbook must be explained the same way after redact as before.
func TestExplainsTheSame(t *testing.T) {
	entries, checks := load(t)
	ids := func(text string) []string {
		report, err := explain.Text(text, entries)
		if err != nil {
			t.Fatal(err)
		}
		var list []string
		for _, f := range report.Findings {
			list = append(list, f.Entry.ID)
		}
		return list
	}
	count := 0
	for _, e := range entries {
		for _, example := range e.Examples {
			before, after := ids(example), ids(New(checks).Line(example))
			if !slices.Equal(before, after) {
				t.Errorf("%s: explained as %v before redact, and as %v after it\n%s\n%s", e.ID, before, after, example, New(checks).Line(example))
			}
			count++
		}
	}
	if count < 300 {
		t.Errorf("only %d examples were tried", count)
	}
}

func TestKeepsOtherText(t *testing.T) {
	_, checks := load(t)
	for _, line := range []string{
		"",
		"[2026-12-27 10:04:02] production.ERROR: SQLSTATE[HY000] [2002] Connection refused",
		"npm error code ERESOLVE",
		strings.Repeat("all is fine here ", 100),
		"Ünïcödé and émojis 🎉 stay",
	} {
		if got := New(checks).Line(line); got != line {
			t.Errorf("changed %q to %q", line, got)
		}
	}
}

func BenchmarkLine(b *testing.B) {
	entries, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		b.Fatal(err)
	}
	r := New(entries)
	line := "[2026-12-27 10:04:05] production.INFO: GET /orders/42 200 from 85.12.34.56 user=ana@shop.io took 12ms"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Line(line)
	}
}

// Found by FuzzSecrets: the first name took the second one as its value, and the secret
// stayed.
func TestNameAsValue(t *testing.T) {
	for _, line := range []string{
		"pAsswd= DB_PASSWORD: Zx9qLm2vTr7wKp",
		"password: token= password: Zx9qLm2vTr7wKp",
	} {
		if got := New(nil).Line(line); strings.Contains(got, "Zx9qLm2vTr7wKp") {
			t.Errorf("%q became %q", line, got)
		}
	}
}

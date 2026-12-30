# Go prints a variable as HTML without escaping it (XSS)

Tested on 2026-12-30 with Go 1.27.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write main.go <<'E'
package main

import (
	"html/template"
	"net/http"
	"os"
)

var search = template.Must(template.New("search").Parse("<p>You searched for: {{.}}</p>\n"))

func main() {
	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.FormValue("q")
		search.Execute(w, template.HTML(q))
	})
	panic(http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), nil))
}
E
````

## 2. Attack it
````sh
start_go
page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
````

The attack works:
````text
<p>You searched for: <script>steal()</script></p>
````

## 3. What Oopsdex finds
````text
main.go:14
  search.Execute(w, template.HTML(q))
````

## 4. Step 1 of the fix

> 1. Pass the normal string. `html/template` then escapes it for you.

````sh
sed -i 's/template.HTML(q)/q/' main.go
````

Ran with Go 1.27.5.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<p>You searched for: &lt;script&gt;steal()&lt;/script&gt;</p>
````

## 5. Step 2 of the fix

> 2. If the text must contain HTML, clean it first, for example with the
>    `bluemonday` package.

````sh
go get github.com/microcosm-cc/bluemonday@latest
sed -i -e 's/template.HTML(q)/template.HTML(bluemonday.UGCPolicy().Sanitize(q))/' \
  -e 's|^\t"os"$|&\n\n\t"github.com/microcosm-cc/bluemonday"|' main.go
````

Ran with Go 1.27.5, github.com/microcosm-cc/bluemonday 1.0.27.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<p>You searched for: </p>
````

# A Go variable is put into a shell command

Tested on 2026-12-30 with Go 1.27.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
echo 'Hello robots' > robots.txt
echo 'API_KEY=my-secret-key' > .env
write main.go <<'E'
package main

import (
	"net/http"
	"os"
	"os/exec"
)

func main() {
	http.HandleFunc("/size", func(w http.ResponseWriter, r *http.Request) {
		file := r.FormValue("file")
		size, err := exec.Command("sh", "-c", "wc -c "+file).Output()
		if err != nil {
			http.Error(w, "There is no such file", 404)
			return
		}
		w.Write(size)
	})
	panic(http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), nil))
}
E
````

## 2. Attack it
````sh
start_go
page /size --get --data-urlencode 'file=robots.txt; cat .env' | shows my-secret-key
````

The attack works:
````text
13 robots.txt
API_KEY=my-secret-key
````

## 3. What Oopsdex finds
````text
main.go:12
  size, err := exec.Command("sh", "-c", "wc -c "+file).Output()
````

## 4. Step 1 of the fix

> 1. Start the program directly, with each part as its own argument. No shell
>    reads them then: `exec.Command("ping", "-c", "1", host)`

````sh
# After "--", wc doesn't read a name like "--help" as an option.
sed -i 's/exec.Command(.*)\.Output/exec.Command("wc", "-c", "--", file).Output/' main.go
````

Ran with Go 1.27.5.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
There is no such file
````

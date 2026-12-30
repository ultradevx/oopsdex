# A visitor may be able to choose which file Go opens

Tested on 2026-12-30 with Go 1.27.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
mkdir uploads
echo 'A photo of a cat' > uploads/cat.txt
echo 'API_KEY=my-secret-key' > .env
write main.go <<'E'
package main

import (
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile("uploads/" + r.FormValue("name"))
		if err != nil {
			http.Error(w, "There is no such file", 404)
			return
		}
		w.Write(data)
	})
	panic(http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), nil))
}
E
````

## 2. Attack it
````sh
start_go
page '/file?name=../.env' | shows my-secret-key
````

The attack works:
````text
API_KEY=my-secret-key
````

## 3. What Oopsdex finds
````text
main.go:10
  data, err := os.ReadFile("uploads/" + r.FormValue("name"))
````

## 4. Step 1 of the fix

> 1. Open files through `os.Root` (Go 1.24 and newer), which can't leave its
>    folder:
>    ```go
>    root, err := os.OpenRoot("uploads")
>    file, err := root.Open(r.FormValue("name"))
>    ```

````sh
write main.go <<'E'
package main

import (
	"io"
	"net/http"
	"os"
)

func main() {
	root, err := os.OpenRoot("uploads")
	if err != nil {
		panic(err)
	}
	http.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		file, err := root.Open(r.FormValue("name"))
		if err != nil {
			http.Error(w, "There is no such file", 404)
			return
		}
		defer file.Close()
		io.Copy(w, file)
	})
	panic(http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), nil))
}
E
````

Ran with Go 1.27.5.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
There is no such file
````

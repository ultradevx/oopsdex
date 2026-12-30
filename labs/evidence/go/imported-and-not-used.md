# A Go file imports a package that it doesn't use

Tested on 2026-12-30 with Go 1.27.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write main.go <<'E'
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Welcome")
}
E
````

## 2. Run the app
````sh
go run .
````

It fails with the real error:
````text
# shop
./main.go:5:2: "os" imported and not used
````

## 3. What Oopsdex says
````text
❌ A Go file imports a package that it doesn't use
   "os" imported and not used
````

## 4. Step 1 of the fix

> 1. Delete the line with this import. The error shows the file and the line.

````sh
sed -i '/"os"/d' main.go
````

Ran with Go 1.27.5.
The error is gone:
````text
Welcome
````

## 5. Step 2 of the fix

> 2. Or let a tool do it. It also adds imports that are missing:
>    `go run golang.org/x/tools/cmd/goimports@latest -w .`
>    Most editors with Go support do this each time you save.

````sh
go run golang.org/x/tools/cmd/goimports@latest -w .
````

Ran with Go 1.27.5.
The error is gone:
````text
Welcome
````

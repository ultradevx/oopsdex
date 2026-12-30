# Go doesn't check who it is talking to

Tested on 2026-12-30 with Go 1.27.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
add_banks
# This program sends our password to the bank.
write main.go <<'E'
package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

func main() {
	client := http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}}
	answer, err := client.PostForm("https://127.0.0.1:"+os.Getenv("PORT"), url.Values{"password": {"my-password"}})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer answer.Body.Close()
	io.Copy(os.Stdout, answer.Body)
}
E
````

## 2. Attack it
````sh
# Somebody else answers instead of the bank, with their own certificate.
serve env -C impostor ../bank/server
go run . | shows 'impostor got the password my-password'
````

The attack works:
````text
impostor got the password my-password
````

## 3. What Oopsdex finds
````text
main.go:14
  TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
````

## 4. Step 2 of the fix

> 2. If the other server uses your company's own certificate, trust only that one:
>    add it with `pool.AppendCertsFromPEM(pem)` and set `RootCAs: pool`.

````sh
sed -i 's/InsecureSkipVerify: true/RootCAs: onlyOurBank()/' main.go
write trust.go <<'E'
package main

import (
	"crypto/x509"
	"os"
)

func onlyOurBank() *x509.CertPool {
	pem, err := os.ReadFile("real-bank/cert.pem")
	if err != nil {
		panic(err)
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(pem)
	return pool
}
E
````

Ran with Go 1.27.5.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
exit status 1
Post "https://127.0.0.1:26912": tls: failed to verify certificate: x509: certificate signed by unknown authority (possibly because of "x509: invalid signature: parent certificate cannot sign this kind of certificate" whi
````

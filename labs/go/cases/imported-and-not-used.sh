entry=go/imported-and-not-used

cause() {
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
}

try() {
  go run .
}

fix_1() {
  sed -i '/"os"/d' main.go
}

fix_2() {
  go run golang.org/x/tools/cmd/goimports@latest -w .
}

entry=go/nil-map

cause() {
  write main.go <<'E'
  package main

  import "fmt"

  func main() {
  	var prices map[string]int
  	prices["apple"] = 2
  	fmt.Println(prices)
  }
E
}

try() {
  go run .
}

works() {
  go run . | shows 'map[apple:2]'
}

fix_2() {
  sed -i 's/var prices map\[string\]int/prices := make(map[string]int)/' main.go
}

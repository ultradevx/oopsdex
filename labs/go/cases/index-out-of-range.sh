entry=go/index-out-of-range

cause() {
  write main.go <<'E'
  package main

  import "fmt"

  func main() {
  	names := []string{"Ana", "Ben"}
  	for i := 0; i <= len(names); i++ {
  		fmt.Println(i, names[i])
  	}
  }
E
}

try() {
  go run .
}

works() {
  go run . | shows '1 Ben'
}

fix_3() {
  write main.go <<'E'
  package main

  import "fmt"

  func main() {
  	names := []string{"Ana", "Ben"}
  	for i, name := range names {
  		fmt.Println(i, name)
  	}
  }
E
}

fix_4() {
  sed -i 's/i <= len(names)/i < len(names)/' main.go
}

package main

import "fmt"

func main() {
	var src = `text "Hello"`

	tokens := GetTokens(src)
	fmt.Println(ProcessLine(tokens))
}

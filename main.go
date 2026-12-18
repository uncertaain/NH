package main

import (
	"fmt"
	"strings"
)

func main() {
	var src = `h1 "Welcome"
	text "Hello" [id="mytext"]`

	for _, line := range strings.Split(src, "\n") {
		tokens := GetTokens(line)
		fmt.Println(ProcessLine(tokens))
	}
}

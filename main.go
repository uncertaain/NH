package main

import (
	"fmt"
	"strings"
)

func main() {
	var src = `h1 "Welcome"
	text "Hello"`

	for _, line := range strings.Split(src, "\n") {
		tokens := GetTokens(line)
		fmt.Println(ProcessLine(tokens))
	}
}

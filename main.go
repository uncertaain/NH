package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("test.in")
	if err != nil {
		panic(err)
	}

	src := strings.ReplaceAll(string(data), "\r\n", "\n")

	var output string
	for _, line := range strings.Split(src, "\n") {
		tokens := GetTokens(line)
		output += ProcessLine(tokens) + "\n"
	}

	fmt.Println(output)
	os.WriteFile("out.html", []byte(output), 0644)
}

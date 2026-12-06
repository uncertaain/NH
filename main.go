package main

import "fmt"

func main() {
	var src = `text "Hello"`

	tokens := GetTokens(src)
	for _, token := range tokens {
		fmt.Println(token.value, token.token_type)
	}
}

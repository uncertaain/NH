package main

import "fmt"

func processText(tokens []Token) string {
	// TODO[1] error handling

	return fmt.Sprintf("<p>%s</p>", tokens[1].value)
}

func ProcessLine(tokens []Token) string {
	if tokens[0].token_type == IDENTIFIER {
		if tokens[0].value == "text" {
			return processText(tokens)
		}
	}

	return ""
}

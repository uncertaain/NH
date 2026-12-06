package main

import (
	"fmt"
	"slices"
)

// Takes in a string content and wraps it in an html element
// e.g. wrapContent("Hello", "p") would give <p>Hello</p>
func wrapContent(content string, element string) string {
	return fmt.Sprintf("<%s>%s</%s>", element, content, element)
}

// ? untested
func processText(tokens []Token) string {
	// TODO[1] error handling

	return wrapContent(tokens[1].value, "p")
}

// ? untested
func processHeader(tokens []Token) string {
	// TODO[2] error handling

	return wrapContent(tokens[1].value, tokens[0].value)
}

func ProcessLine(tokens []Token) string {
	if tokens[0].token_type == IDENTIFIER {
		if tokens[0].value == "text" {
			return processText(tokens)
		} else if slices.Contains([]string{"h1", "h2", "h3", "h4", "h5", "h6"}, tokens[0].value) {
			return processHeader(tokens)
		}
	}

	return ""
}

package main

import (
	"fmt"
	"slices"
)

// Takes in a string content and wraps it in an html element
// e.g. wrapContent("Hello", "p") would give <p>Hello</p>
func wrapContent(content string, element string, args string) string {
	return fmt.Sprintf("<%s %s>%s</%s>", element, args, content, element)
}

func getArgs(tokens []Token) string {
	if len(tokens) == 2 {
		return ""
	}

	// TODO[2] add asserts here

	var args string

	pos := 3
	// TODO[3] this doesn't do any error handling and will crash given incorrect syntax
	for ; tokens[pos].value != "]"; pos++ {
		if tokens[pos].token_type == STRING_LIT {
			args += "\"" + tokens[pos].value + "\""
		} else if tokens[pos].value == "," {
			args += " "
		} else {
			args += tokens[pos].value
		}
	}

	return args
}

// ? untested
func processText(tokens []Token) string {
	// TODO[1] error handling
	args := getArgs(tokens)
	return wrapContent(tokens[1].value, "p", args)
}

// ? untested
func processHeader(tokens []Token) string {
	// TODO[1] error handling
	args := getArgs(tokens)
	return wrapContent(tokens[1].value, tokens[0].value, args)
}

// ? untested
func processButton(tokens []Token) string {
	// TODO[1] error handling
	args := getArgs(tokens)
	return wrapContent(tokens[1].value, tokens[0].value, args)
}

// ? untested
func ProcessLine(tokens []Token) string {
	if len(tokens) == 0 {
		return ""
	}

	if tokens[0].token_type == IDENTIFIER {
		if tokens[0].value == "text" {
			return processText(tokens)
		} else if slices.Contains([]string{"h1", "h2", "h3", "h4", "h5", "h6"}, tokens[0].value) {
			return processHeader(tokens)
		} else if tokens[0].value == "button" {
			return processButton(tokens)
		}
	}

	return ""
}

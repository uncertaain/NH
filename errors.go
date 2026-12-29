package main

import (
	"fmt"
	"slices"
	"strings"
)

const RED = "\033[31m"
const CLEAR = "\033[0m"

// Elements that can hold a string data value like text "Hello" but not img [src="web.png"]
var DATA_ELEMENTS = []string{"text", "h1", "h2", "h3", "h4", "h5", "h6", "li", "button", "link"}

var ERRORS = []string{
	"Error: expected '[' after object declaration",
}

// TODO
// TODO check that elements like <img> dont have data like 'img "Hello"'
// TODO do error checking for @class elements

// ? DOES
// ? basic errors work containing brackets, not tested though
func CheckArgErrors(tokens []Token) error {
	if slices.Index(DATA_ELEMENTS, tokens[0].value) != -1 {
		if tokens[2].value != "[" {
			return WriteError(0, tokens, 2)
		}
	} else {
		if tokens[1].value != "[" {
			return WriteError(0, tokens, 1)
		}
	}

	return nil
}

func WriteError(code int, tokens []Token, invalid_token int) error {
	var line string
	var token_error_point string
	var char_to_repeat = "-"

	for i, token := range tokens {
		if i == invalid_token {
			char_to_repeat = RED + "^" + CLEAR
		} else {
			char_to_repeat = "-"
		}

		if token.token_type == STRING_LIT {
			if i == invalid_token {
				line += RED + "\"" + token.value + "\" " + CLEAR
			} else {
				line += "\"" + token.value + "\" "
			}
			token_error_point += char_to_repeat + strings.Repeat(char_to_repeat, len(token.value)) + char_to_repeat + char_to_repeat
		} else {
			if i == invalid_token {
				line += RED + token.value + " " + CLEAR
			} else {
				line += token.value + " "
			}
			token_error_point += strings.Repeat(char_to_repeat, len(token.value)) + char_to_repeat
		}
	}

	return fmt.Errorf(" %s\n%s\n%s", line, token_error_point, ERRORS[code])
}

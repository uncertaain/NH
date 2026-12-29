package main

import (
	"fmt"
	"strings"
)

const RED = "\033[31m"
const CLEAR = "\033[0m"

var ERRORS = []string{
	"Error: expected '[' after object declaration",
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

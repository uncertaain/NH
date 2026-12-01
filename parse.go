package main

import "unicode"

const (
	IDENTIFIER = 0
)

type Token struct {
	token_type int
	value      string
}

func handleString(line string, i *int) Token {
	var data string

	for unicode.IsLetter(rune(line[*i])) {
		data += string(rune(line[*i]))
		*i++
	}

	return Token{
		IDENTIFIER,
		data,
	}
}

func GetTokens(line string) []Token {
	var i = 0
	var tokens []Token

	for i < len(line) {
		if unicode.IsLetter(rune(line[i])) {
			tokens = append(tokens, handleString(line, &i))
		}

		i++
	}

	return tokens
}

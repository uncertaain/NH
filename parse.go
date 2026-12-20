package main

import (
	"unicode"
)

const (
	IDENTIFIER = 0
	STRING_LIT = 1
	CHARACTER  = 2
)

type Token struct {
	token_type int
	value      string
}

func handleIdentifier(line string, i *int) Token {
	var data string

	for *i < len(line) && (unicode.IsLetter(rune(line[*i])) || unicode.IsNumber(rune(line[*i])) || line[*i] == '_') {
		data += string(rune(line[*i]))
		*i++
	}

	return Token{
		IDENTIFIER,
		data,
	}
}

func handleStringLiteral(line string, i *int) Token {
	var data string

	*i++
	// TODO[0]    Only supports \" at the moment
	for line[*i] != '"' || line[*i-1] == '\\' {
		if line[*i-1] == '\\' {
			data = data[:len(data)-1]
		}

		data += string(line[*i])
		*i++
	}
	*i++

	return Token{
		STRING_LIT,
		data,
	}
}

func handleWhitespace(line string, i *int) {
	*i++
	for *i < len(line) && unicode.IsSpace(rune(line[*i])) {
		*i++
	}
}

func GetTokens(line string) []Token {
	var i int = 0
	var tokens []Token

	for i < len(line) {
		if unicode.IsLetter(rune(line[i])) || line[i] == '_' {
			tokens = append(tokens, handleIdentifier(line, &i))
		} else if rune(line[i]) == '"' {
			tokens = append(tokens, handleStringLiteral(line, &i))
		} else if unicode.IsSpace(rune(line[i])) {
			handleWhitespace(line, &i)
		} else {
			tokens = append(tokens, Token{CHARACTER, string(line[i])})
			i++
		}
	}

	return tokens
}

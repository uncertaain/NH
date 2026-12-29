package main

import (
	"fmt"
	"slices"
	"strings"
)

var nesting_stack []string

func wrapContent(content string, element string, args string) string {
	if args != "" {
		return fmt.Sprintf("<%s %s>%s</%s>", element, args, content, element)
	}
	return fmt.Sprintf("<%s>%s</%s>", element, content, element)
}

func getArgs(tokens []Token) (error, string) {
	if len(tokens) <= 2 {
		return nil, ""
	}

	if tokens[2].value != "[" {
		return WriteError(0, tokens, 2), ""
	}

	var pos int
	for i := range tokens {
		if tokens[i].value == "[" {
			pos = i + 1
		}
	}

	var args string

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

	return nil, args
}

// ? untested
func processText(tokens []Token) string {
	// TODO[1] error handling
	err, args := getArgs(tokens)
	if err != nil {
		panic(err)
	}

	return wrapContent(tokens[1].value, "p", args)
}

// ? untested
func processHeader(tokens []Token) string {
	// TODO[1] error handling
	err, args := getArgs(tokens)
	if err != nil {
		panic(err)
	}

	return wrapContent(tokens[1].value, tokens[0].value, args)
}

// ? untested
func processButton(tokens []Token) string {
	// TODO[1] error handling
	err, args := getArgs(tokens)
	if err != nil {
		panic(err)
	}

	return wrapContent(tokens[1].value, tokens[0].value, args)
}

// ? untested
func processClassDecl(tokens []Token) string {
	if tokens[2].value == "!" {
		return processIdClassDecl(tokens)
	}

	// NOTE i don't particularly like this but whatever
	var new_tokens = []Token{tokens[2], tokens[3], {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, tokens[1].value}}

	for i := 5; i < len(tokens); i++ {
		new_tokens = append(new_tokens, tokens[i])
	}

	if len(tokens) <= 4 {
		new_tokens = append(new_tokens, Token{CHARACTER, "]"})
	}

	return ProcessLine(new_tokens)
}

func processIdClassDecl(tokens []Token) string {
	var new_tokens = []Token{tokens[4], tokens[5], {CHARACTER, "["}, {IDENTIFIER, "id"}, {CHARACTER, "="}, {STRING_LIT, tokens[3].value}, {CHARACTER, ","}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, tokens[1].value}}

	for i := 7; i < len(tokens); i++ {
		new_tokens = append(new_tokens, tokens[i])
	}

	if len(tokens) <= 6 {
		new_tokens = append(new_tokens, Token{CHARACTER, "]"})
	}

	return ProcessLine(new_tokens)
}

// ? untested
func processIdDecl(tokens []Token) string {
	// NOTE i don't particularly like this but whatever
	var new_tokens = []Token{tokens[2], tokens[3], {CHARACTER, "["}, {IDENTIFIER, "id"}, {CHARACTER, "="}, {STRING_LIT, tokens[1].value}}

	for i := 5; i < len(tokens); i++ {
		new_tokens = append(new_tokens, tokens[i])
	}

	if len(tokens) <= 4 {
		new_tokens = append(new_tokens, Token{CHARACTER, "]"})
	}

	return ProcessLine(new_tokens)
}

func processLink(tokens []Token) string {
	// TODO[1] error handling
	err, args := getArgs(tokens)
	if err != nil {
		panic(err)
	}

	return wrapContent(tokens[1].value, "a", args)
}

func processEndBlock() string {
	// TODO ERROR HANDLING WHEN STACK IS EMPTY
	last_value := nesting_stack[len(nesting_stack)-1]
	nesting_stack = nesting_stack[:len(nesting_stack)-1]
	return fmt.Sprintf("</%s>", last_value)
}

func processImage(tokens []Token) string {
	err, args := getArgs(tokens)
	if err != nil {
		panic(err)
	}

	return fmt.Sprintf("<img %s>", args)
}

func processBlockOpen(tokens []Token) string {
	err, args := getArgs(tokens)
	if err != nil {
		panic(err)
	}

	nesting_stack = append(nesting_stack, tokens[0].value)

	if len(args) > 0 {
		return fmt.Sprintf("<%s %s>", tokens[0].value, args)
	}
	return fmt.Sprintf("<%s>", tokens[0].value)
}

func processListItem(tokens []Token) string {
	if len(tokens) > 1 && tokens[1].token_type == STRING_LIT {
		err, args := getArgs(tokens)
		if err != nil {
			panic(err)
		}

		return wrapContent(tokens[1].value, tokens[0].value, args)
	}
	return processBlockOpen(tokens)
}

func processImport(tokens []Token) string {
	// TODO Make it so that all imports happen in head by default if at top of file
	parts := strings.Split(tokens[1].value, ".")
	if parts[1] == "css" {
		return fmt.Sprintf("<link rel=\"stylesheet\" href=\"%s\">", tokens[1].value)
	}
	return fmt.Sprintf("<script src=\"%s\"></script>", tokens[1].value)
}

// ? untested
func ProcessLine(tokens []Token) string {
	if len(tokens) == 0 {
		return ""
	}

	switch tokens[0].token_type {

	case IDENTIFIER:
		if tokens[0].value == "text" {
			return processText(tokens)
		} else if slices.Contains([]string{"h1", "h2", "h3", "h4", "h5", "h6"}, tokens[0].value) {
			return processHeader(tokens)
		} else if tokens[0].value == "button" {
			return processButton(tokens)
		} else if tokens[0].value == "link" {
			return processLink(tokens)
		} else if tokens[0].value == "div" {
			return processBlockOpen(tokens)
		} else if tokens[0].value == "end" {
			return processEndBlock()
		} else if tokens[0].value == "img" {
			return processImage(tokens)
		} else if tokens[0].value == "ul" || tokens[0].value == "ol" {
			return processBlockOpen(tokens)
		} else if tokens[0].value == "li" {
			return processListItem(tokens)
		} else if tokens[0].value == "import" {
			return processImport(tokens)
		}

	case CHARACTER:
		if tokens[0].value == "@" {
			return processClassDecl(tokens)
		} else if tokens[0].value == "!" {
			return processIdDecl(tokens)
		}

	}

	return ""
}

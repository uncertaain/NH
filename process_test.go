package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWrapContent(t *testing.T) {
	assert.Equal(t, "<p>Hello</p>", wrapContent("Hello", "p", ""))
	assert.Equal(t, "<p></p>", wrapContent("", "p", ""))
	assert.Equal(t, "<longweirdthing123>123 123 123</longweirdthing123>", wrapContent("123 123 123", "longweirdthing123", ""))
	assert.Equal(t, "<p class=\"myclass\", id=\"myid\">Hello</p>", wrapContent("Hello", "p", "class=\"myclass\", id=\"myid\""))
}

func TestProcessLine(t *testing.T) {
	// All test tests, no errors checked for
	assert.Equal(t, "<p>Hello</p>", ProcessLine([]Token{{IDENTIFIER, "text"}, {STRING_LIT, "Hello"}}))
	assert.Equal(t, "<p>Hello_123 World\"</p>", ProcessLine([]Token{{IDENTIFIER, "text"}, {STRING_LIT, "Hello_123 World\""}}))
	assert.Equal(t, "<p class=\"myclass\">Hello</p>", ProcessLine([]Token{{IDENTIFIER, "text"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, "]"}}))
	assert.Equal(t, "<p class=\"myclass\" id=\"myid\">Hello</p>", ProcessLine([]Token{{IDENTIFIER, "text"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, ","}, {IDENTIFIER, "id"}, {CHARACTER, "="}, {STRING_LIT, "myid"}, {CHARACTER, "]"}}))
}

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

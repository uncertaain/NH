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

	// All header (h1-h6) tests, no errors checked for
	assert.Equal(t, "<h1>Hello</h1>", ProcessLine([]Token{{IDENTIFIER, "h1"}, {STRING_LIT, "Hello"}}))
	assert.Equal(t, "<h2>Hello_123 World\"</h2>", ProcessLine([]Token{{IDENTIFIER, "h2"}, {STRING_LIT, "Hello_123 World\""}}))
	assert.Equal(t, "<h5 class=\"myclass\">Hello</h5>", ProcessLine([]Token{{IDENTIFIER, "h5"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, "]"}}))
	assert.Equal(t, "<h6 class=\"myclass\" id=\"myid\">Hello</h6>", ProcessLine([]Token{{IDENTIFIER, "h6"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, ","}, {IDENTIFIER, "id"}, {CHARACTER, "="}, {STRING_LIT, "myid"}, {CHARACTER, "]"}}))

	// All button tests, no errors checked for
	assert.Equal(t, "<button>Hello</button>", ProcessLine([]Token{{IDENTIFIER, "button"}, {STRING_LIT, "Hello"}}))
	assert.Equal(t, "<button>Hello_123 World\"</button>", ProcessLine([]Token{{IDENTIFIER, "button"}, {STRING_LIT, "Hello_123 World\""}}))
	assert.Equal(t, "<button class=\"myclass\">Hello</button>", ProcessLine([]Token{{IDENTIFIER, "button"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, "]"}}))
	assert.Equal(t, "<button class=\"myclass\" id=\"myid\">Hello</button>", ProcessLine([]Token{{IDENTIFIER, "button"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, ","}, {IDENTIFIER, "id"}, {CHARACTER, "="}, {STRING_LIT, "myid"}, {CHARACTER, "]"}}))

	// All link tests, no errors checked for
	assert.Equal(t, "<a>Hello</a>", ProcessLine([]Token{{IDENTIFIER, "link"}, {STRING_LIT, "Hello"}}))
	assert.Equal(t, "<a>Hello_123 World\"</a>", ProcessLine([]Token{{IDENTIFIER, "link"}, {STRING_LIT, "Hello_123 World\""}}))
	assert.Equal(t, "<a class=\"myclass\">Hello</a>", ProcessLine([]Token{{IDENTIFIER, "link"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, "]"}}))
	assert.Equal(t, "<a href=\"mywebsite.com\" id=\"myid\">Hello</a>", ProcessLine([]Token{{IDENTIFIER, "link"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "href"}, {CHARACTER, "="}, {STRING_LIT, "mywebsite.com"}, {CHARACTER, ","}, {IDENTIFIER, "id"}, {CHARACTER, "="}, {STRING_LIT, "myid"}, {CHARACTER, "]"}}))

	// All div tests, no errors checked for
	assert.Equal(t, "<div>", ProcessLine([]Token{{IDENTIFIER, "div"}}))
	assert.Equal(t, "<div class=\"myclass\">", ProcessLine([]Token{{IDENTIFIER, "div"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, "]"}}))
}

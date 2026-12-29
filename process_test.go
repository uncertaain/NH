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

func TestGetArgs(t *testing.T) {

	// All getArgs for data elements tests
	err, _ := getArgs([]Token{{IDENTIFIER, "text"}, {STRING_LIT, "Hello"}, {CHARACTER, "abc"}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, "]"}})
	assert.Error(t, err)

	err, _ = getArgs([]Token{{IDENTIFIER, "button"}, {STRING_LIT, "Hello"}, {CHARACTER, "/"}})
	assert.Error(t, err)

	err, _ = getArgs([]Token{{IDENTIFIER, "div"}, {CHARACTER, "abc"}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, "]"}})
	assert.Error(t, err)

	err, _ = getArgs([]Token{{IDENTIFIER, "ol"}, {CHARACTER, "/"}})
	assert.Error(t, err)

	err, _ = getArgs([]Token{{IDENTIFIER, "h5"}, {STRING_LIT, "Hello"}})
	assert.Nil(t, err)
}

func TestProcessLine(t *testing.T) {
	// All text tests, no errors checked for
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

	// All img tests, no errors checked for
	assert.Equal(t, "<img src=\"source.png\">", ProcessLine([]Token{{IDENTIFIER, "img"}, {CHARACTER, "["}, {IDENTIFIER, "src"}, {CHARACTER, "="}, {STRING_LIT, "source.png"}, {CHARACTER, "]"}}))
	assert.Equal(t, "<img src=\"source.png\" class=\"myclass\">", ProcessLine([]Token{{IDENTIFIER, "img"}, {CHARACTER, "["}, {IDENTIFIER, "src"}, {CHARACTER, "="}, {STRING_LIT, "source.png"}, {CHARACTER, ","}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, "]"}}))

	// All end tests, no errors checked for
	ProcessLine([]Token{{IDENTIFIER, "div"}})
	ProcessLine([]Token{{IDENTIFIER, "ul"}})
	ProcessLine([]Token{{IDENTIFIER, "ol"}})
	ProcessLine([]Token{{IDENTIFIER, "li"}})
	assert.Equal(t, "</li>", ProcessLine([]Token{{IDENTIFIER, "end"}}))
	assert.Equal(t, "</ol>", ProcessLine([]Token{{IDENTIFIER, "end"}}))
	assert.Equal(t, "</ul>", ProcessLine([]Token{{IDENTIFIER, "end"}}))
	assert.Equal(t, "</div>", ProcessLine([]Token{{IDENTIFIER, "end"}}))

	// All ol / ul tests, no errors checked for
	assert.Equal(t, "<ul>", ProcessLine([]Token{{IDENTIFIER, "ul"}}))
	assert.Equal(t, "<ol class=\"myclass\">", ProcessLine([]Token{{IDENTIFIER, "ol"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, "]"}}))

	// All li tests, no errors checked for
	assert.Equal(t, "<li>Hello</li>", ProcessLine([]Token{{IDENTIFIER, "li"}, {STRING_LIT, "Hello"}}))
	assert.Equal(t, "<li>Hello_123 World\"</li>", ProcessLine([]Token{{IDENTIFIER, "li"}, {STRING_LIT, "Hello_123 World\""}}))
	assert.Equal(t, "<li class=\"myclass\">Hello</li>", ProcessLine([]Token{{IDENTIFIER, "li"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "myclass"}, {CHARACTER, "]"}}))
	assert.Equal(t, "<li href=\"mywebsite.com\" id=\"myid\">Hello</li>", ProcessLine([]Token{{IDENTIFIER, "li"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "href"}, {CHARACTER, "="}, {STRING_LIT, "mywebsite.com"}, {CHARACTER, ","}, {IDENTIFIER, "id"}, {CHARACTER, "="}, {STRING_LIT, "myid"}, {CHARACTER, "]"}}))

	// All import tests, no errors checked for
	assert.Equal(t, "<script src=\"file.js\"></script>", ProcessLine([]Token{{IDENTIFIER, "import"}, {STRING_LIT, "file.js"}}))
	assert.Equal(t, "<link rel=\"stylesheet\" href=\"styles.css\">", ProcessLine([]Token{{IDENTIFIER, "import"}, {STRING_LIT, "styles.css"}}))

	// All class shorthand tests, no errors checked for
	assert.Equal(t, "<p class=\"bold\">Hello</p>", ProcessLine([]Token{{CHARACTER, "@"}, {IDENTIFIER, "bold"}, {IDENTIFIER, "text"}, {STRING_LIT, "Hello"}}))
	assert.Equal(t, "<a class=\"bold\"id=\"hi\" href=\"link.com\">Hello</a>", ProcessLine([]Token{{CHARACTER, "@"}, {IDENTIFIER, "bold"}, {IDENTIFIER, "link"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "id"}, {CHARACTER, "="}, {STRING_LIT, "hi"}, {CHARACTER, ","}, {IDENTIFIER, "href"}, {CHARACTER, "="}, {STRING_LIT, "link.com"}, {CHARACTER, "]"}}))

	// All id shorthand tests, no errors checked for
	assert.Equal(t, "<p id=\"bold\">Hello</p>", ProcessLine([]Token{{CHARACTER, "!"}, {IDENTIFIER, "bold"}, {IDENTIFIER, "text"}, {STRING_LIT, "Hello"}}))
	assert.Equal(t, "<a id=\"bold\"class=\"hi\" href=\"link.com\">Hello</a>", ProcessLine([]Token{{CHARACTER, "!"}, {IDENTIFIER, "bold"}, {IDENTIFIER, "link"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "class"}, {CHARACTER, "="}, {STRING_LIT, "hi"}, {CHARACTER, ","}, {IDENTIFIER, "href"}, {CHARACTER, "="}, {STRING_LIT, "link.com"}, {CHARACTER, "]"}}))

	// All combined shorthand tests, no errors checked for
	assert.Equal(t, "<p id=\"this\" class=\"bold\">Hello</p>", ProcessLine([]Token{{CHARACTER, "@"}, {IDENTIFIER, "bold"}, {CHARACTER, "!"}, {IDENTIFIER, "this"}, {IDENTIFIER, "text"}, {STRING_LIT, "Hello"}}))
	assert.Equal(t, "<a id=\"hi\" class=\"bold\"color=\"red\" href=\"link.com\">Hello</a>", ProcessLine([]Token{{CHARACTER, "@"}, {IDENTIFIER, "bold"}, {CHARACTER, "!"}, {IDENTIFIER, "hi"}, {IDENTIFIER, "link"}, {STRING_LIT, "Hello"}, {CHARACTER, "["}, {IDENTIFIER, "color"}, {CHARACTER, "="}, {STRING_LIT, "red"}, {CHARACTER, ","}, {IDENTIFIER, "href"}, {CHARACTER, "="}, {STRING_LIT, "link.com"}, {CHARACTER, "]"}}))
}

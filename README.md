# NH
## Version 0.1 documentation

A simple html like language which compiles directly into raw html, is designed to be a better, simpler version of html

## Text
```html
text "Hello"
```

## Headers
```html
h1 "Hello"
h6 "header"
```

## Divs
```html
div
  // Code goes here
end
```

## Lists
```html
ol
  li "item1"
  li "item2"
  li "item3"
  li
    div
      button "click me!" [onclick="dothing()"]
    end
  end
end

ul
  li "Bullet point 1"
  li "Bullet point 2"
end
```

## Importing css / js
```html
import "script.js"
import "style.css"
```

## Arguments
```html
text "Hello" [id="myid", style="color: red;"]
```

## Buttons
```html
button "Click Me!" [onclick="runfunction()"]
```

## Links
```html
link "Click Me!" [href="website.com"]
```

## Images
```html
img [src="image.png", alt="alt text"]
```

## Class shorthand
```html
@bold text "Hello"
```
Automatically sets the class of the text to the 'bold' class

## Id shorthand
```html
!id1 h1 "hi"
```
Automatically sets the id of the header to 'id1'

## Id + Class shorthand
```html
@bold !id text "hello"
```
Combines both of the above shorthands into one, must be in the above order; `!id @bold text "Hello"` does not work

package knight

import (
	"errors"
	"fmt"
	"strconv"
	"unicode"
)

var (
	// EndOfInput indicates that Parser.NextValue was called when the input source was empty.
	//
	// This is a user error: They either provided a program which was exclusively whitespace/comments,
	// or didn't provide enough arguments to a function (eg `DUMP + 1`).
	EndOfInput = errors.New("source was empty")

	// UnclosedEndingParen indicates that Parser.NextValue was called, and an unrequited `)` was
	// found in the source code.
	UnclosedEndingParen = errors.New("unclosed ending ')'")

	// UnrecognizedCharcater is returned when a character appears in a file that this implementation
	// doesn't know how to handle (such as `Y`, which this implementation doesn't provide an
	// extension for.)
	UnrecognizedCharcater = errors.New("unrecognized character encountered")
)

// Parser is used to construct Values from source code.
//
// This parses Knight programs in terms of "rune"s (golang speak for unicode codepoints), instead of
// bytes, as an extension: Our implementation supports all of Unicode, in addition to the restricted
// subset that Knight requires. Because of how UTF-8 encodes Unicode characters, we cant just simply
// index into a UTF-8 encoded string like we could of a slice of bytes. So, we have to convert the
// input into a rune slice (`[]rune`), which allows us to access the characters one-at-at-time.
//
// The strategy we use to parse out knight programs is to examine each rune at a time from the
// source, which lets us know what to do next. Knight's spec is designed so that the next expression
// is always unambiguously determined by the first non-whitespace non-comment rune. (e.g. if
// we read a `D`, we know we're going to be executing `DUMP`.)
type Parser struct {
	source []rune // the contents of the program. (rune is golang speak for a "unicode character")
	index  int    // index of the next rune to look at.
}

// NewParser creates a Parser for the given source string.
func NewParser(source string) Parser {
	return Parser{source: []rune(source), index: 0}
}

// IsAtEnd returns whether the parser is at the end of its stream.
func (p *Parser) IsAtEnd() bool {
	return len(p.source) <= p.index
}

// linenoAt returns the line number at the given index. It's used in syntax error messages.
func (p *Parser) linenoAt(index int) int {
	lineno := 1

	for i := 0; i < index; i++ {
		if p.source[i] == '\n' {
			lineno++
		}
	}

	return lineno
}

// Peek returns the next rune without consuming it. It panics at the end of the source.
func (p *Parser) Peek() rune {
	if p.IsAtEnd() {
		panic("<INTERNAL BUG> peeked when there's nothing left")
	}

	return p.source[p.index]
}

// Advance consumes the next rune. It panics at the end of the source
func (p *Parser) Advance() {
	if p.IsAtEnd() {
		panic("<INTERNAL BUG> advanced when there's nothing left")
	}

	p.index++
}

// TakeWhile consumes runes from the source while the condition is true, and then returns a string
// containing the runes. If the condition is never true, an empty string is returned.
func (p *Parser) TakeWhile(condition func(rune) bool) string {
	start := p.index

	for !p.IsAtEnd() && condition(p.Peek()) {
		p.Advance()
	}

	// (Since our `source` is a `[]rune`, and not a `string`, we have to convert it back to a
	// `string` before returning it. We use the `string()` function to do this.)
	return string(p.source[start:p.index])
}

// Functions used within NextValue as arguments to TakeWhile.
func isDigit(r rune) bool                 { return '0' <= r && r <= '9' }
func isVariableStart(r rune) bool         { return unicode.IsLower(r) || r == '_' }
func isVariableBody(r rune) bool          { return isVariableStart(r) || unicode.IsNumber(r) }
func isWordFunctionCharacter(r rune) bool { return unicode.IsUpper(r) || r == '_' }
func isWhitespace(r rune) bool            { return unicode.IsSpace(r) }

// Error returns a new `error` with a line number prefixed.
func (p *Parser) Error(startIndex int, format string, a ...any) error {
	return fmt.Errorf("[line %d] " + format, append([]any{p.linenoAt(startIndex)}, a...)...)
}

// NextValue returns the next Value in the source code. EndOfInput is returned if there's no
// Values left. Syntax errors (such as missing an ending quote) are also returned.
func (p *Parser) NextValue() (Value, error) {
	// If we're at the end, return the EndOfInput error.
	if p.IsAtEnd() {
		return nil, EndOfInput
	}

	// Determine what to do solely based upon the next character---Knight's specs are designed in
	// such a way that you can unambiguously determine what to do solely based on the next character
	// in the input stream.
	c := p.Peek()

	// The starting index of this expression. Used in some syntax error messages.
	startIndex := p.index

	switch {
	// Whitespace, delete it and parse again.
	//
	// Note: The some implementations also consider parenthesis to be whitespace, as the Knight specs
	// explicitly allow for that---valid Knight programs must ensure that `(...)` surrounds exactly
	// one expression, and thus implementations are free to treat them as whitespace. However, as an
	// extension this implementation checks for unbalanced `(...)` and returns an error, so we only
	// check for actual whitespace here.
	case isWhitespace(c):
		_ = p.TakeWhile(isWhitespace) // ignore the whitespace that was parsed
		return p.NextValue()

	// Comment, delete it and parse again.
	case c == '#':
		_ = p.TakeWhile(func(r rune) bool { return r != '\n' }) // drop the comment ilne
		return p.NextValue()

	// Handle `( ... )` nestings. This is an extension that implementations aren't required to
	// support, but we do it because it makes debugging Knight programs easier.
	case c == '(':
		p.Advance()

		// First, parse the value that should be contained within `( ... )`
		value, err := p.NextValue()

		// Unclosed paren means an empty `()` occurred
		if errors.Is(err, UnclosedEndingParen) {
			return nil, p.Error(startIndex, "empty '()' encountered")
		}

		// Any other error is just returned upward.
		if err != nil {
			return nil, err
		}

		// Next, try to parse again. If the `( ... )` was correctly written, it should return
		// an UnclosedEndingParen error, in which case we return the value we parsed earlier.
		_, err = p.NextValue()

		// We use `errors.Is` instead of `==` because it walks the error tree, and the actual error
		// contains the line number.
		if errors.Is(err, UnclosedEndingParen) {
			return value, nil
		}

		// No error means there were multiple expressions present, and EndOfInput means that no
		// expressions were present.
		if err == nil || err == EndOfInput {
			err = p.Error(startIndex, "unbalanced '(' encountered")
		}
		return nil, err

	// Any `)` is considered an error---note that the `(` case parses the error specially.
	case c == ')':
		p.Advance()
		return nil, p.Error(startIndex, "%w", UnclosedEndingParen)

	// Integers
	case isDigit(c):
		// (Note: we ignore the error case, because `p.TakeWhile` will always return digits)
		integer, _ := strconv.Atoi(p.TakeWhile(isDigit))
		return Integer(integer), nil

	// Variables
	case isVariableStart(c):
		return NewVariable(p.TakeWhile(isVariableBody)), nil

	// Strings
	case c == '\'', c == '"':
		p.Advance() // Consume the starting quote.
		quote := c  // Save `c` in a variable with a more descriptive name.

		// Read until we hit the ending quote, but don't actually consume it.
		contents := p.TakeWhile(func(r rune) bool { return r != quote })

		// If we reached end of file, that means we never found the ending quote.
		if p.IsAtEnd() {
			return nil, p.Error(startIndex, "unterminated %q string", quote)
		}

		// Consume the ending quote, and return the contents of the string.
		p.Advance()
		return String(contents), nil

	// Everything else is a function, or invalid (which we check for below).
	default:
		// Get the function definition; If it doesn't exist, then we've been given an invalid,
		// and we return an error. token. (Note: `KnownFunctions` is declared within `function.go`.)
		function, ok := KnownFunctions[c]
		if !ok {
			return nil, p.Error(startIndex, "%w: %q", UnrecognizedCharcater, c)
		}

		// Delete the function name out of the input stream
		if isWordFunctionCharacter(c) {
			_ = p.TakeWhile(isWordFunctionCharacter) // ignore the remainder of the word function
		} else {
			p.Advance()
		}

		// Create a slice with enough room to store all the arguments.
		arguments := make([]Value, function.arity)

		// Parse each argument to the function, returning any errors that might occur. As a special case,
		// we handle EndOfInput errors directly, which allows us to provide a better error message when
		// arguments to a function are missing.
		for i := 0; i < function.arity; i++ {
			var err error

			arguments[i], err = p.NextValue()
			if err != nil {
				// Special case: If the error was EndOfInput, provide a better error message.
				if err == EndOfInput {
					err = p.Error(startIndex, "missing argument %d for function %q", i+1, function.name)
				}

				return nil, err
			}
		}

		// As an extension, `CALL` can actually accept additional arguments after the function to call
		// if they're surrounded by `{ ... }` (e.g. `CALL add { 1 2 }`)
		if c == 'C' {
			// Intentionally only permit whitespace between the argument to `CALL` and the potential
			// opening `{`. This is both to simplify parsing, and also to prevent a potential
			// problem where `CALL foo #new things\n{1 2}` doesn't do what's expected.
			_ = p.TakeWhile(isWhitespace)

			if !p.IsAtEnd() && p.Peek() == '{' {
				p.Advance()

				// Loop until we find the closing `}`
				for {
					// Parse the next value out
					value, err := p.NextValue()

					// If we hit EOF, that means no closing `}` was found.
					if err == EndOfInput {
						return nil, p.Error(startIndex, "no closing '}' found")
					}

					// If it was an unknown character, check to see if it was `}`. If it is, then we've
					// reached the end of the list
					if errors.Is(err, UnrecognizedCharcater) && p.Peek() == '}' {
						p.Advance()
						break
					}

					// Any other error is returned
					if err != nil {
						return nil, err
					}

					// Since there's no error, add it to the list of arguments to the `CALL` function
					arguments = append(arguments, value)
				}

				// Nothing more to do here, since the arguments are passed to `NewFnCall` like normal.
			}
		}

		return NewFnCall(function, arguments), nil
	}
}

package lexer

import (
	"github.com/sigsentry/mimi/token"
)

type Lexer struct {
	input        string
	position     int
	nextPosition int
	ch           byte
}

func New(input string) *Lexer {
	return &Lexer{input: input}
}

func (l *Lexer) NextToken() token.Token {
	lit := string(l.input[l.nextPosition])
	var typ token.TokenType = token.ILLEGAL

	switch lit {
	case "+":
		typ = token.PLUS
		break
	case "=":
		typ = token.ASSIGN
		break
	default:
		typ = token.ILLEGAL
	}

	return token.Token{Type: typ, Literal: lit}
}

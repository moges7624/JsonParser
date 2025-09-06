package lexer

import (
	"github.com/moges7624/JsonParser/token"
)

type Lexer struct {
  readPosition int
  position int
  ch byte
  input string
  line int
}

func (l *Lexer) readChar() {
  if l.readPosition >= len(l.input) {
    l.ch = 0
  } else {
    l.ch = l.input[l.readPosition]
  }

  l.position = l.readPosition
  l.readPosition += 1
}

func New(input string) *Lexer {
  l := &Lexer{
    input: input,
    line: 1,
  }
  l.readChar()
  return l
}

func (l *Lexer) escapeWhiteSpace() {
  for l.ch == ' ' || l.ch == '\n' || l.ch == '\t' || l.ch == '\r'  {
    if l.ch == '\n' {
      l.line++
    }
    l.readChar()
  }
}

func isLetter(ch byte) bool {
  return ch >= 'a' && ch <= 'z' ||
    ch >='A' && ch <= 'Z'
}

func isDigit(ch byte) bool {
  return '0' <= ch && ch<= '9'
}

func (l *Lexer) readString() string {
  position := l.position

  for {
    prevChar := l.ch
    l.readChar()

    if (l.ch == '"' && prevChar != '\\') || l.ch == 0 {
      break
    }
  }

  return l.input[position:l.readPosition]
}

func (l *Lexer) readDigit() string {
  position := l.position

  for isDigit(l.ch) {
    l.readChar()
  }

  return l.input[position:l.position]
}

func (l *Lexer) NextToken() token.Token{
  var tok token.Token
  l.escapeWhiteSpace()

  switch l.ch {
  case '{':
    tok.Type = token.LBRACE
    tok.Literal = string(l.ch)
  case '}':
    tok.Type = token.RBRACE
    tok.Literal = string(l.ch)
  case ':':
    tok.Type = token.COLON
    tok.Literal = string(l.ch)
  case ',':
    tok.Type = token.COMMA
    tok.Literal = string(l.ch)
  case '[':
    tok.Type = token.LBRACKET
    tok.Literal = string(l.ch)
  case ']':
    tok.Type = token.RBRACKET
    tok.Literal = string(l.ch)
  case '"':
      tok.Type = token.STRING
      tok.Literal = l.readString()
  case 0: 
      tok.Type = token.EOF
      tok.Literal = ""
  default:
    if isDigit(l.ch) {
      tok.Type = token.NUMBER
      tok.Literal = l.readDigit()
      return tok
    }
    tok.Type = token.ILLEGAL
  }

  l.readChar()
  return tok
}

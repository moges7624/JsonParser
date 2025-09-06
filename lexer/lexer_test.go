package lexer

import (
	"testing"

	"github.com/moges7624/JsonParser/token"
)

func TestNextToken(t *testing.T) {

  input := `{"name" : "john", 
  "age":28, 
  "fruits" : ["orange", "banana"],
  "address": {
  "country" : "Kenya",
  "city" : "Nairobi"
  }}`

  tests := []struct{
    expecetedType token.TokenType
    expecetedLiteral string 
  } {
    {expecetedType: token.LBRACE, expecetedLiteral: "{"},
    {expecetedType: token.STRING, expecetedLiteral: "\"name\""},
    {expecetedType: token.COLON, expecetedLiteral: ":"},
    {expecetedType: token.STRING, expecetedLiteral: "\"john\""},
    {expecetedType: token.COMMA, expecetedLiteral: ","},
    {expecetedType: token.STRING, expecetedLiteral: "\"age\""},
    {expecetedType: token.COLON, expecetedLiteral: ":"},
    {expecetedType: token.NUMBER, expecetedLiteral: "28"},
    {expecetedType: token.COMMA, expecetedLiteral: ","},
    {expecetedType: token.STRING, expecetedLiteral: "\"fruits\""},
    {expecetedType: token.COLON, expecetedLiteral: ":"},
    {expecetedType: token.LBRACKET, expecetedLiteral: "["},
    {expecetedType: token.STRING, expecetedLiteral: "\"orange\""},
    {expecetedType: token.COMMA, expecetedLiteral: ","},
    {expecetedType: token.STRING, expecetedLiteral: "\"banana\""},
    {expecetedType: token.RBRACKET, expecetedLiteral: "]"},
    {expecetedType: token.COMMA, expecetedLiteral: ","},
    {expecetedType: token.STRING, expecetedLiteral: "\"address\""},
    {expecetedType: token.COLON, expecetedLiteral: ":"},
    {expecetedType: token.LBRACE, expecetedLiteral: "{"},
    {expecetedType: token.STRING, expecetedLiteral: "\"country\""},
    {expecetedType: token.COLON, expecetedLiteral: ":"},
    {expecetedType: token.STRING, expecetedLiteral: "\"Kenya\""},
    {expecetedType: token.COMMA, expecetedLiteral: ","},
    {expecetedType: token.STRING, expecetedLiteral: "\"city\""},
    {expecetedType: token.COLON, expecetedLiteral: ":"},
    {expecetedType: token.STRING, expecetedLiteral: "\"Nairobi\""},
    {expecetedType: token.RBRACE, expecetedLiteral: "}"},
    {expecetedType: token.RBRACE, expecetedLiteral: "}"},
  }

  l := New(input)

  for i, v := range tests {
    token := l.NextToken()
    println(l.line, " ", token.Type, " ", token.Literal)
    if token.Type != v.expecetedType {
      t.Fatalf("tests[%d], line[%d] - tokenType wrong. Expected %q, got %q", 
        i, l.line, v.expecetedType, token.Type)
    }

    if token.Literal != v.expecetedLiteral {
      t.Fatalf("tests[%d], line[%d] - tokenLiteral wrong. Expected %q, got %q", 
        i, l.line, v.expecetedLiteral, token.Literal)
    }
  }
}

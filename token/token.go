package token

type TokenType string

type Token struct {
  Type TokenType
  Literal string
}

const (
  ILLEGAL TokenType = "ILLEGAL"
  EOF TokenType = "EOF"

  STRING TokenType = "STRING"
  NUMBER TokenType = "STRING"

  COLON TokenType = ":"
  COMMA TokenType = ","
  LBRACE TokenType = "{"
  RBRACE TokenType = "}"
  QOUTATION TokenType = "\""
  RBRACKET TokenType = "]"
  LBRACKET TokenType = "["

)

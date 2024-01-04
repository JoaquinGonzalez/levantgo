package main

import "fmt"

const (
	TOKEN_TYPE_NUMBER = iota
	TOKEN_TYPE_PLUS
	TOKEN_TYPE_MINUS
	TOKEN_TYPE_TIMES
	TOKEN_TYPE_DIV
	TOKEN_TYPE_LP
	TOKEN_TYPE_RP
	TOKEN_TYPE_AND
	TOKEN_TYPE_OR
	TOKEN_TYPE_EQ
	TOKEN_TYPE_NOTEQ
	TOKEN_TYPE_LESS
	TOKEN_TYPE_LESSEQ
	TOKEN_TYPE_GREATER
	TOKEN_TYPE_GREATEREQ
	TOKEN_TYPE_SC
	TOKEN_TYPE_COLON
	TOKEN_TYPE_LB
	TOKEN_TYPE_RB
	TOKEN_TYPE_LSB
	TOKEN_TYPE_RSB
	TOKEN_TYPE_COMMA
	TOKEN_TYPE_ASSIGN
	TOKEN_TYPE_DEFOP
	TOKEN_TYPE_DOT
	TOKEN_TYPE_BQ
	TOKEN_TYPE_STRINGVAL
	TOKEN_TYPE_CHARVAL
	TOKEN_TYPE_IDN
	TOKEN_TYPE_FN
	TOKEN_TYPE_ARRAY
	TOKEN_TYPE_ARRAYI
	TOKEN_TYPE_STRUCTP
	TOKEN_TYPE_IF
	TOKEN_TYPE_ELSE
	TOKEN_TYPE_WHILE
	TOKEN_TYPE_DEF
	TOKEN_TYPE_RET
	TOKEN_TYPE_INT
	TOKEN_TYPE_STRING
	TOKEN_TYPE_BYTE
)

var precedence map[int]int = map[int]int{
	TOKEN_TYPE_NUMBER:    0,
	TOKEN_TYPE_IDN:       0,
	TOKEN_TYPE_FN:        0,
	TOKEN_TYPE_ARRAY:     0,
	TOKEN_TYPE_ARRAYI:    0,
	TOKEN_TYPE_STRUCTP:   0,
	TOKEN_TYPE_STRINGVAL: 0,
	TOKEN_TYPE_CHARVAL:   0,
	TOKEN_TYPE_RP:        1,
	TOKEN_TYPE_LP:        1,
	TOKEN_TYPE_TIMES:     2,
	TOKEN_TYPE_DIV:       2,
	TOKEN_TYPE_PLUS:      3,
	TOKEN_TYPE_MINUS:     3,
	TOKEN_TYPE_LESS:      4,
	TOKEN_TYPE_LESSEQ:    4,
	TOKEN_TYPE_GREATER:   4,
	TOKEN_TYPE_GREATEREQ: 4,
	TOKEN_TYPE_EQ:        4,
	TOKEN_TYPE_NOTEQ:     4,
	TOKEN_TYPE_AND:       5,
	TOKEN_TYPE_OR:        6,
	TOKEN_TYPE_ASSIGN:    7,
}

var tokennames map[int]string = map[int]string{
	TOKEN_TYPE_NUMBER:    "NUMBER",
	TOKEN_TYPE_PLUS:      "+",
	TOKEN_TYPE_MINUS:     "-",
	TOKEN_TYPE_TIMES:     "*",
	TOKEN_TYPE_DIV:       "/",
	TOKEN_TYPE_LP:        "(",
	TOKEN_TYPE_RP:        ")",
	TOKEN_TYPE_AND:       "&&",
	TOKEN_TYPE_OR:        "||",
	TOKEN_TYPE_EQ:        "==",
	TOKEN_TYPE_NOTEQ:     "!=",
	TOKEN_TYPE_LESS:      "<",
	TOKEN_TYPE_LESSEQ:    "<=",
	TOKEN_TYPE_GREATER:   ">",
	TOKEN_TYPE_GREATEREQ: ">=",
	TOKEN_TYPE_SC:        ";",
	TOKEN_TYPE_COLON:     ":",
	TOKEN_TYPE_LB:        "{",
	TOKEN_TYPE_RB:        "}",
	TOKEN_TYPE_LSB:       "[",
	TOKEN_TYPE_RSB:       "]",
	TOKEN_TYPE_COMMA:     ",",
	TOKEN_TYPE_ASSIGN:    "=",
	TOKEN_TYPE_DEFOP:     ":=",
	TOKEN_TYPE_DOT:       ".",
	TOKEN_TYPE_BQ:        "`",
	TOKEN_TYPE_IDN:       "IDN",
	TOKEN_TYPE_FN:        "FN",
	TOKEN_TYPE_ARRAY:     "ARRAY",
	TOKEN_TYPE_ARRAYI:    "ARRAY ITEM",
	TOKEN_TYPE_STRINGVAL: "STRING VALUE",
	TOKEN_TYPE_CHARVAL:   "CHAR VALUE",
	TOKEN_TYPE_IF:        "IF",
	TOKEN_TYPE_ELSE:      "ELSE",
	TOKEN_TYPE_DEF:       "DEF",
	TOKEN_TYPE_RET:       "RET",
	TOKEN_TYPE_INT:       "INT",
	TOKEN_TYPE_STRING:    "STRING",
	TOKEN_TYPE_BYTE:      "BYTE",
}

type Token struct {
	ttype   int
	val     string
	next    *Token
	params []*AstNode
	sprop   string
}

func NewToken(ttype int, val string) *Token {
	return &Token{
		ttype: ttype,
		val: val,
	}
}

func (t *Token) String() string {
	name := tokennames[t.ttype]
	switch t.ttype {
	case TOKEN_TYPE_NUMBER:
		fallthrough
	case TOKEN_TYPE_IDN:
		fallthrough
	case TOKEN_TYPE_STRINGVAL:
		fallthrough
	case TOKEN_TYPE_FN:
		return fmt.Sprintf("%s = %s", name, t.val)
	default:
		return name
	}
}

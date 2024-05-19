package main

import (
	"fmt"
)

var iotac = 0
func lex(buff string) (*List[*Token], error) {
	tokens := NewList[*Token]()
	isidn := func(c byte) bool {
		return c >= 65 && c <= 90 || c >= 97 && c <= 122 || c == 95
	}
	isnumber := func(c byte) bool {
		return c >= 48 && c <= 57
	}
	i := 0
	for i < len(buff) {
		var t *Token
		c := buff[i]
		t = nil

		switch c {
		case ' ':
			fallthrough
		case '\t':
			fallthrough
		case '\n':
			i++
			continue
		case '+':
			t = NewToken(TOKEN_TYPE_PLUS, "+")
			i++
			break
		case '-':
			t = NewToken(TOKEN_TYPE_MINUS, "-")
			i++
			break
		case '*':
			t = NewToken(TOKEN_TYPE_TIMES, "*")
			i++
			break
		case '/':
			i++
			if i < len(buff) && buff[i] == '/' {
				for i < len(buff) && buff[i] != '\n' { i++ }
				continue
			} else {
				t = NewToken(TOKEN_TYPE_DIV, "/")
			}
			break
		case '(':
			t = NewToken(TOKEN_TYPE_LP, "(")
			i++
			break
		case ')':
			t = NewToken(TOKEN_TYPE_RP, ")")
			i++
			break
		case '&':
			i++
			if i < len(buff) && buff[i] == '&' {
				t = NewToken(TOKEN_TYPE_AND, "&&")
				i++
			}
			break
		case '|':
			i++
			if i < len(buff) && buff[i] == '|' {
				t = NewToken(TOKEN_TYPE_OR, "||")
				i++
			}
			break
		case '=':
			i++
			if i < len(buff) && buff[i] == '=' {
				t = NewToken(TOKEN_TYPE_EQ, "==")
				i++
			} else {
				t = NewToken(TOKEN_TYPE_ASSIGN, "=")
			}
			break
		case '!':
			i++
			if i < len(buff) && buff[i] == '=' {
				t = NewToken(TOKEN_TYPE_NOTEQ, "!=")
				i++
			}
			break
		case '<':
			i++
			if i < len(buff) && buff[i] == '=' {
				t = NewToken(TOKEN_TYPE_LESSEQ, "<=")
				i++
			} else {
				t = NewToken(TOKEN_TYPE_LESS, "<")
			}
			break
		case '>':
			i++
			if i < len(buff) && buff[i] == '=' {
				t = NewToken(TOKEN_TYPE_GREATEREQ, ">=")
				i++
			} else {
				t = NewToken(TOKEN_TYPE_GREATER, ">")
			}
			break
		case ';':
			t = NewToken(TOKEN_TYPE_SC, ";")
			i++
			break
		case '{':
			t = NewToken(TOKEN_TYPE_LB, "{")
			i++
			break
		case '}':
			t = NewToken(TOKEN_TYPE_RB, "}")
			i++
			break
		case '[':
			t = NewToken(TOKEN_TYPE_LSB, "[")
			i++
			break
		case ']':
			t = NewToken(TOKEN_TYPE_RSB, "]")
			i++
			break
		case ',':
			t = NewToken(TOKEN_TYPE_COMMA, ",")
			i++
			break
		case '"':
			i++
			nl := i
			for i < len(buff) && buff[i] != '"' { i++ }
			if i >= len(buff) || buff[i] != '"' {
				return nil, fmt.Errorf("Error: invalid string")
			}
			t = NewToken(TOKEN_TYPE_STRINGVAL, buff[nl:i])
			i++
		case ':':
			i++
			if i < len(buff) && buff[i] == '=' {
				t = NewToken(TOKEN_TYPE_DEFOP, ":=")
				i++
			} else {
				t = NewToken(TOKEN_TYPE_COLON, ":")
			}
		case '.':
			t = NewToken(TOKEN_TYPE_DOT, ".")
			i++
		case '`':
			i++
			for i < len(buff) && buff[i] != '`' { i++ }
			if i >= len(buff) || buff[i] != '`' {
				return nil, fmt.Errorf("Error: invalid comment")
			}
			i++
			continue
		case '\'':
			i++
			if i + 1 >= len(buff) || buff[i + 1] != '\'' {
				return nil, fmt.Errorf("Error: invalid character syntax")
			}
			t = NewToken(TOKEN_TYPE_CHARVAL, string(buff[i]))
			i += 2
		default:
			if isnumber(c) {
				nl := i
				i++
				for i < len(buff) && isnumber(buff[i]) { i++ }
				t = NewToken(TOKEN_TYPE_NUMBER, buff[nl:i])
			} else if isidn(c) {
				nl := i
				i++
				for i < len(buff) && isidn(buff[i]) { i++ }
				val := buff[nl:i]
				switch val {
				case "if":
					t = NewToken(TOKEN_TYPE_IF, val)
				case "else":
					t = NewToken(TOKEN_TYPE_ELSE, val)
				case "while":
					t = NewToken(TOKEN_TYPE_WHILE, val)
				case "switch":
					t = NewToken(TOKEN_TYPE_SWITCH, val)
				case "case":
					t = NewToken(TOKEN_TYPE_CASE, val)
				case "default":
					t = NewToken(TOKEN_TYPE_DEFAULT, val)
				case "def":
					t = NewToken(TOKEN_TYPE_DEF, val)
				case "ret":
					t = NewToken(TOKEN_TYPE_RET, val)
				case "iota":
					t = NewToken(TOKEN_TYPE_IOTA, val)
				case "int":
					t = NewToken(TOKEN_TYPE_INT, val)
				case "string":
					t = NewToken(TOKEN_TYPE_STRING, val)
				case "byte":
					t = NewToken(TOKEN_TYPE_BYTE, val)
				default:
					t = NewToken(TOKEN_TYPE_IDN, val)
				}
			}
			break
		}
		if t == nil {
			return nil, fmt.Errorf("Error: unrecognized token: %c", c)
		}
		tokens.append(t)
	}
	return tokens, nil
}

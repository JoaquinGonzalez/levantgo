package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

type Scanner struct {
	r *bytes.Reader
	cb byte
	tcache []*Token
	Token *Token
}

func NewScanner(stream io.Reader) (*Scanner, error) {
	sb, err := io.ReadAll(stream)
	if err != nil {
		return nil, err
	}
	return &Scanner{
		r: bytes.NewReader(sb),
		tcache: []*Token{},
	}, nil
}

func (s *Scanner) Next() error {
	var err error

	if len(s.tcache) > 0 {
		s.Token = s.tcache[0]
		s.tcache = s.tcache[1:]
		return nil
	}
	s.Token, err = s.Scan()
	return err
}

func (s *Scanner) Scan() (*Token, error) {
	var lc byte
	var err error

	lc = 0
scan:
	s.cb, err = s.r.ReadByte()
	if err == io.EOF {
		return nil, err
	}
	if lc != 0 {
		if lc != s.cb {
			switch s.cb {
			case '=':
				switch lc {
				case '!':
					lc = 0
					return NewToken(TOKEN_TYPE_NOTEQ, "!="), nil
				case '<':
					lc = 0
					return NewToken(TOKEN_TYPE_LESSEQ, "<="), nil
				case '>':
					lc = 0
					return NewToken(TOKEN_TYPE_GREATEREQ, ">="), nil
				case ':':
					lc = 0
					return NewToken(TOKEN_TYPE_DEFOP, ":="), nil
				}
			default:
				switch lc {
				case '=':
					lc = 0
					return NewToken(TOKEN_TYPE_ASSIGN, "="), nil
				case '<':
					lc = 0
					return NewToken(TOKEN_TYPE_LESS, "<"), nil
				case '>':
					lc = 0
					return NewToken(TOKEN_TYPE_GREATER, ">"), nil
				case ':':
					lc = 0
					return NewToken(TOKEN_TYPE_COLON, ":"), nil
				}
			}
			return nil, fmt.Errorf("[scanner] Error: invalid operator: %c", lc)
		}
		switch lc {
		case '&':
			lc = 0
			return NewToken(TOKEN_TYPE_AND, "&&"), nil
		case '|':
			lc = 0
			return NewToken(TOKEN_TYPE_OR, "||"), nil
		case '=':
			lc = 0
			return NewToken(TOKEN_TYPE_EQ, "=="), nil
		}
		return nil, fmt.Errorf("[scanner] Error: invalid operator: %c", lc)
	}
	switch s.cb {
	case ' ':
		fallthrough
	case '\t':
		fallthrough
	case '\n':
		goto scan
	case '+':
		return NewToken(TOKEN_TYPE_PLUS, "+"), nil
	case '-':
		return NewToken(TOKEN_TYPE_MINUS, "-"), nil
	case '*':
		return NewToken(TOKEN_TYPE_TIMES, "*"), nil
	case '/':
		return NewToken(TOKEN_TYPE_DIV, "/"), nil
	case '(':
		return NewToken(TOKEN_TYPE_LP, "("), nil
	case ')':
		return NewToken(TOKEN_TYPE_RP, ")"), nil
	case ';':
		return NewToken(TOKEN_TYPE_SC, ";"), nil
	case '{':
		return NewToken(TOKEN_TYPE_LB, "{"), nil
	case '}':
		return NewToken(TOKEN_TYPE_RB, "}"), nil
	case '[':
		return NewToken(TOKEN_TYPE_LSB, "["), nil
	case ']':
		return NewToken(TOKEN_TYPE_RSB, "]"), nil
	case ',':
		return NewToken(TOKEN_TYPE_COMMA, ","), nil
	case '.':
		return NewToken(TOKEN_TYPE_DOT, "."), nil
	case '&':
		fallthrough
	case '|':
		fallthrough
	case '=':
		fallthrough
	case '!':
		fallthrough
	case '<':
		fallthrough
	case '>':
		fallthrough
	case ':':
		lc = s.cb
		goto scan
	case '"':
		return s.scanString()
	case '`':
		err = s.skipComment()
		if err != nil {
			return nil, err
		}
		goto scan
	case '\'':
		return s.scanChar()
	default:
		if isnumber(s.cb) {
			return s.scanNumber()
		} else if isidn(s.cb) {
			return s.scanIdn()
		}
	}
	return nil, fmt.Errorf("[scanner] Error: unrecognized character")
}

func (s *Scanner) Skip(ttype int) error {
	err := s.Next()
	if err != nil {
		return err
	}
	if s.Token.ttype != ttype {
		return fmt.Errorf("[scanner] Error: expecting '%s'", tokennames[ttype])
	}
	return nil
}

func (s *Scanner) Peek(n int, ttype int) bool {
	var err error
	tc := []*Token{}

	for ; n > 0; n-- {
		err = s.Next()
		if err != nil {
			return false
		}
		tc = append(tc, s.Token)
	}
	s.tcache = append(s.tcache, tc...)
	if s.Token.ttype != ttype {
		return false
	}
	return true
}

func (s *Scanner) Advance(n int) error {
	for ; n > 0; n-- {
		err := s.Next()
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Scanner) skipComment() error {
	for {
		cb, err := s.r.ReadByte()
		if err != nil {
			return err
		}
		if cb == '`' {
			return nil
		}
	}
}

func (s *Scanner) scanString() (*Token, error) {
	var err error
	val := []byte{}

	for {
		s.cb, err = s.r.ReadByte()
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if s.cb == '"' || errors.Is(err, io.EOF) {
			break
		}
		val = append(val, s.cb)
	}
	if s.cb != '"' {
		return nil, fmt.Errorf("[scanner] Error: unclosed string")
	}
	token := NewToken(TOKEN_TYPE_STRINGVAL, string(val))
	return token, err
}

func (s *Scanner) scanChar() (*Token, error) {
	b, err := s.r.ReadByte()
	if err != nil {
		return nil, err
	}
	if b >= 128 {
		return nil, fmt.Errorf("[scanner] Error: invalid character")
	}
	s.cb, err = s.r.ReadByte()
	if err != nil {
		return nil, err
	}
	if s.cb != '\'' {
		return nil, fmt.Errorf("[scanner] Error: unclosed character")
	}
	return NewToken(TOKEN_TYPE_CHARVAL, string(s.cb)), err
}

func (s *Scanner) scanNumber() (*Token, error) {
	var err error
	val := []byte{s.cb}

	for {
		s.cb, err = s.r.ReadByte()
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if !isnumber(s.cb) {
			s.r.UnreadByte()
			break
		}
		if !errors.Is(err, io.EOF) {
			val = append(val, s.cb)
		}
	}
	return NewToken(TOKEN_TYPE_NUMBER, string(val)), nil
}

func (s *Scanner) scanIdn() (*Token, error) {
	var err error
	val := []byte{s.cb}

	for {
		s.cb, err = s.r.ReadByte()
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if !isidn(s.cb) {
			s.r.UnreadByte()
			break
		}
		if !errors.Is(err, io.EOF) {
			val = append(val, s.cb)
		}
	}
	idn := string(val)
	switch idn {
	case "if":
		return NewToken(TOKEN_TYPE_IF, idn), nil
	case "else":
		return NewToken(TOKEN_TYPE_ELSE, idn), nil
	case "while":
		return NewToken(TOKEN_TYPE_WHILE, idn), nil
	case "switch":
		return NewToken(TOKEN_TYPE_SWITCH, idn), nil
	case "case":
		return NewToken(TOKEN_TYPE_CASE, idn), nil
	case "default":
		return NewToken(TOKEN_TYPE_DEFAULT, idn), nil
	case "def":
		return NewToken(TOKEN_TYPE_DEF, idn), nil
	case "ret":
		return NewToken(TOKEN_TYPE_RET, idn), nil
	case "iota":
		return NewToken(TOKEN_TYPE_IOTA, idn), nil
	case "int":
		return NewToken(TOKEN_TYPE_INT, idn), nil
	case "string":
		return NewToken(TOKEN_TYPE_STRING, idn), nil
	case "byte":
		return NewToken(TOKEN_TYPE_BYTE, idn), nil
	default:
		return NewToken(TOKEN_TYPE_IDN, idn), nil
	}
}

func isidn(c byte) bool {
	return c >= 65 && c <= 90 || c >= 97 && c <= 122 || c == 95
}

func isnumber(c byte) bool {
	return c >= 48 && c <= 57
}

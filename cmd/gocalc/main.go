package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

const (
	TOKEN_TYPE_NUMBER = iota
	TOKEN_TYPE_PLUS   = iota
	TOKEN_TYPE_MINUS  = iota
	TOKEN_TYPE_TIMES  = iota
	TOKEN_TYPE_DIV    = iota
	TOKEN_TYPE_LP     = iota
	TOKEN_TYPE_RP     = iota
	TOKEN_TYPE_IDN    = iota
	TOKEN_TYPE_EQUAL  = iota
	TOKEN_TYPE_SC     = iota
)

var precedence map[int]int = map[int]int{
	TOKEN_TYPE_NUMBER: 0,
	TOKEN_TYPE_IDN:    0,
	TOKEN_TYPE_LP:     1,
	TOKEN_TYPE_RP:     1,
	TOKEN_TYPE_TIMES:  2,
	TOKEN_TYPE_DIV:    2,
	TOKEN_TYPE_PLUS:   3,
	TOKEN_TYPE_MINUS:  3,
}

type Token struct {
	ttype int
	val string
	next *Token
}

func (t *Token) add(a *Token) {
	if t.next != nil {
		t.next.add(a)
	} else {
		t.next = a
	}
}

func (t *Token) print() {
	switch t.ttype {
	case TOKEN_TYPE_NUMBER:
		fmt.Printf("TOKEN NUMBER = %s\n", t.val)
		break
	case TOKEN_TYPE_PLUS:
		fmt.Printf("TOKEN +\n")
		break
	case TOKEN_TYPE_MINUS:
		fmt.Printf("TOKEN -\n")
		break
	case TOKEN_TYPE_TIMES:
		fmt.Printf("TOKEN *\n")
		break
	case TOKEN_TYPE_DIV:
		fmt.Printf("TOKEN /\n")
		break
	case TOKEN_TYPE_LP:
		fmt.Printf("TOKEN (\n")
		break
	case TOKEN_TYPE_RP:
		fmt.Printf("TOKEN )\n")
		break
	}
}

type AstDecl struct {
	token *Token
	next *AstDecl
	expr *AstNode
}

func (decl *AstDecl) add(d *AstDecl) {
	if decl.next != nil {
		decl.next.add(d)
	} else {
		decl.next = d
	}
}

func (decl *AstDecl) find(idn string) (*AstNode, bool) {
	if decl.token == nil {
		return nil, false
	}
	if decl.token.val == idn {
		return decl.expr, true
	} else {
		if decl.next != nil {
			return decl.next.find(idn)
		} else {
			return nil, false
		}
	}
}

type AstNode struct {
	token  *Token
	left   *AstNode
	right  *AstNode
	st     *AstNode
	next   *AstNode
	lp     *AstNode
	inlp  bool
	dir    int
}

func (ast *AstNode) push(n *AstNode) {
	if ast.lp == nil {
		ast.lp = n
	} else {
		if ast.lp.next != nil {
			ast.lp.push(n)
		} else {
			ast.lp.next = n
		}
	}
}

func (ast *AstNode) pop() *AstNode {
	var tmp *AstNode

	if ast.lp == nil {
		return nil
	} else {
		tmp = ast.lp
		ast.lp = ast.lp.next
		return tmp
	}
}

type Ast struct {
	expr *AstNode
	decls *AstDecl
}

var ast *Ast

func ast_expr(root *AstNode, t *Token) {
	rp := precedence[root.token.ttype]
	tp := precedence[t.ttype]
	lp := false
	if root.token.ttype == TOKEN_TYPE_LP {
		if root.right == nil {
			lp = true
			ast.expr.inlp = true
			ast.expr.st = nil
			if t.ttype == TOKEN_TYPE_RP {
				if ast.expr.pop() == nil {
					ast.expr.inlp = false
				}
				root.right = &AstNode{
					token: t,
					left: nil,
					right: nil,
					st: nil,
					next: nil,
				}
			} else {
				if root.left == nil {
					root.left = &AstNode{
						token: t,
						left: nil,
						right: nil,
						st: nil,
						next: nil,
					}
				} else {
					ast.expr.st = root
					ast.expr.dir = 1
					ast_expr(root.left, t)
				}
			}
		}
	}
	if lp { return }
	if root == ast.expr && ast.expr.lp != nil && ast.expr.inlp {
		ast_expr(ast.expr.lp, t)
		return
	}
	if tp >= rp {
		var tmp *AstNode

		tmp = ast.expr.st
		if tmp != nil {
			if ast.expr.dir == 1 {
				tmp.left = &AstNode{
					token: t,
					left: root,
					right: nil,
					st: nil,
					next: nil,
				}
				if t.ttype == TOKEN_TYPE_LP {
					ast.expr.push(tmp.left)
				}
			} else if ast.expr.dir == 2 {
				tmp.right = &AstNode{
					token: t,
					left: root,
					right: nil,
					st: nil,
					next: nil,
				}
				if t.ttype == TOKEN_TYPE_LP {
					ast.expr.push(tmp.right)
				}
			}
		} else {
			node := &AstNode{
				token: t,
				left: ast.expr,
				right: nil,
				st: nil,
				next: nil,
				lp: nil,
			}
			if t.ttype == TOKEN_TYPE_LP {
				ast.expr.push(node)
			}
			ast.expr = node
		}
	} else {
		ast.expr.st = nil
		if root.left == nil {
			root.left = &AstNode{
				token: t,
				left: nil,
				right: nil,
				st: nil,
				next: nil,
			}
			if t.ttype == TOKEN_TYPE_LP {
				ast.expr.push(root.left)
			}
		} else {
			if root.right == nil {
				root.right = &AstNode{
					token: t,
					left: nil,
					right: nil,
					st: nil,
					next: nil,
				}
				if t.ttype == TOKEN_TYPE_LP {
					ast.expr.push(root.right)
				}
			} else {
				ast.expr.st = root
				ast.expr.dir = 2
				ast_expr(root.right, t)
			}
		}
	}
}

func (root *AstNode) print(depth int) {
	for i := 0; i < depth; i++ {
		fmt.Printf("---")
	}
	root.token.print()
	if root.left != nil {
		for i := 0; i < depth; i++ {
			fmt.Printf("---")
		}
		fmt.Printf("LEFT\n")
		for i := 0; i < depth; i++ {
			fmt.Printf("---")
		}
		root.left.print(depth + 1)
	}
	if root.right != nil {
		for i := 0; i < depth; i++ {
			fmt.Printf("---")
		}
		fmt.Printf("RIGHT\n")
		for i := 0; i < depth; i++ {
			fmt.Printf("---")
		}
		root.right.print(depth + 1)
	}
}

func eval(expr *AstNode) (float64, error) {
	if expr == nil {
		return 0, errors.New("Error: invalid operation")
	}
	switch expr.token.ttype {
	case TOKEN_TYPE_NUMBER:
		n, err := strconv.ParseFloat(expr.token.val, 10)
		if err != nil {
			return 0, errors.New("Error: cannot evaluate number")
		}
		return n, nil
	case TOKEN_TYPE_PLUS:
		l, err := eval(expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval(expr.right)
		if err != nil {
			return 0, err
		}
		return l + r, nil
	case TOKEN_TYPE_MINUS:
		l, err := eval(expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval(expr.right)
		if err != nil {
			return 0, err
		}
		return l - r, nil
	case TOKEN_TYPE_TIMES:
		l, err := eval(expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval(expr.right)
		if err != nil {
			return 0, err
		}
		return l * r, nil
	case TOKEN_TYPE_DIV:
		l, err := eval(expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval(expr.right)
		if err != nil {
			return 0, err
		}
		return l / r, nil
	case TOKEN_TYPE_LP:
		if expr.right == nil || expr.right.token.ttype != TOKEN_TYPE_RP {
			return 0, errors.New("Error: unclosed parenthesis")
		}
		l, err := eval(expr.left)
		if err != nil {
			return 0, err
		}
		return l, nil
	case TOKEN_TYPE_IDN:
		if ast.decls == nil {
			return 0, errors.New("Error: undefined variable")
		}
		if expr, ok := ast.decls.find(expr.token.val); ok {
			return eval(expr)
		}
		return 0, errors.New("Error: undefined variable")
	default:
		return 0, errors.New("Error: cannot eveluate token")
	}
}

func parse(tokens *Token) (*AstNode, error) {
	ast = &Ast{
		expr: nil,
		decls: nil,
	}
	token := tokens
	ok := true
	for token != nil {
		if  token.ttype == TOKEN_TYPE_IDN &&
		token.next != nil &&
		token.next.ttype == TOKEN_TYPE_EQUAL {
			tdecl := token
			token = token.next.next
			for token != nil {
				if token.ttype == TOKEN_TYPE_SC {
					break
				}
				if ast.expr == nil {
					ast.expr = &AstNode{
						token: token,
						left: nil,
						right: nil,
						st: nil,
						next: nil,
						lp: nil,
					}
				} else {
					ast_expr(ast.expr, token)
				}
				token = token.next
			}
			d := &AstDecl{
				token: tdecl,
				expr: ast.expr,
				next: nil,
			}
			if ast.decls == nil {
				ast.decls = d
			} else {
				ast.decls.add(d)
			}
			ast.expr = nil
			if token == nil {
				break
			}
		  } else {
			if ast.expr == nil {
				ast.expr = &AstNode{
					token: token,
					left: nil,
					right: nil,
					st: nil,
					next: nil,
					lp: nil,
				}
			} else {
				ast_expr(ast.expr, token)
			}
		}
		/*
		ast.print(0)
		fmt.Println("==============")
		*/
		token = token.next
	}
	if ok {
		return ast.expr, nil
	}
	return nil, errors.New("Error: parser error")
}

func lex(buff string) (*Token, error) {
	var tokens *Token

	isidn := func(c byte) bool {
		return c >= 65 && c <= 90 || c >= 97 && c <= 122
	}
	isnumber := func(c byte) bool {
		return c >= 48 && c <= 57
	}
	tokens = nil
	ok := true
	i := 0
	for i < len(buff) {
		var t *Token
		c := buff[i]
		t = nil

		switch c {
		case ' ':
			i++
			continue
		case '\n':
			i++
			continue
		case '+':
			t = &Token{
				ttype: TOKEN_TYPE_PLUS,
				next: nil,
			}
			i++
			break
		case '-':
			t = &Token{
				ttype: TOKEN_TYPE_MINUS,
				next: nil,
			}
			i++
			break
		case '*':
			t = &Token{
				ttype: TOKEN_TYPE_TIMES,
				next: nil,
			}
			i++
			break
		case '/':
			t = &Token{
				ttype: TOKEN_TYPE_DIV,
				next: nil,
			}
			i++
			break
		case '(':
			t = &Token{
				ttype: TOKEN_TYPE_LP,
				next: nil,
			}
			i++
			break
		case ')':
			t = &Token{
				ttype: TOKEN_TYPE_RP,
				next: nil,
			}
			i++
			break
		case '=':
			t = &Token{
				ttype: TOKEN_TYPE_EQUAL,
				next: nil,
			}
			i++
			break
		case ';':
			t = &Token{
				ttype: TOKEN_TYPE_SC,
				next: nil,
			}
			i++
			break
		default:
			if isnumber(c) {
				nl := i
				i++
				for i < len(buff) && isnumber(buff[i]) { i++ }
				val := buff[nl:i]
				t = &Token{
					ttype: TOKEN_TYPE_NUMBER,
					val: val,
					next: nil,
				}
			} else if isidn(c) {
				nl := i
				i++
				for i < len(buff) && isidn(buff[i]) { i++ }
				val := buff[nl:i]
				t = &Token{
					ttype: TOKEN_TYPE_IDN,
					val: val,
					next: nil,
				}
			} else {
				fmt.Println(c)
			}
			break
		}
		if t == nil {
			ok = false
			break
		}
		if tokens == nil {
			tokens = t
		} else {
			tokens.add(t)
		}
	}
	if ok { return tokens, nil }
	return nil, errors.New("Error: invalid token")
}

var tokens *Token

func main() {
	var err error

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: invalid usage\n")
		os.Exit(1)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	defer f.Close()
	program, err := io.ReadAll(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	//input := os.Args[1]
	input := string(program)
	tokens, err = lex(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	expr, err := parse(tokens)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	res, err := eval(ast)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	fmt.Printf("%f\n", res)
}

package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	TOKEN_TYPE_NUMBER = 0
	TOKEN_TYPE_PLUS   = 1
	TOKEN_TYPE_MINUS  = 2
	TOKEN_TYPE_TIMES  = 3
	TOKEN_TYPE_DIV    = 4
	TOKEN_TYPE_LP     = 5
	TOKEN_TYPE_RP     = 6
)

var precedence map[int]int = map[int]int{
	TOKEN_TYPE_NUMBER: 0,
	TOKEN_TYPE_PLUS: 3,
	TOKEN_TYPE_MINUS: 3,
	TOKEN_TYPE_TIMES: 2,
	TOKEN_TYPE_DIV: 2,
	TOKEN_TYPE_LP: 1,
	TOKEN_TYPE_RP: 1,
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

var ast *AstNode

func ast_expr(root *AstNode, t *Token) {
	rp := precedence[root.token.ttype]
	tp := precedence[t.ttype]
	lp := false
	if root.token.ttype == TOKEN_TYPE_LP {
		if root.right == nil {
			lp = true
			ast.inlp = true
			ast.st = nil
			if t.ttype == TOKEN_TYPE_RP {
				if ast.pop() == nil {
					ast.inlp = false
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
					ast.st = root
					ast.dir = 1
					ast_expr(root.left, t)
				}
			}
		}
	}
	if lp { return }
	if root == ast && ast.lp != nil && ast.inlp {
		ast_expr(ast.lp, t)
		return
	}
	if tp >= rp {
		var tmp *AstNode

		tmp = ast.st
		if tmp != nil {
			if ast.dir == 1 {
				tmp.left = &AstNode{
					token: t,
					left: root,
					right: nil,
					st: nil,
					next: nil,
				}
				if t.ttype == TOKEN_TYPE_LP {
					ast.push(tmp.left)
				}
			} else if ast.dir == 2 {
				tmp.right = &AstNode{
					token: t,
					left: root,
					right: nil,
					st: nil,
					next: nil,
				}
				if t.ttype == TOKEN_TYPE_LP {
					ast.push(tmp.right)
				}
			}
		} else {
			node := &AstNode{
				token: t,
				left: ast,
				right: nil,
				st: nil,
				next: nil,
				lp: nil,
			}
			if t.ttype == TOKEN_TYPE_LP {
				ast.push(node)
			}
			ast = node
		}
	} else {
		ast.st = nil
		if root.left == nil {
			root.left = &AstNode{
				token: t,
				left: nil,
				right: nil,
				st: nil,
				next: nil,
			}
			if t.ttype == TOKEN_TYPE_LP {
				ast.push(root.left)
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
					ast.push(root.right)
				}
			} else {
				ast.st = root
				ast.dir = 2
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

func eval(ast *AstNode) (float64, error) {
	if ast == nil {
		return 0, errors.New("Error: invalid operation")
	}
	switch ast.token.ttype {
	case TOKEN_TYPE_NUMBER:
		n, err := strconv.ParseFloat(ast.token.val, 10)
		if err != nil {
			return 0, errors.New("Error: cannot evaluate number")
		}
		return n, nil
	case TOKEN_TYPE_PLUS:
		l, err := eval(ast.left)
		if err != nil {
			return 0, err
		}
		r, err := eval(ast.right)
		if err != nil {
			return 0, err
		}
		return l + r, nil
	case TOKEN_TYPE_MINUS:
		l, err := eval(ast.left)
		if err != nil {
			return 0, err
		}
		r, err := eval(ast.right)
		if err != nil {
			return 0, err
		}
		return l - r, nil
	case TOKEN_TYPE_TIMES:
		l, err := eval(ast.left)
		if err != nil {
			return 0, err
		}
		r, err := eval(ast.right)
		if err != nil {
			return 0, err
		}
		return l * r, nil
	case TOKEN_TYPE_DIV:
		l, err := eval(ast.left)
		if err != nil {
			return 0, err
		}
		r, err := eval(ast.right)
		if err != nil {
			return 0, err
		}
		return l / r, nil
	case TOKEN_TYPE_LP:
		if ast.right == nil || ast.right.token.ttype != TOKEN_TYPE_RP {
			return 0, errors.New("Error: unclosed parenthesis")
		}
		l, err := eval(ast.left)
		if err != nil {
			return 0, err
		}
		return l, nil
	default:
		return 0, errors.New("Error: cannot eveluate token")
	}
}

func parse(tokens *Token) (*AstNode, error) {
	ast = nil
	token := tokens
	ok := true
	for token != nil {
		if ast == nil {
			ast = &AstNode{
				token: token,
				left: nil,
				right: nil,
				st: nil,
				next: nil,
				lp: nil,
			}
		} else {
			ast_expr(ast, token)
		}
		/*
		ast.print(0)
		fmt.Println("==============")
		*/
		token = token.next
	}
	if ok {
		return ast, nil
	}
	return nil, errors.New("Error: parser error")
}

func lex(buff string) (*Token, error) {
	var tokens *Token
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
	expr := os.Args[1]
	tokens, err = lex(expr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	ast, err := parse(tokens)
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

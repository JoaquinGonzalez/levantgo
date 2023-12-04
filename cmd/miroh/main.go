/*
 * Copyright 2023 Joaquin Gonzalez <njoaquindev@gmail.com>
 * see LICENSE.txt for details
 */
package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"flag"
)

const (
	TOKEN_TYPE_NUMBER = 0
	TOKEN_TYPE_PLUS   = 1
	TOKEN_TYPE_MINUS  = 2
	TOKEN_TYPE_TIMES  = 3
	TOKEN_TYPE_DIV    = 4
	TOKEN_TYPE_LP     = 5
	TOKEN_TYPE_RP     = 6
	TOKEN_TYPE_IDN    = 7
	TOKEN_TYPE_EQUAL  = 8
	TOKEN_TYPE_SC     = 9
	TOKEN_TYPE_COMMA  = 10
	TOKEN_TYPE_FN     = 11
	TOKEN_TYPE_AND    = 12
	TOKEN_TYPE_OR     = 13
	TOKEN_TYPE_LT     = 14
	TOKEN_TYPE_GT     = 15
	TOKEN_TYPE_LET    = 16
	TOKEN_TYPE_GET    = 17
	TOKEN_TYPE_EE     = 18
	TOKEN_TYPE_LB     = 19
	TOKEN_TYPE_RB     = 20
	TOKEN_TYPE_IF     = 21
)

var precedence map[int]int = map[int]int{
	TOKEN_TYPE_NUMBER: 0,
	TOKEN_TYPE_IDN:    0,
	TOKEN_TYPE_FN:     0,
	TOKEN_TYPE_EQUAL:  1,
	TOKEN_TYPE_LP:     1,
	TOKEN_TYPE_RP:     1,
	TOKEN_TYPE_TIMES:  2,
	TOKEN_TYPE_DIV:    2,
	TOKEN_TYPE_PLUS:   3,
	TOKEN_TYPE_MINUS:  3,
	TOKEN_TYPE_AND:    4,
	TOKEN_TYPE_OR:     4,
	TOKEN_TYPE_LT:     4,
	TOKEN_TYPE_GT:     4,
	TOKEN_TYPE_LET:    4,
	TOKEN_TYPE_GET:    4,
	TOKEN_TYPE_EE:     4,
}

var tokennames map[int]string = map[int]string{
	TOKEN_TYPE_NUMBER: "NUMBER",
	TOKEN_TYPE_IDN:    "IDENTIFIER",
	TOKEN_TYPE_FN:     "FUNCTION",
	TOKEN_TYPE_LP:     "LEFT PARENTHESIS",
	TOKEN_TYPE_RP:     "RIGHT PARENTHESIS",
	TOKEN_TYPE_TIMES:  "TIMES",
	TOKEN_TYPE_DIV:    "DIVISION",
	TOKEN_TYPE_PLUS:   "PLUS",
	TOKEN_TYPE_MINUS:  "MINUS",
	TOKEN_TYPE_AND:    "AND",
	TOKEN_TYPE_OR:     "OR",
	TOKEN_TYPE_LT:     "LESS THAN",
	TOKEN_TYPE_GT:     "GREATER THAN",
	TOKEN_TYPE_LET:    "LESS OR EQUAL THAN",
	TOKEN_TYPE_GET:    "GREATER OR EQUAL THAN",
	TOKEN_TYPE_EE:     "COMPARE EQUAL",
}

type FVal struct {
	idn    string
	params *AstNode
	next   *FVal
}

type Token struct {
	ttype int
	val   string
	fval  *FVal
	next  *Token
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
	case TOKEN_TYPE_AND:
		fmt.Printf("TOKEN &&\n")
		break
	case TOKEN_TYPE_EE:
		fmt.Printf("TOKEN ==\n")
		break
	case TOKEN_TYPE_IDN:
		fmt.Printf("TOKEN IDN = %s\n", t.val)
		break
	case TOKEN_TYPE_FN:
		fmt.Printf("TOKEN FN = %s\n", t.val)
		break
	}
}

type AstDecl struct {
	token *Token
	next *AstDecl
	expr *AstNode
	val interface{}
}

func (decl *AstDecl) add(d *AstDecl) {
	if decl.next != nil {
		decl.next.add(d)
	} else {
		decl.next = d
	}
}

func (decl *AstDecl) find(idn string) (*AstDecl, bool) {
	if decl.token == nil {
		return nil, false
	}
	if decl.token.val == idn {
		return decl, true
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

func (ast *AstNode) add(n *AstNode) {
	if ast.next != nil {
		ast.next.add(n)
	} else {
		ast.next = n
	}
}

func (ast *AstNode) push(n *AstNode) {
	if ast.lp == nil {
		ast.lp = n
	} else {
		n.next = ast.lp
		ast.lp = n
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

func (ast *AstNode) Type() int {
	return ast.token.ttype
}

func (ast *AstNode) Token() *Token {
	return ast.token
}

func (ast *AstNode) Expr() *AstNode {
	return ast
}

func (ast *AstNode) Body() []Stmt {
	return nil
}

type AstFnCall func(params []interface{}) (interface{}, error)

type AstFunc struct {
	idn string
	call AstFnCall
	next *AstFunc
}

func (fn *AstFunc) find(idn string) (AstFnCall, bool) {
	if fn.idn == idn {
		return fn.call, true
	} else {
		if fn.next != nil {
			return fn.next.find(idn)
		} else {
			return nil, false
		}
	}
}

func (fn *AstFunc) add(idn string, call AstFnCall) {
	if fn.next != nil {
		fn.next.add(idn, call)
	} else {
		fn.next = &AstFunc{
			idn: idn,
			call: call,
			next: nil,
		}
	}
}

type Ast struct {
	expr *AstNode
	decls *AstDecl
	funcs *AstFunc
	stmts []Stmt
	blocks *Block
}

type Stmt interface {
	Type() int
	Token() *Token
	Expr() *AstNode
	Body() []Stmt
}

type Block struct {
	token *Token
	condition *AstNode
	stmts []Stmt
	next *Block
}

func (b *Block) Token() *Token {
	return b.token
}

func (b *Block) Type() int {
	return b.token.ttype
}

func (b *Block) Expr() *AstNode {
	return b.condition
}

func (b *Block) Body() []Stmt {
	return b.stmts
}

func (b *Block) push(v *Block) {
	if b.next != nil {
		b.next.push(v)
	} else {
		b.next = v
	}
}

var ast *Ast

func ast_expr(root *AstNode, t *Token) {
	rp := precedence[root.token.ttype]
	tp := precedence[t.ttype]
	lp := false
	if root == ast.expr && ast.expr.lp != root && ast.expr.lp != nil && ast.expr.inlp {
		ast_expr(ast.expr.lp, t)
		return
	}
	if root.token.ttype == TOKEN_TYPE_LP {
		if root.right == nil {
			lp = true
			ast.expr.inlp = true
			ast.expr.st = nil
			if t.ttype == TOKEN_TYPE_RP {
				top := ast.expr.pop()
				ast.expr.inlp = false
				if top == nil {
					root.right = &AstNode{
						token: t,
						left: nil,
						right: nil,
						st: nil,
						next: nil,
					}
				} else {
					top.right = &AstNode{
						token: t,
						left: nil,
						right: nil,
						st: nil,
						next: nil,
					}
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
					if t.ttype == TOKEN_TYPE_LP {
						ast.expr.push(root.left)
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

func isboolexpr(expr *AstNode) bool {
	return expr.token.ttype == TOKEN_TYPE_AND ||
	       expr.token.ttype == TOKEN_TYPE_OR ||
	       expr.token.ttype == TOKEN_TYPE_LT ||
	       expr.token.ttype == TOKEN_TYPE_LET ||
	       expr.token.ttype == TOKEN_TYPE_GT ||
	       expr.token.ttype == TOKEN_TYPE_GET ||
	       expr.token.ttype == TOKEN_TYPE_EE
}

func eval(stmt Stmt) (interface{}, error) {
	if stmt == nil {
		return 0, errors.New("Error: invalid operation")
	}
	switch stmt.Type() {
	case TOKEN_TYPE_NUMBER:
		n, err := strconv.ParseFloat(stmt.Token().val, 10)
		if err != nil {
			return 0, errors.New("Error: cannot evaluate number")
		}
		return n, nil
	case TOKEN_TYPE_PLUS:
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(float64) + r.(float64), nil
	case TOKEN_TYPE_MINUS:
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(float64) - r.(float64), nil
	case TOKEN_TYPE_TIMES:
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(float64) * r.(float64), nil
	case TOKEN_TYPE_DIV:
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(float64) / r.(float64), nil
	case TOKEN_TYPE_LP:
		if stmt.Expr().right == nil || stmt.Expr().right.token.ttype != TOKEN_TYPE_RP {
			return 0, errors.New("Error: unclosed parenthesis")
		}
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		return l, nil
	case TOKEN_TYPE_IDN:
		if ast.decls == nil {
			return 0, fmt.Errorf("Error: undefined variable %s\n", stmt.Token().val)
		}
		if decl, ok := ast.decls.find(stmt.Expr().token.val); ok {
			return decl.val, nil
		}
		return 0, fmt.Errorf("Error: undefined variable %s\n", stmt.Token().val)
	case TOKEN_TYPE_FN:
		if ast.funcs == nil {
			return 0, errors.New("Error: undefined function")
		}
		if fn, ok := ast.funcs.find(stmt.Expr().token.val); ok {
			eparams := make([]interface{}, 0)
			param := stmt.Expr().token.fval.params
			for param != nil {
				val, err := eval(param)
				if err != nil {
					return 0, err
				}
				eparams = append(eparams, val.(float64))
				param = param.next
			}
			return fn(eparams)
		}
		return 0, errors.New("Error: undefined function")
	case TOKEN_TYPE_AND:
		/*
		if !isboolexpr(expr.left) || !isboolexpr(expr.right) {
			expr.left.token.print()
			expr.right.token.print()
			return 0, errors.New("Error: invalid value type")
		}
		*/
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(bool) && r.(bool), nil
	case TOKEN_TYPE_OR:
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(bool) || r.(bool), nil
	case TOKEN_TYPE_LT:
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(float64) < r.(float64), nil
	case TOKEN_TYPE_LET:
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(float64) <= r.(float64), nil
	case TOKEN_TYPE_GT:
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(float64) > r.(float64), nil
	case TOKEN_TYPE_GET:
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(float64) >= r.(float64), nil
	case TOKEN_TYPE_EE:
		l, err := eval(stmt.Expr().left)
		if err != nil {
			return 0, err
		}
		r, err := eval(stmt.Expr().right)
		if err != nil {
			return 0, err
		}
		return l.(float64) == r.(float64), nil
	case TOKEN_TYPE_EQUAL:
		if stmt.Expr().left.token.ttype != TOKEN_TYPE_IDN {
			return 0, errors.New("Error: syntax error can only assing to identifiers")
		}
		idn := stmt.Expr().left.token.val
		if decl, ok := ast.decls.find(idn); ok {
			dval, err := eval(stmt.Expr().right)
			if err != nil {
				return 0, err
			}
			decl.val = dval
			return dval, nil
		}
		return 0, fmt.Errorf("Error: cannoat assing value to variable: %s", stmt.Token().val)
	case TOKEN_TYPE_IF:
		c, err := eval(stmt.Expr())
		if err != nil {
			return 0, err
		}
		if c.(bool) {
			return 0, eval_stmts(stmt.Body())
		}
		return 0, nil
	default:
		return 0, fmt.Errorf("Error: cannot evaluate token: %d\n", stmt.Token().ttype)
	}
}

func eval_stmts(stmts []Stmt) error {
	for _, stmt := range stmts {
		_, err := eval(stmt)
		if err != nil {
			return err
		}
	}
	return nil
}

func parse_if(tokens *Token) *Token {
	token := tokens
	tokenif := token
	token = token.next.next
	token = parse_expr(token)
	b := &Block{
		token: tokenif,
		condition: ast.expr,
	}
	ast.expr = nil
	if ast.blocks == nil {
		ast.blocks = b
	} else {
		ast.blocks.push(b)
	}
	return token
}

func parse_decl(tokens *Token) *Token {
	token := tokens
	tdecl := token
	token = parse_expr(token)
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
	return token
}

func parse_fncall(tokens *Token) *Token {
	var params *AstNode
	tmpexpr := ast.expr
	token := tokens
	ftoken := &Token{
		ttype: TOKEN_TYPE_FN,
		val: token.val,
		next: nil,
		fval: nil,
	}
	token = token.next.next

	for token != nil {
		ast.expr = nil
		token = parse_expr(token)
		if params == nil {
			params = ast.expr
		} else {
			params.add(ast.expr)
		}
		if token.ttype == TOKEN_TYPE_RP {
			break
		}
		token = token.next
	}
	fval := &FVal{
		params: params,
	}
	ftoken.fval = fval
	ast.expr = tmpexpr
	if ast.expr == nil {
		ast.expr = &AstNode{
			token: ftoken,
			left: nil,
			right: nil,
			st: nil,
			next: nil,
			lp: nil,
		}
	} else {
		ast_expr(ast.expr, ftoken)
	}
	return token
}

func parse_expr(tokens *Token) *Token {
	token := tokens

	for token != nil {
		if token.ttype == TOKEN_TYPE_RP && ast.expr.lp == nil {
			break
		}
		if token.ttype == TOKEN_TYPE_SC || token.ttype == TOKEN_TYPE_COMMA || token.ttype == TOKEN_TYPE_LB {
			break
		}
		if token.ttype == TOKEN_TYPE_IDN &&
		          token.next != nil &&
			  token.next.ttype == TOKEN_TYPE_LP {
			token = parse_fncall(token)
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
				if token.ttype == TOKEN_TYPE_LP {
					ast.expr.push(ast.expr)
				}
			} else {
				ast_expr(ast.expr, token)
			}
		}
		token = token.next
	}
	return token
}

func parse(tokens *Token) error {
	ast = &Ast{
		expr: nil,
		decls: nil,
	}
	token := tokens

	for token != nil {
		if token.ttype == TOKEN_TYPE_LB {
			if ast.blocks == nil {
				return errors.New("Error: empty block")
			}
		} else if token.ttype == TOKEN_TYPE_RB {
			if ast.blocks == nil {
				return errors.New("Error: unclosed brackets")
			}
			ast.stmts = append(ast.stmts, ast.blocks)
			ast.blocks = ast.blocks.next
		} else if token.ttype == TOKEN_TYPE_IDN &&
		          token.next != nil &&
		          token.next.ttype == TOKEN_TYPE_EQUAL {
			token = parse_decl(token)
			if ast.expr == nil {
				return errors.New("Error: parsing error")
			}
			if ast.blocks != nil {
				ast.blocks.stmts = append(ast.blocks.stmts, ast.expr)
			} else {
				ast.stmts = append(ast.stmts, ast.expr)
			}
			ast.expr = nil
		} else if token.ttype == TOKEN_TYPE_IF {
			tokenif := token
			token = parse_expr(token.next)
			if ast.expr == nil {
				return errors.New("Error: parsing error")
			}
			b := &Block{
				token: tokenif,
				condition: ast.expr,
			}
			if ast.blocks == nil {
				ast.blocks = b
			} else {
				ast.blocks.push(b)
			}
			ast.expr = nil
		} else {
			token = parse_expr(token)
			if ast.expr == nil {
				return errors.New("Error: parsing error")
			}
			if ast.blocks != nil {
				ast.blocks.stmts = append(ast.blocks.stmts, ast.expr)
			} else {
				ast.stmts = append(ast.stmts, ast.expr)
			}
		}
		if token == nil {
			break
		}
		token = token.next
	}
	return nil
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
		case '\t':
			i++
			continue
		case '+':
			t = &Token{
				ttype: TOKEN_TYPE_PLUS,
				next: nil,
				fval: nil,
			}
			i++
			break
		case '-':
			t = &Token{
				ttype: TOKEN_TYPE_MINUS,
				next: nil,
				fval: nil,
			}
			i++
			break
		case '*':
			t = &Token{
				ttype: TOKEN_TYPE_TIMES,
				next: nil,
				fval: nil,
			}
			i++
			break
		case '/':
			t = &Token{
				ttype: TOKEN_TYPE_DIV,
				next: nil,
				fval: nil,
			}
			i++
			break
		case '(':
			t = &Token{
				ttype: TOKEN_TYPE_LP,
				next: nil,
				fval: nil,
			}
			i++
			break
		case ')':
			t = &Token{
				ttype: TOKEN_TYPE_RP,
				next: nil,
				fval: nil,
			}
			i++
			break
		case '=':
			i++
			if i < len(buff) && buff[i] == '=' {
				t = &Token{
					ttype: TOKEN_TYPE_EE,
					next: nil,
					fval: nil,
				}
				i++
			} else {
				t = &Token{
					ttype: TOKEN_TYPE_EQUAL,
					next: nil,
					fval: nil,
				}
			}
			break
		case ';':
			t = &Token{
				ttype: TOKEN_TYPE_SC,
				next: nil,
				fval: nil,
			}
			i++
			break
		case ',':
			t = &Token{
				ttype: TOKEN_TYPE_COMMA,
				next: nil,
				fval: nil,
			}
			i++
			break
		case '&':
			i++
			if i < len(buff) && buff[i] == '&' {
				t = &Token{
					ttype: TOKEN_TYPE_AND,
					next: nil,
					fval: nil,
				}
				i++
			}
			break
		case '|':
			i++
			if i < len(buff) && buff[i] == '|' {
				t = &Token{
					ttype: TOKEN_TYPE_OR,
					next: nil,
					fval: nil,
				}
				i++
			}
			break
		case '<':
			i++
			if i < len(buff) && buff[i] == '=' {
				t = &Token{
					ttype: TOKEN_TYPE_LET,
					next: nil,
					fval: nil,
				}
				i++
			} else {
				t = &Token{
					ttype: TOKEN_TYPE_LT,
					next: nil,
					fval: nil,
				}
			}
			break
		case '>':
			i++
			if i < len(buff) && buff[i] == '=' {
				t = &Token{
					ttype: TOKEN_TYPE_GET,
					next: nil,
					fval: nil,
				}
				i++
			} else {
				t = &Token{
					ttype: TOKEN_TYPE_GT,
					next: nil,
					fval: nil,
				}
			}
			break
		case '{':
			t = &Token{
				ttype: TOKEN_TYPE_LB,
				next: nil,
				fval: nil,
			}
			i++
			break
		case '}':
			t = &Token{
				ttype: TOKEN_TYPE_RB,
				next: nil,
				fval: nil,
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
					fval: nil,
				}
			} else if isidn(c) {
				nl := i
				i++
				for i < len(buff) && isidn(buff[i]) { i++ }
				val := buff[nl:i]
				switch val {
				case "if":
					t = &Token{
						ttype: TOKEN_TYPE_IF,
						next: nil,
						fval: nil,
					}
					break
				default:
					t = &Token{
						ttype: TOKEN_TYPE_IDN,
						val: val,
						next: nil,
						fval: nil,
					}
					break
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
	var filename string
	var input string

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: invalid usage\n")
		fmt.Fprintf(os.Stderr, "gocalc [-f <file>] <expr>\n")
		os.Exit(1)
	}
	flag.StringVar(&filename, "f", "", "Pass a file for input instead of expression")
	flag.Parse()

	if filename != "" {
		f, err := os.Open(filename)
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
		input = string(program)
	} else {
		input = os.Args[1]
	}
	tokens, err = lex(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	err = parse(tokens)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	ast.funcs = &AstFunc{
		idn: "pow",
		call: func(params []interface{}) (interface{}, error) {
			if len(params) < 2 {
				return 0, errors.New("Error: missing parameters")
			}
			return math.Pow(params[0].(float64), params[1].(float64)), nil
		},
		next: nil,
	}
	ast.funcs.add("sqrt", func(params []interface{}) (interface{}, error) {
		if len(params) < 1 {
			return 0, errors.New("Error: missing parameters")
		}
		return math.Sqrt(params[0].(float64)), nil
	})
	ast.funcs.add("print", func(params []interface{}) (interface{}, error) {
		if len(params) < 1 {
			return 0, errors.New("Error: missing parameters")
		}
		fmt.Println(fmt.Sprintf("%v", params[0]))
		return nil, nil
	})
	err = eval_stmts(ast.stmts)
	if err != nil {
		fmt.Fprintf(os.Stderr, err.Error())
		os.Exit(1)
	}
}

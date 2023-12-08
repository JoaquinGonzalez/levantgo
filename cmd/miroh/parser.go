package main

import "fmt"

const (
	STMT_EXPR = iota
	STMT_DECL
	STMT_IF
)

type Stmt interface {
	Type() int
}

type Decl struct {
	idn  string
	expr *AstNode
	val  interface{}
}

func NewDecl(idn string, expr *AstNode) *Decl {
	return &Decl{
		idn: idn,
		expr: expr,
	}
}

func (d *Decl) Type() int {
	return STMT_DECL
}

type StmtIf struct {
	condition *AstNode
	block *Block
	chain []*StmtIf
	stmtElse *Block
}

func NewStmtIf(condition *AstNode, block *Block) *StmtIf {
	return &StmtIf{
		condition: condition,
		block: block,
	}
}

func (sif *StmtIf) Type() int {
	return STMT_IF
}

type FnCallback func(params []interface{}) (interface{}, error)

type Block struct {
	Decls map[string]*Decl
	Stmts []Stmt
}

func NewBlock() *Block {
	return &Block{
		Decls: map[string]*Decl{},
	}
}

var globalFn map[string]FnCallback = map[string]FnCallback{}
func (b *Block) findFn(idn string) (FnCallback, bool) {
	c := globalFn[idn]
	if c != nil {
		return c, true
	}
	return nil, false
}

func (b *Block) findVar(idn string) (interface{}, bool) {
	v := b.Decls[idn]
	if v != nil {
		return v.val, true
	}
	return nil, false
}

func peek_token(litem *ListItem[*Token], n int, ttype int) bool {
	tmp := litem.advance(n)
	if tmp == nil {
		return false
	}
	return tmp.val.ttype == ttype
}

func parse_ast_expr(expr *AstNode, t *Token) error {
	_, ok := precedence[t.ttype]
	if !ok && t.ttype != TOKEN_TYPE_FN {
		return fmt.Errorf("Error: invalid expression")
	}
	ast_expr(expr, t)
	return nil
}

func parse_fnparam(litem *ListItem[*Token]) (*ListItem[*Token], error) {
	var err error
	currentExpr = nil
	exit := false
	lpcount := 0
	for litem != nil {
		token := litem.val
		switch token.ttype {
		case TOKEN_TYPE_LP:
			lpcount++
			ast_expr(currentExpr, token)
			break
		case TOKEN_TYPE_RP:
			if lpcount == 0 {
				exit = true
			} else {
				lpcount--
				ast_expr(currentExpr, token)
			}
			break
		case TOKEN_TYPE_COMMA:
			exit = true
			break
		case TOKEN_TYPE_IDN:
			litem, err = parse_idn(litem)
			if err != nil {
				return nil, err
			}
		default:
			if err = parse_ast_expr(currentExpr, token); err != nil {
				return nil, err
			}
			//ast_expr(currentExpr, token)
			break
		}
		if exit { break }
		litem = litem.next
	}
	return litem, nil
}

func parse_idn(litem *ListItem[*Token]) (*ListItem[*Token], error) {
	var err error
	token := litem.val
	if litem.next != nil {
		switch litem.next.val.ttype {
		case TOKEN_TYPE_LP:
			tmpexpr := currentExpr
			ftoken := NewToken(TOKEN_TYPE_FN, token.val)
			litem = litem.next.next
			for litem != nil {
				litem, err = parse_fnparam(litem)
				if err != nil {
					return nil, err
				}
				ftoken.fparams = append(ftoken.fparams, currentExpr)
				if litem == nil || litem.val.ttype == TOKEN_TYPE_RP {
					break
				}
				litem = litem.next
			}
			if litem == nil || litem.val.ttype != TOKEN_TYPE_RP {
				return nil, fmt.Errorf("Error: unclosed paranthesis in function call")
			}
			currentExpr = tmpexpr
			if err = parse_ast_expr(currentExpr, ftoken); err != nil {
				return nil, err
			}
			break
		case TOKEN_TYPE_ASSIGN:
			/*
			* TODO
			* implement assign inside expression
			*/
			break
		default:
			ast_expr(currentExpr, token)
			break
		}
	} else {
		ast_expr(currentExpr, token)
	}
	return litem, nil
}

func parse_expr(litem *ListItem[*Token]) (*ListItem[*Token], error) {
	var err error
	currentExpr = nil
	exit := false
	for litem != nil {
		token := litem.val
		switch token.ttype {
		case TOKEN_TYPE_SC:
			fallthrough
		case TOKEN_TYPE_LB:
			exit = true
			break
		case TOKEN_TYPE_IDN:
			litem, err = parse_idn(litem)
			if err != nil {
				return nil, err
			}
			break
		default:
			ast_expr(currentExpr, token)
			break
		}
		if exit { break }
		litem = litem.next
	}
	return litem, nil
}

func parse_if(litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	var err error
	litem, err = parse_expr(litem.next)
	if err != nil {
		return nil, err
	}
	if litem == nil || litem.val.ttype != TOKEN_TYPE_LB {
		return nil, fmt.Errorf("Error: invalid if syntax")
	}
	condition := currentExpr
	ifb := NewBlock()
	litem, err = parse_block(litem.next, ifb)
	if err != nil {
		return nil, err
	}
	ifstmt := NewStmtIf(condition, ifb)
	if litem.advance(1) != nil && litem.advance(1).val.ttype == TOKEN_TYPE_ELSE {
		if litem.advance(2) != nil && litem.advance(2).val.ttype != TOKEN_TYPE_LB { 
			return nil, fmt.Errorf("Error: invalid else syntax")
		}
		elseb := NewBlock()
		litem, err = parse_block(litem.advance(3), elseb)
		if err != nil {
			return nil, err
		}
		ifstmt.stmtElse = elseb
	}
	b.Stmts = append(b.Stmts, ifstmt)
	return litem, nil
}

func parse_block(litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	var err error
	for litem != nil {
		token := litem.val
		switch token.ttype {
		case TOKEN_TYPE_RB:
			return litem, nil
		case TOKEN_TYPE_IF:
			litem, err = parse_if(litem, b)
			if err != nil {
				return nil, err
			}
			break
		case TOKEN_TYPE_IDN:
			if litem.next != nil && litem.next.val.ttype == TOKEN_TYPE_ASSIGN {
				idn := litem.val.val
				litem, err = parse_expr(litem.next.next)
				if err != nil {
					return nil, err
				}
				d := NewDecl(idn, currentExpr)
				b.Stmts = append(b.Stmts, d)
				break
			}
			fallthrough
		default:
			litem, err = parse_expr(litem)
			if err != nil {
				return nil, err
			}
			b.Stmts = append(b.Stmts, currentExpr)
			break
		}
		if litem == nil {
			break
		}
		litem = litem.next
	}
	return litem, nil
}

func parse(litem *ListItem[*Token]) (*Block, error) {
	global := NewBlock()
	_, err := parse_block(litem, global)
	if err != nil {
		return nil, err
	}
	return global, nil
}

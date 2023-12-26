package main

import (
	"errors"
	"strconv"
	"fmt"
)

func eval_expr(b *Block, expr *AstNode) (interface{}, error) {
	if expr == nil {
		panic("Error: invalid operation")
	}
	switch expr.token.ttype {
	case TOKEN_TYPE_NUMBER:
		if expr.left != nil || expr.right != nil {
			return 0, fmt.Errorf("Error: invalid expression")
		}
		n, err := strconv.ParseInt(expr.token.val, 10, 64)
		if err != nil {
			return 0, errors.New("Error: cannot evaluate number")
		}
		return int64(n), nil
	case TOKEN_TYPE_PLUS:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l.(int64) + r.(int64), nil
	case TOKEN_TYPE_MINUS:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l.(int64) - r.(int64), nil
	case TOKEN_TYPE_TIMES:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l.(int64) * r.(int64), nil
	case TOKEN_TYPE_DIV:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l.(int64) / r.(int64), nil
	case TOKEN_TYPE_LP:
		if expr.right == nil || expr.right.token.ttype != TOKEN_TYPE_RP {
			return 0, errors.New("Error: unclosed parenthesis")
		}
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		return l, nil
	case TOKEN_TYPE_AND:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l.(bool) && r.(bool), nil
	case TOKEN_TYPE_OR:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l.(bool) || r.(bool), nil
	case TOKEN_TYPE_EQ:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l == r, nil
	case TOKEN_TYPE_NOTEQ:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l != r, nil
	case TOKEN_TYPE_LESS:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l.(int64) < r.(int64), nil
	case TOKEN_TYPE_LESSEQ:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l.(int64) <= r.(int64), nil
	case TOKEN_TYPE_GREATER:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l.(int64) > r.(int64), nil
	case TOKEN_TYPE_GREATEREQ:
		l, err := eval_expr(b, expr.left)
		if err != nil {
			return 0, err
		}
		r, err := eval_expr(b, expr.right)
		if err != nil {
			return 0, err
		}
		return l.(int64) >= r.(int64), nil
	case TOKEN_TYPE_IDN:
		if expr.left != nil || expr.right != nil {
			return 0, fmt.Errorf("Error: invalid expression")
		}
		if val, ok := b.findVar(expr.token.val); ok {
			return val, nil
		}
		return nil, fmt.Errorf("Error: undefined variable: %s", expr.token.val)
	case TOKEN_TYPE_FN:
		if decl, ok := b.findFn(expr.token.val); ok {
			if len(decl.params) != len(expr.token.params) {
				return nil, fmt.Errorf("Error: invalid parameter length")
			}
			for k := range decl.block.Decls {
				delete(decl.block.Decls, k)
			}
			for i, p := range expr.token.params {
				v, err := eval_expr(b, p)
				if err != nil {
					return nil, err
				}
				dvar := decl.params[i]
				if err = decl.block.defineVar(dvar); err != nil {
					return nil, err
				}
				if err = decl.block.assignVar(dvar.idn, v); err != nil {
					return nil, err
				}
			}
			return eval(decl.block)
		}
		if call, ok := globalFn[expr.token.val]; ok {
			eparams := []interface{}{}
			for _, p := range expr.token.params {
				v, err := eval_expr(b, p)
				if err != nil {
					return nil, err
				}
				eparams = append(eparams, v)
			}
			return call(eparams, b)
		}
		return nil, fmt.Errorf("Error: undefined function: %s", expr.token.val)
	case TOKEN_TYPE_ARRAY:
		eparams := []interface{}{}
		for _, p := range expr.token.params {
			v, err := eval_expr(b, p)
			if err != nil {
				return nil, err
			}
			eparams = append(eparams, v)
		}
		return eparams, nil
	case TOKEN_TYPE_ARRAYI:
		idn := expr.token.val
		vdecl, ok := b.findVar(idn)
		if !ok {
			return nil, fmt.Errorf("Error: undefined array")
		}
		vv := vdecl.val
		switch len(expr.token.params) {
		case 1:
			indexExpr := expr.token.params[0]
			v, err := eval_expr(b, indexExpr)
			if err != nil {
				return nil, err
			}
			index := int(v.(int64))
			switch vv.(type) {
			case string:
				avar := vv.(string)
				if index < 0 || len(avar) < index {
					return nil, fmt.Errorf("Error: array out of bounds")
				}
				return avar[index], nil
			default:
				avar := vv.([]interface{})
				if index < 0 || len(avar) < index {
					return nil, fmt.Errorf("Error: array out of bounds")
				}
				return avar[index], nil
			}
		case 2:
			indexLowExpr := expr.token.params[0]
			indexLowV, err := eval_expr(b, indexLowExpr)
			if err != nil {
				return nil, err
			}
			indexHightExpr := expr.token.params[1]
			indexHighV, err := eval_expr(b, indexHightExpr)
			if err != nil {
				return nil, err
			}
			indexLow := int(indexLowV.(int64))
			indexHigh := int(indexHighV.(int64))
			if indexLow < 0 || indexLow >= indexHigh {
				return nil, fmt.Errorf("Error: invalid array index range")
			}
			switch vv.(type) {
			case string:
				avar := vv.(string)
				if len(avar) < indexHigh {
					return nil, fmt.Errorf("Error: array out of bounds")
				}
				return avar[indexLow:indexHigh], nil
			default:
				avar := vv.([]interface{})
				if len(avar) < indexHigh {
					return nil, fmt.Errorf("Error: array out of bounds")
				}
				return avar[indexLow:indexHigh], nil
			}
		default:
			return nil, fmt.Errorf("Error: invalid array index")
		}
	case TOKEN_TYPE_STRINGVAL:
		return expr.token.val, nil
	default:
		return 0, fmt.Errorf("Error: cannot evaluate token: %s", expr.token)
	}
}

func eval_if(b *Block, sif *StmtIf) (interface{}, error) {
	c, err := eval_expr(b, sif.condition)
	if err != nil {
		return nil, err
	}
	if c.(bool) {
		return eval(sif.block)
	} else {
		if sif.stmtElse != nil {
			return eval(sif.stmtElse)
		}
	}
	return nil, nil
}

func eval_while(b *Block, swhile *StmtWhile) (interface{}, error) {
	c, err := eval_expr(b, swhile.condition)
	if err != nil {
		return nil, err
	}
	if c.(bool) {
		_, err = eval(swhile.block)
		if err != nil {
			return nil, err
		}
		return eval_while(b, swhile)
	}
	return nil, nil
}

func eval_decl_var(b *Block, decl *DeclVar) (interface{}, error) {
	return nil, b.defineVar(decl)
}

func eval_decl_fn(b *Block, decl *DeclFn) (interface{}, error) {
	b.Decls[decl.idn] = decl
	return nil, nil
}

func eval_assign(b *Block, stmt *StmtAssign) (interface{}, error) {
	v, err := eval_expr(b, stmt.expr)
	if err != nil {
		return nil, err
	}
	return v, b.assignVar(stmt.idn, v)
}

func eval_defop(b *Block, stmt *StmtDefOp) (interface{}, error) {
	v, err := eval_expr(b, stmt.expr)
	if err != nil {
		return nil, err
	}
	if !stmt.defined {
		dvar := NewDeclVar(stmt.idn, stmt.vtype)
		dvar.val = stmt.expr
		if err = b.defineVar(dvar); err != nil {
			return nil, err
		}
		stmt.defined = true
	} else {
		if !stmt.inloop {
			return nil, fmt.Errorf("Error: var already defined: %s", stmt.idn)
		}
	}
	if err = b.assignVar(stmt.idn, v); err != nil {
		return nil, err
	}
	return v, nil
}

func eval_ret(b *Block, stmt *StmtRet) (interface{}, error) {
	v, err := eval_expr(b, stmt.expr)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func eval_stmt(b *Block, stmt Stmt) (interface{}, error) {
	switch stmt.Type() {
	case STMT_EXPR:
		return eval_expr(b, stmt.(*AstNode))
	case STMT_DECL_VAR:
		return eval_decl_var(b, stmt.(*DeclVar))
	case STMT_DECL_FN:
		return eval_decl_fn(b, stmt.(*DeclFn))
	case STMT_ASSIGN:
		return eval_assign(b, stmt.(*StmtAssign))
	case STMT_DEFOP:
		return eval_defop(b, stmt.(*StmtDefOp))
	case STMT_IF:
		return eval_if(b, stmt.(*StmtIf))
	case STMT_WHILE:
		return eval_while(b, stmt.(*StmtWhile))
	case STMT_RET:
		return eval_ret(b, stmt.(*StmtRet))
	default:
		return 0, fmt.Errorf("Error: unrecognized statetment")
	}
}

var ret interface{}
func eval(b *Block) (interface{}, error) {
	for _, stmt := range b.Stmts {
		if b.isfn && ret != nil {
			tmp := ret
			ret = nil
			return tmp, nil
		}
		res, err := eval_stmt(b, stmt)
		if err != nil {
			return nil, err
		}
		if stmt.Type() == STMT_RET {
			ret = res
			return res, nil
		}
	}
	return nil, nil
}

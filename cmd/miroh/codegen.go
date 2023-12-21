package main

import (
	"fmt"
	"strings"
)

type AsmParam interface {
}

type AsmItr struct {
	opcode int
	params []AsmParam
}

const (
	ACC = iota
	X
)

var registers map[int]bool = map[int]bool{
	ACC: false,
	X: false,
}

var inif = false
var labelc = 0
func gen_expr(expr *AstNode, b *Block) error {
	switch expr.token.ttype {
	case TOKEN_TYPE_NUMBER:
		if !registers[ACC] {
			text.WriteString(fmt.Sprintf("\tmovl $%s, %%eax\n", expr.token.val))
			registers[ACC] = true
		} else if !registers[X] {
			text.WriteString(fmt.Sprintf("\tmovl $%s, %%ebx\n", expr.token.val))
			registers[X] = true
		}
		return nil
	case TOKEN_TYPE_IDN:
		if _, ok := b.findVar(expr.token.val); ok {
			if !registers[ACC] {
				text.WriteString(fmt.Sprintf("\tmovl %s, %%eax\n", expr.token.val))
				registers[ACC] = true
			} else if !registers[X] {
				text.WriteString(fmt.Sprintf("\tmovl %s, %%ebx\n", expr.token.val))
				registers[X] = true
			}
			return nil
		}
		return fmt.Errorf("Error: undefined varaible: %s", expr.token.val)
	case TOKEN_TYPE_PLUS:
		registers[ACC] = false
		if err := gen_expr(expr.left, b); err != nil {
			return err
		}
		var beg = false
		if !registers[X] {
			text.WriteString("\tpushl %eax\n")
			registers[ACC] = false
			beg = true
		}
		registers[X] = false
		if err := gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			text.WriteString("\tmovl %eax, %ebx\n")
			text.WriteString("\tpopl %eax\n")
		}
		text.WriteString("\tadd %ebx, %eax\n")
		return nil
	case TOKEN_TYPE_MINUS:
		registers[ACC] = false
		if err := gen_expr(expr.left, b); err != nil {
			return err
		}
		var beg = false
		if !registers[X] {
			text.WriteString("\tpushl %eax\n")
			registers[ACC] = false
			beg = true
		}
		registers[X] = false
		if err := gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			text.WriteString("\tmovl %eax, %ebx\n")
			text.WriteString("\tpopl %eax\n")
		}
		text.WriteString("\tsub %ebx, %eax\n")
		return nil
	case TOKEN_TYPE_TIMES:
		registers[ACC] = false
		if err := gen_expr(expr.left, b); err != nil {
			return err
		}
		var beg = false
		if !registers[X] {
			text.WriteString("\tpushl %eax\n")
			registers[ACC] = false
			beg = true
		}
		registers[X] = false
		if err := gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			text.WriteString("\tmovl %eax, %ebx\n")
			text.WriteString("\tpopl %eax\n")
		}
		text.WriteString("\timul %ebx\n")
		return nil
	case TOKEN_TYPE_DIV:
		registers[ACC] = false
		if err := gen_expr(expr.left, b); err != nil {
			return err
		}
		var beg = false
		if !registers[X] {
			text.WriteString("\tpushl %eax\n")
			registers[ACC] = false
			beg = true
		}
		registers[X] = false
		if err := gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			text.WriteString("\tmovl %eax, %ebx\n")
			text.WriteString("\tpopl %eax\n")
		}
		text.WriteString("\tidiv %ebx\n")
		return nil
	case TOKEN_TYPE_LP:
		if expr.right == nil || expr.right.token.ttype != TOKEN_TYPE_RP {
			return fmt.Errorf("Error: unclosed parenthesis")
		}
		if err := gen_expr(expr.left, b); err != nil {
			return err
		}
		return nil
	case TOKEN_TYPE_EQ:
		registers[ACC] = false
		if err := gen_expr(expr.left, b); err != nil {
			return err
		}
		if !registers[X] {
			registers[ACC] = false
		}
		registers[X] = false
		if err := gen_expr(expr.right, b); err != nil {
			return err
		}
		text.WriteString("\tcmp %ebx, %eax\n")
		text.WriteString(fmt.Sprintf("\tje L%d\n", labelc))
		return nil
	case TOKEN_TYPE_FN:
		if _, ok := b.findFn(expr.token.val); ok {
			text.WriteString(fmt.Sprintf("\tcall %s\n", expr.token.val))
			return nil
		}
		return fmt.Errorf("Error: undefined function: %s", expr.token.val)
	default:
		return fmt.Errorf("Error: unrecognized expr")
	}
}

func gen_fn(stmt *DeclFn, b *Block) error {
	text.WriteString(fmt.Sprintf("\t.globl %s\n", stmt.idn))
	text.WriteString(fmt.Sprintf("\t.type %s, @function\n", stmt.idn))
	text.WriteString(fmt.Sprintf("%s:\n", stmt.idn))
	if err := gen_block(stmt.block); err != nil {
		return err
	}
	text.WriteString("\tret\n")
	b.Decls[stmt.idn] = stmt
	return nil
}

func gen_var(decl *DeclVar, b *Block) error {
	b.defineVar(decl)
	data.WriteString(fmt.Sprintf("%s:\t.long 0\n", decl.idn))
	return nil
}

func gen_assign(stmt *StmtAssign, b *Block) error {
	if err := gen_expr(stmt.expr, b); err != nil {
		return err
	}
	if registers[X] {
		text.WriteString(fmt.Sprintf("\tmovl %%ebx, %s\n", stmt.idn))
	} else {
		text.WriteString(fmt.Sprintf("\tmovl %%eax, %s\n", stmt.idn))
	}
	return nil
}

func gen_if(stmt *StmtIf, b *Block) error {
	labelc++
	inif = true
	if err := gen_expr(stmt.condition, b); err != nil {
		return err
	}
	text.WriteString(fmt.Sprintf("L%d:\n", labelc))
	inif = false
	return gen_block(stmt.block)
}

func gen_stmt(stmt Stmt, b *Block) error {
	switch stmt.Type() {
	case STMT_EXPR:
		return gen_expr(stmt.(*AstNode), b)
	case STMT_DECL_FN:
		return gen_fn(stmt.(*DeclFn), b)
	case STMT_DECL_VAR:
		return gen_var(stmt.(*DeclVar), b)
	case STMT_ASSIGN:
		return gen_assign(stmt.(*StmtAssign), b)
	case STMT_IF:
		return gen_if(stmt.(*StmtIf), b)
	default:
		return fmt.Errorf("Error: unrecognized statement: %v", stmt.Type())
	}
}

func gen_block(b *Block) error {
	for _, stmt := range b.Stmts {
		if err := gen_stmt(stmt, b); err != nil {
			return err
		}
	}
	return nil
}

var data strings.Builder
var text strings.Builder
func gen(b *Block) (string, error) {
	data.WriteString("\t.data\n")
	text.WriteString("\t.text\n")
	if err := gen_block(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s\n%s", text.String(), data.String()), nil
}

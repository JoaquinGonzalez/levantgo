package main

import (
	"fmt"
	"strings"
)

const (
	ACC = iota
	X
)

var builtinfn = map[string]int{
	"mod": 1,
	"print": 1,
}

type GenI386 struct {
	slabelc int
	locali int
	heapp int
	labelc int
	iflabel int
	elselabel int
	exitfnlabel int
	registers map[int]bool
	data strings.Builder
	bss strings.Builder
	text strings.Builder
	globalb *Block
}

func NewGenI386() *GenI386 {
	return &GenI386{
		slabelc: 0,
		locali: 0,
		heapp: 0,
		registers: map[int]bool{
			ACC: false,
			X: false,
		},
	}
}

func (g *GenI386) gen(b *Block) (string, error) {
	g.data.WriteString("\t.data\n")
	g.bss.WriteString("\t.bss\n")
	g.text.WriteString("\t.text\n")
	g.globalb = b
	if err := g.gen_block(b); err != nil {
		return "", err
	}
	g.bss.WriteString("\theap: .space 8192, 0x0\n")
	return fmt.Sprintf("%s\n%s\n%s", g.text.String(), g.data.String(), g.bss.String()), nil
}

func (g *GenI386) gen_block(b *Block) error {
	g.locali = 0
	for _, stmt := range b.Stmts {
		if err := g.gen_stmt(stmt, b); err != nil {
			return err
		}
	}
	return nil
}

func (g *GenI386) gen_stmt(stmt Stmt, b *Block) error {
	switch stmt.Type() {
	case STMT_EXPR:
		g.registers[ACC] = false
		g.registers[X] = false
		return g.gen_expr(stmt.(*AstNode), b)
	case STMT_ASSIGN:
		return g.gen_assign(stmt.(*StmtAssign), b)
	case STMT_DECL_VAR:
		return g.gen_var(stmt.(*DeclVar), b)
	case STMT_IF:
		return g.gen_if(stmt.(*StmtIf), b)
	case STMT_WHILE:
		return g.gen_while(stmt.(*StmtWhile), b)
	case STMT_SWITCH:
		return g.gen_switch(stmt.(*StmtSwitch), b)
	case STMT_RET:
		return g.gen_ret(stmt.(*StmtRet), b)
	case STMT_DECL_FN:
		return g.gen_fn(stmt.(*DeclFn), b)
	case STMT_DECL_STRUCT:
		return g.gen_struct(stmt.(*DeclStruct), b)
	case STMT_ASSIGN_STRUCT:
		return g.gen_assign_struct(stmt.(*StmtAssignStruct), b)
	default:
		return fmt.Errorf("[gen-i386] [gen-i386] Error: unrecognized statement: %v", stmt.Type())
	}
}

func (g *GenI386) gen_expr(expr *AstNode, b *Block) error {
	if expr == nil {
		panic("expression is nil")
	}
	switch expr.token.ttype {
	case TOKEN_TYPE_NUMBER:
		if !g.registers[ACC] {
			g.text.WriteString(fmt.Sprintf("\tmovl $%s, %%eax\n", expr.token.val))
			g.registers[ACC] = true
		} else if !g.registers[X] {
			g.text.WriteString(fmt.Sprintf("\tmovl $%s, %%ebx\n", expr.token.val))
			g.registers[X] = true
		} else {
			return fmt.Errorf("[gen-i386] Error: not enough registers")
		}
		return nil
	case TOKEN_TYPE_IDN:
		if vardecl, ok := b.findVar(expr.token.val); ok {
			if vardecl.fnparam {
				basei := 8
				if !g.registers[ACC] {
					g.text.WriteString(fmt.Sprintf("\tmovl %d(%%ebp), %%eax\n", basei * (vardecl.parami + 1)))
					g.registers[ACC] = true
				} else if !g.registers[X] {
					g.text.WriteString(fmt.Sprintf("\tmovl %d(%%ebp), %%ebx\n", basei * (vardecl.parami + 1)))
					g.registers[X] = true
				}
			} else {
				switch vardecl.vtype {
				case VAR_TYPE_STRING:
					if !g.registers[ACC] {
						g.text.WriteString(fmt.Sprintf("\tmov (%s), %%eax\n", expr.token.val))
						g.registers[ACC] = true
					} else if !g.registers[X] {
						g.text.WriteString(fmt.Sprintf("\tmov (%s), %%ebx\n", expr.token.val))
						g.registers[X] = true
					}
				case VAR_TYPE_INT:
					if !g.registers[ACC] {
						if vardecl.isarray {
							g.text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%eax\n", vardecl.locali+vardecl.arrlen*4))
						} else {
							g.text.WriteString(fmt.Sprintf("\tmovl -%d(%%ebp), %%eax\n", vardecl.locali+4))
						}
						g.registers[ACC] = true
					} else if !g.registers[X] {
						//g.text.WriteString(fmt.Sprintf("\tmovl %s, %%ebx\n", expr.token.val))
						if vardecl.isarray {
							g.text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%ebx\n", vardecl.locali+vardecl.arrlen*4))
						} else {
							g.text.WriteString(fmt.Sprintf("\tmovl -%d(%%ebp), %%ebx\n", vardecl.locali+4))
						}
						g.registers[X] = true
					}
				case VAR_TYPE_BYTE:
					if !g.registers[ACC] {
						if vardecl.isarray {
							if vardecl.dalloc {
								g.text.WriteString(fmt.Sprintf("\tlea heap+%d, %%eax\n", vardecl.heapoffset))
							} else {
								g.text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%eax\n", vardecl.locali+vardecl.arrlen+4))
							}
						} else {
							g.text.WriteString(fmt.Sprintf("\tmovb -%d(%%ebp), %%al\n", vardecl.locali+4))
						}
						g.registers[ACC] = true
					} else if !g.registers[X] {
						if vardecl.isarray {
							g.text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%ebx\n", vardecl.locali+vardecl.arrlen+4))
						} else {
							g.text.WriteString(fmt.Sprintf("\tmovb -%d(%%ebp), %%bl\n", vardecl.locali+4))
						}
						g.registers[X] = true
					}
				default:
					return fmt.Errorf("[gen-i386] Error: no recognized variable type of identifier")
				}
			}
			return nil
		}
		return fmt.Errorf("[gen-i386] Error: undefined varaible: %s", expr.token.val)
	case TOKEN_TYPE_STRUCTP:
		if vardecl, ok := b.findVar(expr.token.val); ok {
			if stype, ok := g.globalb.Types[vardecl.vtypestr]; ok {
				if sprop, ok := stype.properties[expr.token.sprop]; ok {
					if !g.registers[ACC] {
						g.text.WriteString(fmt.Sprintf("\tlea %s, %%edx\n", expr.token.val))
						g.text.WriteString(fmt.Sprintf("\tmov %d(%%edx), %%eax\n", 4 * sprop.parami))
						g.registers[ACC] = true
					} else if !g.registers[X] {
						g.text.WriteString(fmt.Sprintf("\tlea %s, %%edx\n", expr.token.val))
						g.text.WriteString(fmt.Sprintf("\tmov %d(%%edx), %%ebx\n", 4 * sprop.parami))
						g.registers[X] = true
					}
					return nil
				}
				return fmt.Errorf("[gen-i386] Error: undefined struct property: %s", expr.token.sprop)
			}
			return fmt.Errorf("[gen-i386] Error: undefined type: %s", vardecl.vtypestr)
		}
		return fmt.Errorf("[gen-i386] Error: undefined variable: %s", expr.token.val)
	case TOKEN_TYPE_PLUS:
		g.registers[ACC] = false
		if err := g.gen_expr(expr.left, b); err != nil {
			return err
		}
		var beg = false
		if !g.registers[X] {
			g.text.WriteString("\tpushl %eax\n")
			g.registers[ACC] = false
			beg = true
		}
		g.registers[X] = false
		if err := g.gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			g.text.WriteString("\tmovl %eax, %ebx\n")
			g.text.WriteString("\tpopl %eax\n")
		}
		g.text.WriteString("\tadd %ebx, %eax\n")
		return nil
	case TOKEN_TYPE_MINUS:
		g.registers[ACC] = false
		if err := g.gen_expr(expr.left, b); err != nil {
			return err
		}
		var beg = false
		if !g.registers[X] {
			g.text.WriteString("\tpushl %eax\n")
			g.registers[ACC] = false
			beg = true
		}
		g.registers[X] = false
		if err := g.gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			g.text.WriteString("\tmovl %eax, %ebx\n")
			g.text.WriteString("\tpopl %eax\n")
		}
		g.text.WriteString("\tsub %ebx, %eax\n")
		return nil
	case TOKEN_TYPE_TIMES:
		g.registers[ACC] = false
		if err := g.gen_expr(expr.left, b); err != nil {
			return err
		}
		var beg = false
		if !g.registers[X] {
			g.text.WriteString("\tpushl %eax\n")
			g.registers[ACC] = false
			beg = true
		}
		g.registers[X] = false
		if err := g.gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			g.text.WriteString("\tmovl %eax, %ebx\n")
			g.text.WriteString("\tpopl %eax\n")
		}
		g.text.WriteString("\timul %ebx\n")
		return nil
	case TOKEN_TYPE_DIV:
		g.registers[ACC] = false
		if err := g.gen_expr(expr.left, b); err != nil {
			return err
		}
		var beg = false
		if !g.registers[X] {
			g.text.WriteString("\tpushl %eax\n")
			g.registers[ACC] = false
			beg = true
		}
		g.registers[X] = false
		if err := g.gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			g.text.WriteString("\tmovl %eax, %ebx\n")
			g.text.WriteString("\tpopl %eax\n")
		}
		g.text.WriteString("\txor %edx, %edx\n")
		g.text.WriteString("\tidiv %ebx\n")
		return nil
	case TOKEN_TYPE_LP:
		if expr.right == nil || expr.right.token.ttype != TOKEN_TYPE_RP {
			return fmt.Errorf("[gen-i386] Error: unclosed parenthesis")
		}
		if err := g.gen_expr(expr.left, b); err != nil {
			return err
		}
		return nil
	case TOKEN_TYPE_FN:
		if _, ok := b.findFn(expr.token.val); ok {
			for _, param := range expr.token.params {
				g.registers[ACC] = false
				if err := g.gen_expr(param, b); err != nil {
					return err
				}
				g.text.WriteString("\tpushl %eax\n")
			}
			g.text.WriteString(fmt.Sprintf("\tcall %s\n", expr.token.val))
			plen := len(expr.token.params)
			if plen > 0 {
				g.text.WriteString(fmt.Sprintf("\taddl $%d, %%esp\n", 4 * plen))
			}
			return nil
		}
		if _, ok := builtinfn[expr.token.val]; ok {
			for _, param := range expr.token.params {
				g.registers[ACC] = false
				if err := g.gen_expr(param, b); err != nil {
					return err
				}
				g.text.WriteString("\tpushl %eax\n")
			}
			g.text.WriteString(fmt.Sprintf("\tcall %s\n", expr.token.val))
			plen := len(expr.token.params)
			if plen > 0 {
				g.text.WriteString(fmt.Sprintf("\taddl $%d, %%esp\n", 4 * plen))
			}
			return nil
		}
		/*
		FIXME
		if _, ok := globalFn[expr.token.val]; ok {
			for _, param := range expr.token.params {
				g.registers[ACC] = false
				if err := g.gen_expr(param, b); err != nil {
					return err
				}
				g.text.WriteString("\tpushl %eax\n")
			}
			g.text.WriteString(fmt.Sprintf("\tcall %s\n", expr.token.val))
			plen := len(expr.token.params)
			if plen > 0 {
				g.text.WriteString(fmt.Sprintf("\taddl $%d, %%esp\n", 4 * plen))
			}
			return nil
		}
		*/
		return fmt.Errorf("[gen-i386] Error: undefined function: %s", expr.token.val)
	case TOKEN_TYPE_STRINGVAL:
		if !g.registers[ACC] {
			g.text.WriteString(fmt.Sprintf("\tlea S%d, %%eax\n", g.slabelc))
			g.registers[ACC] = true
		} else if !g.registers[X] {
			g.text.WriteString(fmt.Sprintf("\tlea S%d, %%ebx\n", g.slabelc))
			g.registers[X] = true
		}
		g.data.WriteString(fmt.Sprintf("S%d:\t.string \"%s\"\n", g.slabelc, expr.token.val))
		g.slabelc++
		return nil
	case TOKEN_TYPE_CHARVAL:
		b := expr.token.val[0]
		if !g.registers[ACC] {
			g.text.WriteString(fmt.Sprintf("\tmov $%d, %%eax\n", b))
			g.registers[ACC] = true
		} else if !g.registers[X] {
			g.text.WriteString(fmt.Sprintf("\tmov $%d, %%ebx\n", b))
			g.registers[X] = true
		}
		return nil
	case TOKEN_TYPE_ARRAYI:
		if vardecl, ok := b.findVar(expr.token.val); ok {
			acc := g.registers[ACC]
			g.registers[ACC] = false
			g.text.WriteString("\tpush %eax\n")
			if err := g.gen_expr(expr.token.params[0], b); err != nil {
				return err
			}
			g.text.WriteString("\tmovl %eax, %ecx\n")
			g.text.WriteString("\tpop %eax\n")
			g.registers[ACC] = acc
			if !g.registers[ACC] {
				switch vardecl.vtype {
				case VAR_TYPE_STRING:
					fallthrough
				case VAR_TYPE_BYTE:
					g.text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali+vardecl.arrlen+4))
					g.text.WriteString("\tadd %ecx, %edx\n")
					g.text.WriteString("\tmovzbl (%edx), %eax\n")
				default:
					g.text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali+vardecl.arrlen*4))
					g.text.WriteString("\timul $4, %ecx\n")
					g.text.WriteString("\tadd %ecx, %edx\n")
					g.text.WriteString("\tmovl (%edx), %eax\n")
				}
				g.registers[ACC] = true
			} else if !g.registers[X] {
				switch vardecl.vtype {
				case VAR_TYPE_STRING:
					fallthrough
				case VAR_TYPE_BYTE:
					g.text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali+vardecl.arrlen+4))
					g.text.WriteString("\tadd %ecx, %edx\n")
					g.text.WriteString("\tmovzbl (%edx), %ebx\n")
				default:
					g.text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali+vardecl.arrlen*4))
					g.text.WriteString("\timul $4, %ecx\n")
					g.text.WriteString("\tadd %ecx, %edx\n")
					g.text.WriteString("\tmovl (%edx), %ebx\n")
				}
				g.registers[X] = true
			}
		}
		return nil
	default:
		return fmt.Errorf("[gen-i386] Error: unrecognized expr")
	}
}

func (g *GenI386) gen_assign(stmt *StmtAssign, b *Block) error {
	if vardecl, ok := b.findVar(stmt.idn); ok {
		switch vardecl.vtype {
		case VAR_TYPE_INT:
			if stmt.expr.token.ttype == TOKEN_TYPE_ARRAY {
				if len(stmt.expr.token.params) > vardecl.arrlen {
					return fmt.Errorf("[gen-i386] Error: array elements exceeds array length: %d", vardecl.arrlen)
				}
				for i, arriexpr := range stmt.expr.token.params {
					g.registers[ACC] = false
					if err := g.gen_expr(arriexpr, b); err != nil {
						return err
					}
					g.text.WriteString(fmt.Sprintf("\tmovl %%eax, -%d(%%ebp)\n", vardecl.locali+vardecl.arrlen*4-i*4))
				}
			} else {
				g.registers[ACC] = false
				if err := g.gen_expr(stmt.expr, b); err != nil {
					return err
				}
				if stmt.isarrayitem {
					if err := g.gen_expr(stmt.indexexpr, b); err != nil {
						return err
					}
					g.text.WriteString("\timul $4, %ebx\n")
					g.text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali*4+4))
					g.text.WriteString("\tadd %ebx, %edx\n")
					g.text.WriteString("\tmovl %eax, (%edx)\n")
				} else {
					g.text.WriteString(fmt.Sprintf("\tmovl %%eax, -%d(%%ebp)\n", vardecl.locali+4))
				}
			}
			return nil
		case VAR_TYPE_STRING:
			g.registers[ACC] = false
			if err := g.gen_expr(stmt.expr, b); err != nil {
				return err
			}
			if stmt.isarrayitem {
				g.registers[X] = false
				if err := g.gen_expr(stmt.indexexpr, b); err != nil {
					return err
				}
				g.text.WriteString(fmt.Sprintf("\tmov (%s), %%edx\n", stmt.idn))
				g.text.WriteString("\tadd %ebx, %edx\n")
				g.text.WriteString("\tmovb %al, (%edx)\n")
			} else {
				if vardecl.fnparam {
					g.text.WriteString(fmt.Sprintf("\tmov %d(%%ebp), %%edx\n", vardecl.parami * 4 + 8))
					g.text.WriteString(fmt.Sprintf("\tmov %%eax, (%%edx)\n"))
				} else {
					g.text.WriteString(fmt.Sprintf("\tmov %%eax, %s\n", stmt.idn))
				}
			}
			return nil
		case VAR_TYPE_BYTE:
			if stmt.expr.token.ttype == TOKEN_TYPE_ARRAY {
				if len(stmt.expr.token.params) > vardecl.arrlen {
					return fmt.Errorf("[gen-i386] Error: array elements exceeds array length: %d", vardecl.arrlen)
				}
				for i, arriexpr := range stmt.expr.token.params {
					g.registers[ACC] = false
					if err := g.gen_expr(arriexpr, b); err != nil {
						return err
					}
					g.text.WriteString(fmt.Sprintf("\tmovb %%al, -%d(%%ebp)\n", vardecl.locali+vardecl.arrlen-i+4))
				}
			} else {
				g.registers[ACC] = false
				if err := g.gen_expr(stmt.expr, b); err != nil {
					return err
				}
				g.text.WriteString("\tpush %eax\n")
				if stmt.isarrayitem {
					g.registers[ACC] = false
					if err := g.gen_expr(stmt.indexexpr, b); err != nil {
						return err
					}
					if vardecl.dalloc {
						g.text.WriteString(fmt.Sprintf("\tlea heap+%d, %%edx\n", vardecl.heapoffset))
					} else {
						g.text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali+vardecl.arrlen+4))
					}
					if g.registers[X] {
						g.text.WriteString("\tadd %ebx, %edx\n")
					} else {
						g.text.WriteString("\tadd %eax, %edx\n")
					}
					g.text.WriteString("\tpop %eax\n")
					g.text.WriteString("\tmovb %al, (%edx)\n")
				} else {
					g.text.WriteString(fmt.Sprintf("\tmovb %%al, -%d(%%ebp)\n", vardecl.locali+4))
				}
			}
			return nil
		default:
			return fmt.Errorf("[gen-i386] Error: invalid type of variable: %s", stmt.idn)
		}
	}
	return fmt.Errorf("[gen-i386] Error: cannot find variable: %s", stmt.idn)
}

func (g *GenI386) gen_var(decl *DeclVar, b *Block) error {
	b.defineVar(decl)
	switch decl.vtype {
	case VAR_TYPE_INT:
		if decl.isarray {
			decl.locali = g.locali
			g.locali += 4 * decl.arrlen
			g.text.WriteString(fmt.Sprintf("\tsubl $%d, %%esp\n", 4 * decl.arrlen))
		} else {
			decl.locali = g.locali
			g.locali += 4
			g.text.WriteString(fmt.Sprintf("\tsubl $4, %%esp\n"))
		}
		return nil
	case VAR_TYPE_STRING:
		if decl.isarray {
			g.bss.WriteString(fmt.Sprintf("\t.comm %s, %d\n", decl.idn, decl.arrlen))
		} else {
			g.data.WriteString(fmt.Sprintf("%s:\t.long 0\n", decl.idn))
		}
		return nil
	case VAR_TYPE_BYTE:
		if decl.isarray {
			if decl.dalloc {
				decl.heapoffset = g.heapp
				g.heapp += 4 + (decl.arrlen / 4) * 4
			} else {
				decl.locali = g.locali
				g.locali += 4+(decl.arrlen/4)*4
				g.text.WriteString(fmt.Sprintf("\tsubl $%d, %%esp\n", 4+(decl.arrlen/4)*4))
			}
		} else {
			decl.locali = g.locali
			g.locali += 4
			g.text.WriteString(fmt.Sprintf("\tsubl $4, %%esp\n"))
		}
		return nil
	case VAR_TYPE_STRUCT:
		if sdecl, ok := g.globalb.Types[decl.vtypestr]; ok {
			g.bss.WriteString(fmt.Sprintf("\t.comm %s, %d\n", decl.idn, sdecl.calc_size()))
			return nil
		}
		return fmt.Errorf("[gen-i386] Error: undefined type: %s", decl.vtypestr)
	default:
		return fmt.Errorf("[gen-i386] Error: unrecoginized variable type")
	}
}

func (g *GenI386) gen_if(stmt *StmtIf, b *Block) error {
	g.iflabel = g.labelc
	g.labelc++
	g.elselabel = g.labelc
	g.labelc++
	if err := g.gen_branch(stmt.condition, b, false, false); err != nil {
		return err
	}
	g.text.WriteString(fmt.Sprintf("L%d:\n", g.iflabel))
	if err := g.gen_block(stmt.block); err != nil {
		return err
	}
	g.text.WriteString(fmt.Sprintf("L%d:\n", g.elselabel))
	if stmt.stmtElse != nil {
		if err := g.gen_block(stmt.stmtElse); err != nil {
			return err
		}
	}
	return nil
}

func (g *GenI386) gen_branch(expr *AstNode, b *Block, and, or bool) error {
	switch expr.token.ttype {
	case TOKEN_TYPE_EQ:
		g.registers[ACC] = false
		if err := g.gen_expr(expr.left, b); err != nil {
			return err
		}
		beg := false
		if !g.registers[X] {
			g.text.WriteString("\tpushl %eax\n")
			g.registers[ACC] = false
			beg = true
		}
		g.registers[X] = false
		if err := g.gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			g.text.WriteString("\tmovl %eax, %ebx\n")
			g.text.WriteString("\tpopl %eax\n")
		}
		g.text.WriteString("\tcmp %ebx, %eax\n")
		if !and && !or {
			g.text.WriteString(fmt.Sprintf("\tjne L%d\n", g.elselabel))
		}
		return nil
	case TOKEN_TYPE_GREATER:
		g.registers[ACC] = false
		if err := g.gen_expr(expr.left, b); err != nil {
			return err
		}
		beg := false
		if !g.registers[X] {
			g.text.WriteString("\tpushl %eax\n")
			g.registers[ACC] = false
			beg = true
		}
		g.registers[X] = false
		if err := g.gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			g.text.WriteString("\tmovl %eax, %ebx\n")
			g.text.WriteString("\tpopl %eax\n")
		}
		g.text.WriteString("\tcmp %ebx, %eax\n")
		if !and && !or {
			g.text.WriteString(fmt.Sprintf("\tjle L%d\n", g.elselabel))
		}
		return nil
	case TOKEN_TYPE_GREATEREQ:
		g.registers[ACC] = false
		if err := g.gen_expr(expr.left, b); err != nil {
			return err
		}
		beg := false
		if !g.registers[X] {
			g.text.WriteString("\tpushl %eax\n")
			g.registers[ACC] = false
			beg = true
		}
		g.registers[X] = false
		if err := g.gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			g.text.WriteString("\tmovl %eax, %ebx\n")
			g.text.WriteString("\tpopl %eax\n")
		}
		g.text.WriteString("\tcmp %ebx, %eax\n")
		if !and && !or {
			g.text.WriteString(fmt.Sprintf("\tjl L%d\n", g.elselabel))
		}
		return nil
	case TOKEN_TYPE_LESS:
		g.registers[ACC] = false
		if err := g.gen_expr(expr.left, b); err != nil {
			return err
		}
		beg := false
		if !g.registers[X] {
			g.text.WriteString("\tpushl %eax\n")
			g.registers[ACC] = false
			beg = true
		}
		g.registers[X] = false
		if err := g.gen_expr(expr.right, b); err != nil {
			return err
		}
		if beg {
			g.text.WriteString("\tmovl %eax, %ebx\n")
			g.text.WriteString("\tpopl %eax\n")
		}
		g.text.WriteString("\tcmp %ebx, %eax\n")
		if !and && !or {
			g.text.WriteString(fmt.Sprintf("\tjge L%d\n", g.elselabel))
		}
		return nil
	case TOKEN_TYPE_AND:
		if err := g.gen_branch(expr.left, b, true, or); err != nil {
			return err
		}
		if or {
			g.text.WriteString(fmt.Sprintf("\tjne L%d\n", g.labelc))
		} else {
			g.text.WriteString(fmt.Sprintf("\tjne L%d\n", g.elselabel))
		}
		if err := g.gen_branch(expr.right, b, true, or); err != nil {
			return err
		}
		if or && !and {
			g.text.WriteString(fmt.Sprintf("\tje L%d\n", g.iflabel))
		} else if !and && !or {
			g.text.WriteString(fmt.Sprintf("\tjne L%d\n", g.elselabel))
		}
		return nil
	case TOKEN_TYPE_OR:
		if err := g.gen_branch(expr.left, b, and, true); err != nil {
			return err
		}
		if expr.left.token.ttype == TOKEN_TYPE_AND || expr.right.token.ttype == TOKEN_TYPE_OR {
			g.text.WriteString(fmt.Sprintf("L%d:\n", g.labelc))
			g.labelc++
		} else {
			if !or && expr.right.token.ttype == TOKEN_TYPE_AND {
				if expr.left.token.ttype == TOKEN_TYPE_OR && expr.left.right.token.ttype != TOKEN_TYPE_AND {
					g.text.WriteString(fmt.Sprintf("\tje L%d\n", g.iflabel))
				}
				// FIXME it shouldn't print the label when the previous expression is not and
				g.text.WriteString(fmt.Sprintf("L%d:\n", g.labelc))
				g.labelc++
			} else {
				if expr.left.right.token.ttype == TOKEN_TYPE_AND {
					g.text.WriteString(fmt.Sprintf("L%d:\n", g.labelc))
					g.labelc++
				} else {
					g.text.WriteString(fmt.Sprintf("\tje L%d\n", g.iflabel))
				}
			}
		}
		if err := g.gen_branch(expr.right, b, and, or || (expr.left.token.ttype != TOKEN_TYPE_AND && expr.right.token.ttype != TOKEN_TYPE_AND)); err != nil {
			return err
		}
		if !and && !or && expr.left.token.ttype != TOKEN_TYPE_AND && expr.right.token.ttype != TOKEN_TYPE_AND {
			g.text.WriteString(fmt.Sprintf("\tjne L%d\n", g.elselabel))
		}
		return nil
	default:
		return fmt.Errorf("[gen-i386] Error: no branch token")
	}
}

func (g *GenI386) gen_while(stmt *StmtWhile, b *Block) error {
	whilelabel := g.labelc
	g.labelc++
	g.iflabel = g.labelc
	g.labelc++
	g.elselabel = g.labelc
	welselabel := g.elselabel
	g.labelc++
	g.text.WriteString(fmt.Sprintf("L%d:\n", whilelabel))
	if err := g.gen_branch(stmt.condition, b, false, false); err != nil {
		return err
	}
	g.text.WriteString(fmt.Sprintf("L%d:\n", g.iflabel))
	if err := g.gen_block(stmt.block); err != nil {
		return err
	}
	g.text.WriteString(fmt.Sprintf("\tjmp L%d\n", whilelabel))
	g.text.WriteString(fmt.Sprintf("L%d:\n", welselabel))
	return nil
}

func (g *GenI386) gen_switch(stmt *StmtSwitch, b *Block) error {
	defaultlabel := g.labelc
	g.labelc++
	switchendlabel := g.labelc
	g.labelc++
	g.text.WriteString("\t// START SWITCH\n")
	g.registers[ACC] = false
	g.registers[X] = false
	if err := g.gen_expr(stmt.expr, b); err != nil {
		return err
	}
	nextcaselabel := g.labelc
	for i, casestmt := range stmt.caseChain {
		g.text.WriteString(fmt.Sprintf("\t// CASE %d\n", i))
		if i > 0 {
			g.text.WriteString(fmt.Sprintf("L%d:\n", nextcaselabel))
		}
		g.registers[X] = false
		if err := g.gen_expr(casestmt.expr, b); err != nil {
			return err
		}
		g.text.WriteString("\tcmp %ebx, %eax\n")
		if i == len(stmt.caseChain) - 1 {
			g.text.WriteString(fmt.Sprintf("\tjne L%d\n", defaultlabel))
		} else {
			nextcaselabel = g.labelc
			g.labelc++
			g.text.WriteString(fmt.Sprintf("\tjne L%d\n", nextcaselabel))
		}
		if err := g.gen_block(casestmt.block); err != nil {
			return err
		}
		g.text.WriteString(fmt.Sprintf("\tjmp L%d\n", switchendlabel))
	}
	g.text.WriteString(fmt.Sprintf("L%d:\n", defaultlabel))
	if stmt.defaultCase != nil {
		if err := g.gen_block(stmt.defaultCase.block); err != nil {
			return err
		}
	}
	g.text.WriteString(fmt.Sprintf("L%d:\n", switchendlabel))
	g.text.WriteString("\t// END SWITCH\n")
	return nil
}

func (g *GenI386) gen_ret(stmt *StmtRet, b *Block) error {
	g.registers[ACC] = false
	if err := g.gen_expr(stmt.expr, b); err != nil {
		return err
	}
	g.text.WriteString(fmt.Sprintf("\tjmp L%d\n", g.exitfnlabel))
	return nil
}

func (g *GenI386) gen_fn(decl *DeclFn, b *Block) error {
	g.exitfnlabel = g.labelc
	g.labelc++
	g.text.WriteString(fmt.Sprintf("\n\t.globl %s\n", decl.idn))
	g.text.WriteString(fmt.Sprintf("\t.type %s, @function\n", decl.idn))
	g.text.WriteString(fmt.Sprintf("%s:\n", decl.idn))
	g.text.WriteString("\tpushl %ebp\n")
	g.text.WriteString("\tmovl %esp, %ebp\n")
	for _, fnparam := range decl.params {
		b.defineVar(fnparam)
	}
	b.Decls[decl.idn] = decl
	if err := g.gen_block(decl.block); err != nil {
		return err
	}
	g.text.WriteString(fmt.Sprintf("L%d:\n", g.exitfnlabel))
	g.text.WriteString("\tmovl %ebp, %esp\n")
	g.text.WriteString("\tpopl %ebp\n")
	g.text.WriteString("\tret\n")
	return nil
}

func (g *GenI386) gen_struct(decl *DeclStruct, b *Block) error {
	return nil
}

func (g *GenI386) gen_assign_struct(stmt *StmtAssignStruct, b *Block) error {
	var sdecl *DeclStruct
	var ok bool
	if _, ok = b.findVar(stmt.idn); !ok {
		return fmt.Errorf("[gen-i386] Error: cannot find variable: %s", stmt.idn)
	}
	if sdecl, ok = g.globalb.Types[stmt.typeIdn]; !ok {
		return fmt.Errorf("[gen-i386] Error: cannot find type: %s", stmt.typeIdn)
	}
	g.text.WriteString(fmt.Sprintf("\tlea %s, %%ebx\n", stmt.idn))
	for propAssignIdn, propAssignExpr := range stmt.properties {
		var sprop *DeclVar
		if sprop, ok = sdecl.properties[propAssignIdn]; !ok {
			return fmt.Errorf("[gen-i386] Error: struct has no property: %s", propAssignIdn)
		}
		g.registers[ACC] = false
		if err := g.gen_expr(propAssignExpr, b); err != nil {
			return err
		}
		g.text.WriteString(fmt.Sprintf("\tmov %%eax, %d(%%ebx)\n", 4*sprop.parami))
	}
	return nil
}

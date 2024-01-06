package main

import (
	"fmt"
	"strings"
)

const (
	ACC = iota
	X
)

var registers map[int]bool = map[int]bool{
	ACC: false,
	X: false,
}

var slabelc = 0
func gen_expr(expr *AstNode, b *Block) error {
	if expr == nil {
		panic("expression is nil")
	}
	switch expr.token.ttype {
	case TOKEN_TYPE_NUMBER:
		if !registers[ACC] {
			text.WriteString(fmt.Sprintf("\tmovl $%s, %%eax\n", expr.token.val))
			registers[ACC] = true
		} else if !registers[X] {
			text.WriteString(fmt.Sprintf("\tmovl $%s, %%ebx\n", expr.token.val))
			registers[X] = true
		} else {
			return fmt.Errorf("Error: not enough registers")
		}
		return nil
	case TOKEN_TYPE_IDN:
		if vardecl, ok := b.findVar(expr.token.val); ok {
			if vardecl.fnparam {
				basei := 8
				if !registers[ACC] {
					text.WriteString(fmt.Sprintf("\tmovl %d(%%ebp), %%eax\n", basei * (vardecl.parami + 1)))
					registers[ACC] = true
				} else if !registers[X] {
					text.WriteString(fmt.Sprintf("\tmovl %d(%%ebp), %%ebx\n", basei * (vardecl.parami + 1)))
					registers[X] = true
				}
			} else {
				switch vardecl.vtype {
				case VAR_TYPE_STRING:
					if !registers[ACC] {
						text.WriteString(fmt.Sprintf("\tmov (%s), %%eax\n", expr.token.val))
						registers[ACC] = true
					} else if !registers[X] {
						text.WriteString(fmt.Sprintf("\tmov (%s), %%ebx\n", expr.token.val))
						registers[X] = true
					}
				case VAR_TYPE_INT:
					if !registers[ACC] {
						if vardecl.isarray {
							text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%eax\n", vardecl.locali+vardecl.arrlen*4))
						} else {
							text.WriteString(fmt.Sprintf("\tmovl -%d(%%ebp), %%eax\n", vardecl.locali+4))
						}
						registers[ACC] = true
					} else if !registers[X] {
						//text.WriteString(fmt.Sprintf("\tmovl %s, %%ebx\n", expr.token.val))
						if vardecl.isarray {
							text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%ebx\n", vardecl.locali+vardecl.arrlen*4))
						} else {
							text.WriteString(fmt.Sprintf("\tmovl -%d(%%ebp), %%ebx\n", vardecl.locali+4))
						}
						registers[X] = true
					}
				case VAR_TYPE_BYTE:
					if !registers[ACC] {
						if vardecl.isarray {
							if vardecl.dalloc {
								text.WriteString(fmt.Sprintf("\tlea heap+%d, %%eax\n", vardecl.heapoffset))
							} else {
								text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%eax\n", vardecl.locali+vardecl.arrlen+4))
							}
						} else {
							text.WriteString(fmt.Sprintf("\tmovb -%d(%%ebp), %%al\n", vardecl.locali+4))
						}
						registers[ACC] = true
					} else if !registers[X] {
						if vardecl.isarray {
							text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%ebx\n", vardecl.locali+vardecl.arrlen+4))
						} else {
							text.WriteString(fmt.Sprintf("\tmovb -%d(%%ebp), %%bl\n", vardecl.locali+4))
						}
						registers[X] = true
					}
				default:
					return fmt.Errorf("Error: no recognized variable type of identifier")
				}
			}
			return nil
		}
		return fmt.Errorf("Error: undefined varaible: %s", expr.token.val)
	case TOKEN_TYPE_STRUCTP:
		if vardecl, ok := b.findVar(expr.token.val); ok {
			if stype, ok := global.Types[vardecl.vtypestr]; ok {
				if sprop, ok := stype.properties[expr.token.sprop]; ok {
					if !registers[ACC] {
						text.WriteString(fmt.Sprintf("\tlea %s, %%edx\n", expr.token.val))
						text.WriteString(fmt.Sprintf("\tmov %d(%%edx), %%eax\n", 4 * sprop.parami))
						registers[ACC] = true
					} else if !registers[X] {
						text.WriteString(fmt.Sprintf("\tlea %s, %%edx\n", expr.token.val))
						text.WriteString(fmt.Sprintf("\tmov %d(%%edx), %%ebx\n", 4 * sprop.parami))
						registers[X] = true
					}
					return nil
				}
				return fmt.Errorf("Error: undefined struct property: %s", expr.token.sprop)
			}
			return fmt.Errorf("Error: undefined type: %s", vardecl.vtypestr)
		}
		return fmt.Errorf("Error: undefined variable: %s", expr.token.val)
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
		text.WriteString("\txor %edx, %edx\n")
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
	case TOKEN_TYPE_FN:
		if _, ok := b.findFn(expr.token.val); ok {
			for _, param := range expr.token.params {
				registers[ACC] = false
				if err := gen_expr(param, b); err != nil {
					return err
				}
				text.WriteString("\tpushl %eax\n")
			}
			text.WriteString(fmt.Sprintf("\tcall %s\n", expr.token.val))
			plen := len(expr.token.params)
			if plen > 0 {
				text.WriteString(fmt.Sprintf("\taddl $%d, %%esp\n", 4 * plen))
			}
			return nil
		}
		if _, ok := globalFn[expr.token.val]; ok {
			for _, param := range expr.token.params {
				registers[ACC] = false
				if err := gen_expr(param, b); err != nil {
					return err
				}
				text.WriteString("\tpushl %eax\n")
			}
			text.WriteString(fmt.Sprintf("\tcall %s\n", expr.token.val))
			plen := len(expr.token.params)
			if plen > 0 {
				text.WriteString(fmt.Sprintf("\taddl $%d, %%esp\n", 4 * plen))
			}
			return nil
		}
		return fmt.Errorf("Error: undefined function: %s", expr.token.val)
	case TOKEN_TYPE_STRINGVAL:
		if !registers[ACC] {
			text.WriteString(fmt.Sprintf("\tlea S%d, %%eax\n", slabelc))
			registers[ACC] = true
		} else if !registers[X] {
			text.WriteString(fmt.Sprintf("\tlea S%d, %%ebx\n", slabelc))
			registers[X] = true
		}
		data.WriteString(fmt.Sprintf("S%d:\t.string \"%s\"\n", slabelc, expr.token.val))
		slabelc++
		return nil
	case TOKEN_TYPE_CHARVAL:
		b := expr.token.val[0]
		if !registers[ACC] {
			text.WriteString(fmt.Sprintf("\tmov $%d, %%eax\n", b))
			registers[ACC] = true
		} else if !registers[X] {
			text.WriteString(fmt.Sprintf("\tmov $%d, %%ebx\n", b))
			registers[X] = true
		}
		return nil
	case TOKEN_TYPE_ARRAYI:
		if vardecl, ok := b.findVar(expr.token.val); ok {
			acc := registers[ACC]
			registers[ACC] = false
			text.WriteString("\tpush %eax\n")
			if err := gen_expr(expr.token.params[0], b); err != nil {
				return err
			}
			text.WriteString("\tmovl %eax, %ecx\n")
			text.WriteString("\tpop %eax\n")
			registers[ACC] = acc
			if !registers[ACC] {
				switch vardecl.vtype {
				case VAR_TYPE_STRING:
					fallthrough
				case VAR_TYPE_BYTE:
					text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali+vardecl.arrlen+4))
					text.WriteString("\tadd %ecx, %edx\n")
					text.WriteString("\tmovzbl (%edx), %eax\n")
				default:
					text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali+vardecl.arrlen*4))
					text.WriteString("\timul $4, %ecx\n")
					text.WriteString("\tadd %ecx, %edx\n")
					text.WriteString("\tmovl (%edx), %eax\n")
				}
				registers[ACC] = true
			} else if !registers[X] {
				switch vardecl.vtype {
				case VAR_TYPE_STRING:
					fallthrough
				case VAR_TYPE_BYTE:
					text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali+vardecl.arrlen+4))
					text.WriteString("\tadd %ecx, %edx\n")
					text.WriteString("\tmovzbl (%edx), %ebx\n")
				default:
					text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali+vardecl.arrlen*4))
					text.WriteString("\timul $4, %ecx\n")
					text.WriteString("\tadd %ecx, %edx\n")
					text.WriteString("\tmovl (%edx), %ebx\n")
				}
				registers[X] = true
			}
		}
		return nil
	default:
		return fmt.Errorf("Error: unrecognized expr")
	}
}

func gen_branch(expr *AstNode, b *Block, and, or bool) error {
	switch expr.token.ttype {
	case TOKEN_TYPE_EQ:
		registers[ACC] = false
		if err := gen_expr(expr.left, b); err != nil {
			return err
		}
		beg := false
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
		text.WriteString("\tcmp %ebx, %eax\n")
		if !and && !or {
			text.WriteString(fmt.Sprintf("\tjne L%d\n", elselabel))
		}
		return nil
	case TOKEN_TYPE_GREATER:
		registers[ACC] = false
		if err := gen_expr(expr.left, b); err != nil {
			return err
		}
		beg := false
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
		text.WriteString("\tcmp %ebx, %eax\n")
		if !and && !or {
			text.WriteString(fmt.Sprintf("\tjle L%d\n", elselabel))
		}
		return nil
	case TOKEN_TYPE_GREATEREQ:
		registers[ACC] = false
		if err := gen_expr(expr.left, b); err != nil {
			return err
		}
		beg := false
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
		text.WriteString("\tcmp %ebx, %eax\n")
		if !and && !or {
			text.WriteString(fmt.Sprintf("\tjl L%d\n", elselabel))
		}
		return nil
	case TOKEN_TYPE_LESS:
		registers[ACC] = false
		if err := gen_expr(expr.left, b); err != nil {
			return err
		}
		beg := false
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
		text.WriteString("\tcmp %ebx, %eax\n")
		if !and && !or {
			text.WriteString(fmt.Sprintf("\tjge L%d\n", elselabel))
		}
		return nil
	case TOKEN_TYPE_AND:
		if err := gen_branch(expr.left, b, true, or); err != nil {
			return err
		}
		if or {
			text.WriteString(fmt.Sprintf("\tjne L%d\n", labelc))
		} else {
			text.WriteString(fmt.Sprintf("\tjne L%d\n", elselabel))
		}
		if err := gen_branch(expr.right, b, true, or); err != nil {
			return err
		}
		if or && !and {
			text.WriteString(fmt.Sprintf("\tje L%d\n", iflabel))
		} else if !and && !or {
			text.WriteString(fmt.Sprintf("\tjne L%d\n", elselabel))
		}
		return nil
	case TOKEN_TYPE_OR:
		if err := gen_branch(expr.left, b, and, true); err != nil {
			return err
		}
		if expr.left.token.ttype == TOKEN_TYPE_AND || expr.right.token.ttype == TOKEN_TYPE_OR {
			text.WriteString(fmt.Sprintf("L%d:\n", labelc))
			labelc++
		} else {
			if !or && expr.right.token.ttype == TOKEN_TYPE_AND {
				if expr.left.token.ttype == TOKEN_TYPE_OR && expr.left.right.token.ttype != TOKEN_TYPE_AND {
					text.WriteString(fmt.Sprintf("\tje L%d\n", iflabel))
				}
				// FIXME it shouldn't print the label when the previous expression is not and
				text.WriteString(fmt.Sprintf("L%d:\n", labelc))
				labelc++
			} else {
				if expr.left.right.token.ttype == TOKEN_TYPE_AND {
					text.WriteString(fmt.Sprintf("L%d:\n", labelc))
					labelc++
				} else {
					text.WriteString(fmt.Sprintf("\tje L%d\n", iflabel))
				}
			}
		}
		if err := gen_branch(expr.right, b, and, or || (expr.left.token.ttype != TOKEN_TYPE_AND && expr.right.token.ttype != TOKEN_TYPE_AND)); err != nil {
			return err
		}
		if !and && !or && expr.left.token.ttype != TOKEN_TYPE_AND && expr.right.token.ttype != TOKEN_TYPE_AND {
			text.WriteString(fmt.Sprintf("\tjne L%d\n", elselabel))
		}
		return nil
	default:
		return fmt.Errorf("Error: no branch token")
	}
}

var exitfnlabel = 0
func gen_fn(decl *DeclFn, b *Block) error {
	exitfnlabel = labelc
	labelc++
	text.WriteString(fmt.Sprintf("\n\t.globl %s\n", decl.idn))
	text.WriteString(fmt.Sprintf("\t.type %s, @function\n", decl.idn))
	text.WriteString(fmt.Sprintf("%s:\n", decl.idn))
	text.WriteString("\tpushl %ebp\n")
	text.WriteString("\tmovl %esp, %ebp\n")
	for _, fnparam := range decl.params {
		b.defineVar(fnparam)
	}
	b.Decls[decl.idn] = decl
	if err := gen_block(decl.block); err != nil {
		return err
	}
	text.WriteString(fmt.Sprintf("L%d:\n", exitfnlabel))
	text.WriteString("\tmovl %ebp, %esp\n")
	text.WriteString("\tpopl %ebp\n")
	text.WriteString("\tret\n")
	return nil
}

var locali = 0
var heapp = 0
func gen_var(decl *DeclVar, b *Block) error {
	b.defineVar(decl)
	switch decl.vtype {
	case VAR_TYPE_INT:
		if decl.isarray {
			decl.locali = locali
			locali += 4 * decl.arrlen
			text.WriteString(fmt.Sprintf("\tsubl $%d, %%esp\n", 4 * decl.arrlen))
		} else {
			decl.locali = locali
			locali += 4
			text.WriteString(fmt.Sprintf("\tsubl $4, %%esp\n"))
		}
		return nil
	case VAR_TYPE_STRING:
		if decl.isarray {
			bss.WriteString(fmt.Sprintf("\t.comm %s, %d\n", decl.idn, decl.arrlen))
		} else {
			data.WriteString(fmt.Sprintf("%s:\t.long 0\n", decl.idn))
		}
		return nil
	case VAR_TYPE_BYTE:
		if decl.isarray {
			if decl.dalloc {
				decl.heapoffset = heapp
				heapp += 4 + (decl.arrlen / 4) * 4
			} else {
				decl.locali = locali
				locali += 4+(decl.arrlen/4)*4
				text.WriteString(fmt.Sprintf("\tsubl $%d, %%esp\n", 4+(decl.arrlen/4)*4))
			}
		} else {
			decl.locali = locali
			locali += 4
			text.WriteString(fmt.Sprintf("\tsubl $4, %%esp\n"))
		}
		return nil
	case VAR_TYPE_STRUCT:
		if sdecl, ok := global.Types[decl.vtypestr]; ok {
			bss.WriteString(fmt.Sprintf("\t.comm %s, %d\n", decl.idn, sdecl.calc_size()))
			return nil
		}
		return fmt.Errorf("Error: undefined type: %s", decl.vtypestr)
	default:
		return fmt.Errorf("Error: unrecoginized variable type")
	}
}

func gen_struct(decl *DeclStruct, b *Block) error {
	return nil
}

func gen_assign(stmt *StmtAssign, b *Block) error {
	if vardecl, ok := b.findVar(stmt.idn); ok {
		switch vardecl.vtype {
		case VAR_TYPE_INT:
			if stmt.expr.token.ttype == TOKEN_TYPE_ARRAY {
				if len(stmt.expr.token.params) > vardecl.arrlen {
					return fmt.Errorf("Error: array elements exceeds array length: %d", vardecl.arrlen)
				}
				for i, arriexpr := range stmt.expr.token.params {
					registers[ACC] = false
					if err := gen_expr(arriexpr, b); err != nil {
						return err
					}
					text.WriteString(fmt.Sprintf("\tmovl %%eax, -%d(%%ebp)\n", vardecl.locali+vardecl.arrlen*4-i*4))
				}
			} else {
				registers[ACC] = false
				if err := gen_expr(stmt.expr, b); err != nil {
					return err
				}
				if stmt.isarrayitem {
					if err := gen_expr(stmt.indexexpr, b); err != nil {
						return err
					}
					text.WriteString("\timul $4, %ebx\n")
					text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali*4+4))
					text.WriteString("\tadd %ebx, %edx\n")
					text.WriteString("\tmovl %eax, (%edx)\n")
				} else {
					text.WriteString(fmt.Sprintf("\tmovl %%eax, -%d(%%ebp)\n", vardecl.locali+4))
				}
			}
			return nil
		case VAR_TYPE_STRING:
			registers[ACC] = false
			if err := gen_expr(stmt.expr, b); err != nil {
				return err
			}
			if stmt.isarrayitem {
				registers[X] = false
				if err := gen_expr(stmt.indexexpr, b); err != nil {
					return err
				}
				text.WriteString(fmt.Sprintf("\tmov (%s), %%edx\n", stmt.idn))
				text.WriteString("\tadd %ebx, %edx\n")
				text.WriteString("\tmovb %al, (%edx)\n")
			} else {
				if vardecl.fnparam {
					text.WriteString(fmt.Sprintf("\tmov %d(%%ebp), %%edx\n", vardecl.parami * 4 + 8))
					text.WriteString(fmt.Sprintf("\tmov %%eax, (%%edx)\n"))
				} else {
					text.WriteString(fmt.Sprintf("\tmov %%eax, %s\n", stmt.idn))
				}
			}
			return nil
		case VAR_TYPE_BYTE:
			if stmt.expr.token.ttype == TOKEN_TYPE_ARRAY {
				if len(stmt.expr.token.params) > vardecl.arrlen {
					return fmt.Errorf("Error: array elements exceeds array length: %d", vardecl.arrlen)
				}
				for i, arriexpr := range stmt.expr.token.params {
					registers[ACC] = false
					if err := gen_expr(arriexpr, b); err != nil {
						return err
					}
					text.WriteString(fmt.Sprintf("\tmovb %%al, -%d(%%ebp)\n", vardecl.locali+vardecl.arrlen-i+4))
				}
			} else {
				registers[ACC] = false
				if err := gen_expr(stmt.expr, b); err != nil {
					return err
				}
				text.WriteString("\tpush %eax\n")
				if stmt.isarrayitem {
					registers[ACC] = false
					if err := gen_expr(stmt.indexexpr, b); err != nil {
						return err
					}
					if vardecl.dalloc {
						text.WriteString(fmt.Sprintf("\tlea heap+%d, %%edx\n", vardecl.heapoffset))
					} else {
						text.WriteString(fmt.Sprintf("\tlea -%d(%%ebp), %%edx\n", vardecl.locali+vardecl.arrlen+4))
					}
					if registers[X] {
						text.WriteString("\tadd %ebx, %edx\n")
					} else {
						text.WriteString("\tadd %eax, %edx\n")
					}
					text.WriteString("\tpop %eax\n")
					text.WriteString("\tmovb %al, (%edx)\n")
				} else {
					text.WriteString(fmt.Sprintf("\tmovb %%al, -%d(%%ebp)\n", vardecl.locali+4))
				}
			}
			return nil
		default:
			return fmt.Errorf("Error: invalid type of variable: %s", stmt.idn)
		}
	}
	return fmt.Errorf("Error: cannot find variable: %s", stmt.idn)
}

func gen_assign_struct(stmt *StmtAssignStruct, b *Block) error {
	var sdecl *DeclStruct
	var ok bool
	if _, ok = b.findVar(stmt.idn); !ok {
		return fmt.Errorf("Error: cannot find variable: %s", stmt.idn)
	}
	if sdecl, ok = global.Types[stmt.typeIdn]; !ok {
		return fmt.Errorf("Error: cannot find type: %s", stmt.typeIdn)
	}
	text.WriteString(fmt.Sprintf("\tlea %s, %%ebx\n", stmt.idn))
	for propAssignIdn, propAssignExpr := range stmt.properties {
		var sprop *DeclVar
		if sprop, ok = sdecl.properties[propAssignIdn]; !ok {
			return fmt.Errorf("Error: struct has no property: %s", propAssignIdn)
		}
		registers[ACC] = false
		if err := gen_expr(propAssignExpr, b); err != nil {
			return err
		}
		text.WriteString(fmt.Sprintf("\tmov %%eax, %d(%%ebx)\n", 4*sprop.parami))
	}
	return nil
}

var labelc = 0
var elselabel = 0
var iflabel = 0
func gen_if(stmt *StmtIf, b *Block) error {
	iflabel = labelc
	labelc++
	elselabel = labelc
	labelc++
	if err := gen_branch(stmt.condition, b, false, false); err != nil {
		return err
	}
	text.WriteString(fmt.Sprintf("L%d:\n", iflabel))
	if err := gen_block(stmt.block); err != nil {
		return err
	}
	text.WriteString(fmt.Sprintf("L%d:\n", elselabel))
	if stmt.stmtElse != nil {
		if err := gen_block(stmt.stmtElse); err != nil {
			return err
		}
	}
	return nil
}

func gen_while(stmt *StmtWhile, b *Block) error {
	whilelabel := labelc
	labelc++
	iflabel = labelc
	labelc++
	elselabel = labelc
	welselabel := elselabel
	labelc++
	text.WriteString(fmt.Sprintf("L%d:\n", whilelabel))
	if err := gen_branch(stmt.condition, b, false, false); err != nil {
		return err
	}
	text.WriteString(fmt.Sprintf("L%d:\n", iflabel))
	if err := gen_block(stmt.block); err != nil {
		return err
	}
	text.WriteString(fmt.Sprintf("\tjmp L%d\n", whilelabel))
	text.WriteString(fmt.Sprintf("L%d:\n", welselabel))
	return nil
}

func gen_switch(stmt *StmtSwitch, b *Block) error {
	defaultlabel := labelc
	labelc++
	switchendlabel := labelc
	labelc++
	text.WriteString("\t// START SWITCH\n")
	registers[ACC] = false
	registers[X] = false
	if err := gen_expr(stmt.expr, b); err != nil {
		return err
	}
	nextcaselabel := labelc
	for i, casestmt := range stmt.caseChain {
		text.WriteString(fmt.Sprintf("\t// CASE %d\n", i))
		if i > 0 {
			text.WriteString(fmt.Sprintf("L%d:\n", nextcaselabel))
		}
		registers[X] = false
		if err := gen_expr(casestmt.expr, b); err != nil {
			return err
		}
		text.WriteString("\tcmp %ebx, %eax\n")
		if i == len(stmt.caseChain) - 1 {
			text.WriteString(fmt.Sprintf("\tjne L%d\n", defaultlabel))
		} else {
			nextcaselabel = labelc
			labelc++
			text.WriteString(fmt.Sprintf("\tjne L%d\n", nextcaselabel))
		}
		if err := gen_block(casestmt.block); err != nil {
			return err
		}
		text.WriteString(fmt.Sprintf("\tjmp L%d\n", switchendlabel))
	}
	text.WriteString(fmt.Sprintf("L%d:\n", defaultlabel))
	if stmt.defaultCase != nil {
		if err := gen_block(stmt.defaultCase.block); err != nil {
			return err
		}
	}
	text.WriteString(fmt.Sprintf("L%d:\n", switchendlabel))
	text.WriteString("\t// END SWITCH\n")
	return nil
}

func gen_ret(stmt *StmtRet, b *Block) error {
	registers[ACC] = false
	if err := gen_expr(stmt.expr, b); err != nil {
		return err
	}
	text.WriteString(fmt.Sprintf("\tjmp L%d\n", exitfnlabel))
	return nil
}

func gen_stmt(stmt Stmt, b *Block) error {
	switch stmt.Type() {
	case STMT_EXPR:
		registers[ACC] = false
		registers[X] = false
		return gen_expr(stmt.(*AstNode), b)
	case STMT_DECL_FN:
		return gen_fn(stmt.(*DeclFn), b)
	case STMT_DECL_VAR:
		return gen_var(stmt.(*DeclVar), b)
	case STMT_DECL_STRUCT:
		return gen_struct(stmt.(*DeclStruct), b)
	case STMT_ASSIGN:
		return gen_assign(stmt.(*StmtAssign), b)
	case STMT_ASSIGN_STRUCT:
		return gen_assign_struct(stmt.(*StmtAssignStruct), b)
	case STMT_IF:
		return gen_if(stmt.(*StmtIf), b)
	case STMT_WHILE:
		return gen_while(stmt.(*StmtWhile), b)
	case STMT_SWITCH:
		return gen_switch(stmt.(*StmtSwitch), b)
	case STMT_RET:
		return gen_ret(stmt.(*StmtRet), b)
	default:
		return fmt.Errorf("Error: unrecognized statement: %v", stmt.Type())
	}
}

func gen_block(b *Block) error {
	locali = 0
	for _, stmt := range b.Stmts {
		if err := gen_stmt(stmt, b); err != nil {
			return err
		}
	}
	return nil
}

var data strings.Builder
var bss strings.Builder
var text strings.Builder
func gen(b *Block) (string, error) {
	data.WriteString("\t.data\n")
	bss.WriteString("\t.bss\n")
	text.WriteString("\t.text\n")
	if err := gen_block(b); err != nil {
		return "", err
	}
	bss.WriteString("\theap: .space 8192, 0x0\n")
	return fmt.Sprintf("%s\n%s\n%s", text.String(), data.String(), bss.String()), nil
}

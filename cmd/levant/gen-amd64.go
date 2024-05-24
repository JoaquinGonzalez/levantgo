package main

import (
	"fmt"
	"strings"
)

const (
	// registers
	RAX = iota
	RBX
	RCX
	RDX
	RBP
	RSP
	RDI
	RSI
	R8
	R9
	R10
	R11
	R12
	R13
	R14
	R15

	ADDR_REG = iota
	ADDR_LABEL
	ADDR_VAR
	ADDR_IMM

	// asm instructions
	AMOVQ = iota
	ALEAQ
	ACALL
	ARET
)

var regname = map[int]string{
	RAX: "rax",
	RBX: "rbx",
	RCX: "rcx",
	RDX: "rdx",
	RBP: "rbp",
	RSP: "rsp",
	RDI: "rdi",
	RSI: "rsi",
	R8: "r8",
	R9: "r9",
	R10: "r10",
	R11: "r11",
	R12: "r12",
	R13: "r13",
	R14: "r14",
	R15: "r15",
}

var paramreg = map[int]int{
	6: RDI,
	5: RSI,
	4: RDX,
	3: RCX,
	2: R8,
	1: R9,
}

var opnames = map[int]string {
	AMOVQ: "movq",
	ALEAQ: "leaq",
	ACALL: "call",
	ARET: "ret",
}

type AddrVal struct {
	class int
	label string
	reg int
}

func (av *AddrVal) String() string {
	switch av.class {
	case ADDR_REG:
		return fmt.Sprintf("%%%s", regname[av.reg])
	case ADDR_LABEL:
		return av.label
	}
	return ""
}

type GenAmd64 struct {
	text strings.Builder
	data strings.Builder
	regpc int // register parameter count
	strlc int // string label count
}

func NewGenAmd64() *GenAmd64 {
	return &GenAmd64{
		strlc: 0,
	}
}

func (g *GenAmd64) gen(b *Block) (string, error) {
	g.data.WriteString("\t.data\n")
	if err := g.gen_block(b); err != nil {
		return "", err
	}
	for _, stmt := range b.Stmts {
		switch stmt.Type() {
		case STMT_DECL_FN:
			stmtfn := stmt.(*DeclFn)
			g.text.WriteString(fmt.Sprintf("\t.globl %s\n\t.type %s, @function\n%s:\n", stmtfn.idn, stmtfn.idn, stmtfn.idn))
			g.compile(stmtfn.block)
		}
	}
	return fmt.Sprintf("%s%s", g.text.String(), g.data.String()), nil
}

func (g *GenAmd64) compile(b *Block) {
	for _, itr := range b.itrq {
		if itr.addr1 == nil && itr.addr2 == nil {
			g.text.WriteString(fmt.Sprintf("\t%s\n", opnames[itr.op]))
		} else {
			if itr.addr2 == nil {
				g.text.WriteString(fmt.Sprintf("\t%s %s\n", opnames[itr.op], itr.addr1.String()))
			} else {
				g.text.WriteString(fmt.Sprintf("\t%s %s, %s\n", opnames[itr.op], itr.addr2.String(), itr.addr1.String()))
			}
		}
	}
}

func (g *GenAmd64) gen_block(b *Block) error {
	for _, stmt := range b.Stmts {
		if err := g.gen_stmt(b, stmt); err != nil {
			return err
		}
	}
	return nil
}

func (g *GenAmd64) gen_stmt(b *Block, stmt Stmt) error {
	switch stmt.Type() {
	case STMT_EXPR:
		return g.gen_expr(b, stmt.(*AstNode))
	case STMT_DECL_FN:
		return g.gen_fn(b, stmt.(*DeclFn))
	case STMT_RET:
		return g.gen_ret(b, stmt.(*StmtRet))
	default:
		return fmt.Errorf("[gen-amd64] Error: unrecognized statement")
	}
}

func (g *GenAmd64) gen_expr(b *Block, expr *AstNode) error {
	switch expr.token.ttype {
	case TOKEN_TYPE_STRINGVAL:
		return g.alloc_str(b, expr)
	case TOKEN_TYPE_FN:
		g.regpc = 6
		for _, paramExpr := range expr.token.params {
			if err := g.alloc_param(b, paramExpr); err != nil {
				return err
			}
		}
		b.itrq = append(b.itrq, &Itr{
			op: ACALL,
			addr1: &AddrVal{
				class: ADDR_LABEL,
				label: expr.token.val,
			},
		})
		return nil
	default:
		return fmt.Errorf("[gen-amd64] Error: unrecognized expression")
	}
}

func (g *GenAmd64) gen_fn(b *Block, stmt *DeclFn) error {
	if err := g.gen_block(stmt.block); err != nil {
		return err
	}
	return nil
}

func (g *GenAmd64) gen_ret(b *Block, stmt *StmtRet) error {
	b.itrq = append(b.itrq, &Itr{op: ARET})
	return nil
}

func (g *GenAmd64) alloc_param(b *Block, expr *AstNode) error {
	if g.regpc > 0 {
		if err := g.gen_expr(b, expr); err != nil {
			return err
		}
		b.itrq = append(b.itrq, &Itr{
			op: AMOVQ,
			addr1: &AddrVal{
				class: ADDR_REG,
				reg: paramreg[g.regpc],
			},
			addr2: &AddrVal{
				class: ADDR_REG,
				reg: RAX,
			},
		})
		g.regpc--
		return nil
	}
	return fmt.Errorf("[gen-amd64] Error: run out of register for function parameter")
}

func (g *GenAmd64) alloc_str(b *Block, expr *AstNode) error {
	g.strlc++
	g.data.WriteString(fmt.Sprintf("STR%d:\t.string \"%s\"\n", g.strlc, expr.token.val))
	b.itrq = append(b.itrq, &Itr{
		op: ALEAQ,
		addr1: &AddrVal{
			class: ADDR_REG,
			reg: RAX,
		},
		addr2: &AddrVal{
			class: ADDR_LABEL,
			label: fmt.Sprintf("STR%d", g.strlc),
		},
	})
	return nil
}

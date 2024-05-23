package main

import (
	"errors"
	"fmt"
	"io"
	"strconv"
)

const (
	STMT_EXPR = iota
	STMT_DECL_VAR
	STMT_DECL_FN
	STMT_DECL_STRUCT
	STMT_IF
	STMT_WHILE
	STMT_SWITCH
	STMT_RET
	STMT_ASSIGN
	STMT_ASSIGN_STRUCT
	STMT_DEFOP

	VAR_TYPE_AUTO = iota
	VAR_TYPE_INT
	VAR_TYPE_STRING
	VAR_TYPE_BYTE
	VAR_TYPE_STRUCT

	ALLOC_TYPE_STACK = iota
	ALLOC_TYPE_DYNAMIC
	ALLOC_TYPE_STATIC

	RET_NIL = iota
)

type Stmt interface {
	Type() int
}

type Decl interface {
	Idn() string
	Type() int
}

type DeclVar struct {
	idn  string
	val  interface{}
	vtype int
	vtypestr string
	fnparam bool
	parami int
	isarray bool
	arrlen int
	locali int
	dalloc bool
	heapoffset int
	allocation int
}

func NewDeclVar(idn string, vtype int) *DeclVar {
	return &DeclVar{
		idn: idn,
		vtype: vtype,
		fnparam: false,
		isarray: false,
		dalloc: false,
	}
}

func (d *DeclVar) Idn() string {
	return d.idn
}

func (d *DeclVar) Type() int {
	return STMT_DECL_VAR
}

type DeclFn struct {
	idn string
	params []*DeclVar
	block *Block
	rettype int
	rettypestr string
}

func NewDeclFn(idn string, b *Block, params []*DeclVar) *DeclFn {
	return &DeclFn{
		idn: idn,
		params: params,
		block: b,
	}
}

func (d *DeclFn) Idn() string {
	return d.idn
}

func (d *DeclFn) Type() int {
	return STMT_DECL_FN
}

type DeclStruct struct {
	idn string
	properties map[string]*DeclVar
}

func (d *DeclStruct) calc_size() int {
	s := 0
	for _, prop := range d.properties {
		switch prop.vtype {
		case VAR_TYPE_INT:
			fallthrough
		case VAR_TYPE_STRING:
			s += 4
		case VAR_TYPE_BYTE:
			if prop.isarray {
				s += prop.arrlen
			} else {
				s += 1
			}
		}
	}
	return s
}

func (d *DeclStruct) Idn() string {
	return d.idn
}

func (d *DeclStruct) Type() int {
	return STMT_DECL_STRUCT
}

type StmtAssign struct {
	idn string
	expr *AstNode
	isarrayitem bool
	indexexpr *AstNode
}

func NewStmtAssign(idn string, expr *AstNode) *StmtAssign {
	return &StmtAssign{
		idn: idn,
		expr: expr,
	}
}

func (sva *StmtAssign) Type() int {
	return STMT_ASSIGN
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

type StmtWhile struct {
	condition *AstNode
	block *Block
}

func NewStmtWhile(condition *AstNode, block *Block) *StmtWhile {
	return &StmtWhile{
		condition: condition,
		block: block,
	}
}

func (sw *StmtWhile) Type() int {
	return STMT_WHILE
}

type StmtRet struct {
	expr *AstNode
}

func (sr *StmtRet) Type() int {
	return STMT_RET
}

type StmtDefOp struct {
	idn      string
	vtype    int
	expr     *AstNode
	defined  bool
	inloop   bool
}

func (s *StmtDefOp) Type() int {
	return STMT_DEFOP
}

type StmtSwitchCase struct {
	expr *AstNode
	block *Block
}

type StmtSwitch struct {
	expr *AstNode
	caseChain []*StmtSwitchCase
	defaultCase *StmtSwitchCase
}

func (s *StmtSwitch) Type() int {
	return STMT_SWITCH
}

type StmtAssignStruct struct {
	idn string
	typeIdn string
	properties map[string]*AstNode
}

func (s *StmtAssignStruct) Type() int {
	return STMT_ASSIGN_STRUCT
}

type FnCallback func(params []interface{}, b *Block) (interface{}, error)

type Block struct {
	Decls map[string]Decl
	Stmts []Stmt
	Types map[string]*DeclStruct
	prev *Block
	isfn bool
}

func NewBlock() *Block {
	return &Block{
		Decls: map[string]Decl{},
		Stmts: []Stmt{},
		Types: map[string]*DeclStruct{},
		isfn: false,
	}
}

func (b *Block) findFn(idn string) (*DeclFn, bool) {
	v, ok := b.Decls[idn]
	if ok {
		if v.Type() != STMT_DECL_FN {
			return nil, false
		}
		return v.(*DeclFn), true
	}
	pb := b.prev
	for pb != nil {
		v, ok := pb.Decls[idn]
		if ok {
			if v.Type() != STMT_DECL_FN {
				return nil, false
			}
			return v.(*DeclFn), true
		}
		pb = pb.prev
	}
	return nil, false
}

func (b *Block) findVar(idn string) (*DeclVar, bool) {
	v, ok := b.Decls[idn]
	if ok {
		if v.Type() != STMT_DECL_VAR {
			return nil, false
		}
		return v.(*DeclVar), true
	}
	pb := b.prev
	for pb != nil {
		v, ok := pb.Decls[idn]
		if ok {
			if v.Type() != STMT_DECL_VAR {
				return nil, false
			}
			return v.(*DeclVar), true
		}
		pb = pb.prev
	}
	return nil, false
}

func (b *Block) assignVar(idn string, val interface{}) error {
	pb := b
	for pb != nil {
		d, ok := pb.Decls[idn]
		if ok {
			dvar := d.(*DeclVar)
			dvar.val = val
			return nil
		}
		pb = pb.prev
	}
	return fmt.Errorf("Error: undefined variable: %s", idn)
}

func (b *Block) defineVar(decl *DeclVar) error {
	pb := b
	if pb != nil {
		_, ok := pb.Decls[decl.idn]
		if ok {
			return fmt.Errorf("Error: variable already defined: %s", decl.idn)
		}
		pb = pb.prev
	}
	b.Decls[decl.idn] = decl
	return nil
}

type Parser struct {
	scanner *Scanner
	globalb *Block
	inloop bool
}

func NewParser(scanner *Scanner) *Parser {
	return &Parser{
		scanner: scanner,
	}
}

func (p *Parser) Parse() (*Block, error) {
	p.globalb = NewBlock()
	if err := p.scanner.Next(); err != nil {
		return nil, err
	}
	err := p.parse_block(p.globalb)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return p.globalb, nil
}

func (p *Parser) parse_block(b *Block) error {
	for {
		switch p.scanner.Token.ttype {
		case TOKEN_TYPE_RB:
			return nil
		case TOKEN_TYPE_IF:
			if err := p.parse_if(b); err != nil {
				return err
			}
		case TOKEN_TYPE_WHILE:
			if err := p.parse_while(b); err != nil {
				return err
			}
		case TOKEN_TYPE_SWITCH:
			if err := p.parse_switch(b); err != nil {
				return err
			}
		case TOKEN_TYPE_DEF:
			if err :=  p.parse_def(b); err != nil {
				return err
			}
		case TOKEN_TYPE_RET:
			if err := p.parse_ret(b); err != nil {
				return err
			}
		case TOKEN_TYPE_IDN:
			brk, err := p.parse_lexpr(b)
			if err != nil {
				return err
			}
			if brk {
				break
			}
			fallthrough
		default:
			if err := p.parse_expr(); err != nil {
				return err
			}
			b.Stmts = append(b.Stmts, currentExpr)
		}
		if err := p.scanner.Next(); err != nil {
			return err
		}
	}
}

func (p *Parser) parse_expr() error {
	currentExpr = nil
L:
	for {
		switch p.scanner.Token.ttype {
		case TOKEN_TYPE_SC:
			fallthrough
		case TOKEN_TYPE_LB:
			break L
		case TOKEN_TYPE_LSB:
			err := p.parse_array()
			if err != nil {
				return err
			}
		case TOKEN_TYPE_IDN:
			err := p.parse_idn()
			if err != nil {
				return err
			}
		default:
			if err := p.parse_ast_expr(currentExpr, p.scanner.Token); err != nil {
				return err
			}
		}
		if err := p.scanner.Next(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) parse_ast_expr(expr *AstNode, t *Token) error {
	_, ok := precedence[t.ttype]
	if !ok && t.ttype != TOKEN_TYPE_FN {
		return fmt.Errorf("[parser] Error: invalid expression")
	}
	ast_expr(expr, t)
	return nil
}

func (p *Parser) parse_array() error {
	tmpexpr := currentExpr
	atoken := NewToken(TOKEN_TYPE_ARRAY, "")
	if err := p.scanner.Skip(TOKEN_TYPE_LSB); err != nil {
		return err
	}
	for {
		currentExpr = nil
		addt := false
L:
		for {
			switch p.scanner.Token.ttype {
			case TOKEN_TYPE_RSB:
				fallthrough
			case TOKEN_TYPE_COMMA:
				addt = true
				break L
			case TOKEN_TYPE_LSB:
				err := p.parse_array()
				if err != nil {
					return err
				}
			case TOKEN_TYPE_IDN:
				err := p.parse_idn()
				if err != nil {
					return err
				}
			default:
				if err := p.parse_ast_expr(currentExpr, p.scanner.Token); err != nil {
					return err
				}
			}
			if err := p.scanner.Next(); err != nil {
				return err
				//XXX: break
			}
		}
		if addt {
			atoken.params = append(atoken.params, currentExpr)
		}
		if err := p.scanner.Next(); err != nil {
			return err
			//XXX: break
		}
		if p.scanner.Token.ttype == TOKEN_TYPE_RSB {
			break
		}
	}
	if err := p.scanner.Skip(TOKEN_TYPE_RSB); err != nil {
		return err
	}
	currentExpr = tmpexpr
	if err := p.parse_ast_expr(currentExpr, atoken); err != nil {
		return err
	}
	return nil
}

func (p *Parser) parse_idn() error {
	var err error

	token := p.scanner.Token
	if p.scanner.Peek(1, TOKEN_TYPE_LP) {
		tmpexpr := currentExpr
		ftoken := NewToken(TOKEN_TYPE_FN, token.val)
		if err = p.scanner.Advance(2); err != nil {
			return err
		}
		for {
			err = p.parse_fnparam()
			if err != nil {
				return err
			}
			if currentExpr == nil {
				break
			}
			ftoken.params = append(ftoken.params, currentExpr)
			if p.scanner.Token.ttype == TOKEN_TYPE_RP {
				break
			}
			if err = p.scanner.Next(); err != nil {
				return err
			}
		}
		if p.scanner.Token.ttype != TOKEN_TYPE_RP {
			return fmt.Errorf("[parser] Error: unclosed paranthesis in function call")
		}
		currentExpr = tmpexpr
		if err = p.parse_ast_expr(currentExpr, ftoken); err != nil {
			return err
		}
	} else if p.scanner.Peek(1, TOKEN_TYPE_LSB) {
		aitoken := NewToken(TOKEN_TYPE_ARRAYI, token.val)
		tmpexpr := currentExpr
		currentExpr = nil
		if err := p.scanner.Advance(2); err != nil {
			return err
		}
L:
		for {
			token := p.scanner.Token
			switch token.ttype {
			case TOKEN_TYPE_RSB:
				break L
			case TOKEN_TYPE_COLON:
				if len(aitoken.params) > 1 {
					return fmt.Errorf("[parser] Error: invalid array range index syntax")
				}
				aitoken.params = append(aitoken.params, currentExpr)
				currentExpr = nil
			case TOKEN_TYPE_IDN:
				err = p.parse_idn()
				if err != nil {
					return err
				}
			case TOKEN_TYPE_LSB:
				err = p.parse_array()
				if err != nil {
					return err
				}
			default:
				if err = p.parse_ast_expr(currentExpr, token); err != nil {
					return err
				}
			}
			if err := p.scanner.Next(); err != nil {
				return err
			}
		}
		if currentExpr == nil || p.scanner.Token.ttype != TOKEN_TYPE_RSB {
			return fmt.Errorf("[parser] Error: invalid array index")
		}
		aitoken.params = append(aitoken.params, currentExpr)
		currentExpr = tmpexpr
		if err = p.parse_ast_expr(currentExpr, aitoken); err != nil {
			return err
		}
	} else if p.scanner.Peek(1, TOKEN_TYPE_DOT) {
		sptoken := NewToken(TOKEN_TYPE_STRUCTP, p.scanner.Token.val)
		if err := p.scanner.Next(); err != nil {
			return err
		}
		if p.scanner.Token.ttype != TOKEN_TYPE_IDN {
			return fmt.Errorf("[parser] Error: invalid struct item syntax: invalid identifier")
		}
		sptoken.sprop = p.scanner.Token.val
		if err = p.parse_ast_expr(currentExpr, sptoken); err != nil {
			return err
		}
	} else {
		if err = p.parse_ast_expr(currentExpr, token); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) parse_fnparam() error {
	var err error
	currentExpr = nil
	lpcount := 0
L:
	for {
		token := p.scanner.Token
		switch token.ttype {
		case TOKEN_TYPE_LP:
			lpcount++
			if err = p.parse_ast_expr(currentExpr, token); err != nil {
				return err
			}
		case TOKEN_TYPE_RP:
			if lpcount == 0 {
				break L
			} else {
				lpcount--
				if err = p.parse_ast_expr(currentExpr, token); err != nil {
					return err
				}
			}
		case TOKEN_TYPE_COMMA:
			break L
		case TOKEN_TYPE_IDN:
			err = p.parse_idn()
			if err != nil {
				return err
			}
		default:
			if err = p.parse_ast_expr(currentExpr, token); err != nil {
				return err
			}
			break
		}
		if err := p.scanner.Next(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) parse_lexpr(b *Block) (bool, error) {
	var err error
	var indexexpr *AstNode

	pass := true
	isarrayitem := false
	idn := p.scanner.Token.val
	token := p.scanner.Token
	if p.scanner.Peek(1, TOKEN_TYPE_LSB) {
		if err = p.scanner.Advance(2); err != nil {
			return false, err
		}
		currentExpr = nil
L:
		for {
			token := p.scanner.Token
			switch token.ttype {
			case TOKEN_TYPE_RSB:
				break L
			case TOKEN_TYPE_IDN:
				err = p.parse_idn()
				if err != nil {
					return false, err
				}
			default:
				if err = p.parse_ast_expr(currentExpr, token); err != nil {
					return false, err
				}
			}
			if err = p.scanner.Next(); err != nil {
				return false, err
			}
		}
		if p.scanner.Token.ttype != TOKEN_TYPE_RSB {
			return false, fmt.Errorf("[parser] Error: invalid array index syntax: missing ']'")
		}
		indexexpr = currentExpr
		isarrayitem = true
		pass = false
	}
	if p.scanner.Peek(1, TOKEN_TYPE_ASSIGN) {
		//FIXME if struct type is not present it should return an error
		if p.scanner.Peek(2, TOKEN_TYPE_IDN) && p.scanner.Peek(3, TOKEN_TYPE_LB) {
			err = p.parse_assign_struct(b)
			if err != nil {
				return false, err
			}
		} else {
			if err = p.scanner.Advance(2); err != nil {
				return false, err
			}
			err = p.parse_expr()
			if err != nil {
				return false, err
			}
			stmt := NewStmtAssign(idn, currentExpr)
			if isarrayitem {
				stmt.isarrayitem = isarrayitem
				stmt.indexexpr = indexexpr
			}
			b.Stmts = append(b.Stmts, stmt)
		}
		return true, nil
	} else if p.scanner.Peek(1, TOKEN_TYPE_DEFOP) {
		idn := p.scanner.Token.val
		if err = p.scanner.Advance(2); err != nil {
			return false, err
		}
		err = p.parse_expr()
		if err != nil {
			return false, err
		}
		stmt := &StmtDefOp{idn, VAR_TYPE_AUTO, currentExpr, false, p.inloop}
		b.Stmts = append(b.Stmts, stmt)
		return true, nil
	}
	if pass {
		//XXX: dirty hack
		p.scanner.Token = token
		return false, nil
	}
	return false, nil
}

func (p *Parser) parse_assign_struct(b *Block) error {
	var err error

	idn := p.scanner.Token.val
	if err = p.scanner.Advance(2); err != nil {
		return err
	}
	typeIdn := p.scanner.Token.val
	stmt := &StmtAssignStruct{idn, typeIdn, map[string]*AstNode{}}
	if err = p.scanner.Advance(2); err != nil {
		return err
	}
	for {
		if p.scanner.Token.ttype != TOKEN_TYPE_IDN || !p.scanner.Peek(1, TOKEN_TYPE_ASSIGN) {
			return fmt.Errorf("[parser] Error: invalid struct assign syntax: invalid identifier")
		}
		pidn := p.scanner.Token.val
		if err = p.scanner.Advance(2); err != nil {
			return err
		}
		currentExpr = nil
L:
		for {
			token := p.scanner.Token
			switch token.ttype {
			case TOKEN_TYPE_COMMA:
				fallthrough
			case TOKEN_TYPE_RB:
				stmt.properties[pidn] = currentExpr
				break L
			case TOKEN_TYPE_LSB:
				err = p.parse_array()
				if err != nil {
					return err
				}
			case TOKEN_TYPE_IDN:
				err = p.parse_idn()
				if err != nil {
					return err
				}
			default:
				if err = p.parse_ast_expr(currentExpr, token); err != nil {
					return err
				}
			}
			if err = p.scanner.Next(); err != nil {
				return err
			}
		}
		if p.scanner.Token.ttype == TOKEN_TYPE_RB {
			break
		}
		if err = p.scanner.Next(); err != nil {
			return err
		}
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_RB {
		return fmt.Errorf("[parser] Error: invalid struct assign syntax")
	}
	if err = p.scanner.Next(); err != nil {
		return err
	}
	b.Stmts = append(b.Stmts, stmt)
	return nil
}

func (p *Parser) parse_if(b *Block) error {
	var err error

	if err = p.scanner.Next(); err != nil {
		return err
	}
	if err = p.parse_expr(); err != nil {
		return err
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_LB {
		return fmt.Errorf("[parser] Error: invalid if syntax")
	}
	condition := currentExpr
	ifb := NewBlock()
	ifb.prev = b
	if err = p.scanner.Next(); err != nil {
		return err
	}
	if err = p.parse_block(ifb); err != nil {
		return err
	}
	ifstmt := NewStmtIf(condition, ifb)
	if p.scanner.Peek(1, TOKEN_TYPE_ELSE) {
		if p.scanner.Peek(2, TOKEN_TYPE_LB) {
			return fmt.Errorf("[parser] Error: invalid else syntax")
		}
		elseb := NewBlock()
		elseb.prev = b
		if err = p.scanner.Advance(3); err != nil {
			return err
		}
		if err = p.parse_block(elseb); err != nil {
			return err
		}
		ifstmt.stmtElse = elseb
	}
	b.Stmts = append(b.Stmts, ifstmt)
	return nil
}

func (p *Parser) parse_while(b *Block) error {
	var err error

	if err = p.scanner.Next(); err != nil {
		return err
	}
	if err = p.parse_expr(); err != nil {
		return err
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_LB {
		return fmt.Errorf("[parser] Error: invalid while syntax")
	}
	if err = p.scanner.Next(); err != nil {
		return err
	}
	p.inloop = true
	condition := currentExpr
	whileb := NewBlock()
	whileb.prev = b
	if err = p.parse_block(whileb); err != nil {
		return err
	}
	p.inloop = false
	whilestmt := NewStmtWhile(condition, whileb)
	b.Stmts = append(b.Stmts, whilestmt)
	return nil
}

func (p *Parser) parse_switch(b *Block) error {
	var err error

	if err = p.scanner.Next(); err != nil {
		return err
	}
	if err = p.parse_expr(); err != nil {
		return err
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_LB {
		return fmt.Errorf("[parser] Error: invalid switch syntax expecting block")
	}
	if currentExpr == nil {
		return fmt.Errorf("[parser] Error: invalid switch syntax expecting expression")
	}
	stmt := &StmtSwitch{currentExpr, []*StmtSwitchCase{}, nil}
	if err = p.scanner.Next(); err != nil {
		return err
	}
	defaultc := 0
L:
	for {
		var caseexpr *AstNode

		iscase := false
		switch p.scanner.Token.ttype {
		case TOKEN_TYPE_CASE:
			iscase = true
		case TOKEN_TYPE_DEFAULT:
			if defaultc > 0 {
				return fmt.Errorf("[parser] Error: already defined default case in switch")
			}
			iscase = false
			defaultc++
		case TOKEN_TYPE_RB:
			break L
		default:
			return fmt.Errorf("[parser] Error: invalid switch syntax expecting case")
		}
		if iscase {
			if err = p.scanner.Next(); err != nil {
				return err
			}
			if err = p.parse_expr(); err != nil {
				return err
			}
			if currentExpr == nil {
				return fmt.Errorf("[parser] Error: invalid switch case syntax expecting expression")
			}
			caseexpr = currentExpr
		} else {
			if err = p.scanner.Next(); err != nil {
				return err
			}
		}
		if p.scanner.Token.ttype != TOKEN_TYPE_LB {
			return fmt.Errorf("[parser] Error: invalid switch case syntax expecting block")
		}
		caseb := NewBlock()
		caseb.prev = b
		if err = p.scanner.Next(); err != nil {
			return err
		}
		if err = p.parse_block(caseb); err != nil {
			return err
		}
		casestmt := &StmtSwitchCase{caseexpr, caseb}
		if p.scanner.Token.ttype != TOKEN_TYPE_RB {
			return fmt.Errorf("[parser] Error: invalid switch case syntax block with no end")
		}
		if iscase {
			stmt.caseChain = append(stmt.caseChain, casestmt)
		} else {
			stmt.defaultCase = casestmt
		}
		if err = p.scanner.Next(); err != nil {
			return err
		}
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_RB {
		return fmt.Errorf("[parser] Error: invalid switch syntax block with no end")
	}
	b.Stmts = append(b.Stmts, stmt)
	return nil
}

func (p *Parser) parse_def(b *Block) error {
	if err := p.scanner.Next(); err != nil {
		return err
	}
	if p.scanner.Token.ttype == TOKEN_TYPE_LP {
		return p.parse_def_enum(b)
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_IDN {
		return fmt.Errorf("[parser] Error: invalid defintion syntax: missing identifier")
	}
	//XXX: dirty hack
	token := p.scanner.Token
	if p.scanner.Peek(1, TOKEN_TYPE_LP) {
		p.scanner.Token = token
		return p.parse_def_fn(b)
	} else if p.scanner.Peek(1, TOKEN_TYPE_LB) {
		p.scanner.Token = token
		return p.parse_def_struct(b)
	}
	p.scanner.Token = token
	return p.parse_def_var(b)
}

func (p *Parser) parse_def_var(b *Block) error {
	var idn, vtypestr string
	var arrlen int = 0
	var isarray bool = false
	var dalloc bool = false

	idns := []string{}
	idn = p.scanner.Token.val
parseidn:
	idns = append(idns, idn)
	if p.scanner.Peek(1, TOKEN_TYPE_COMMA) {
		if err := p.scanner.Advance(2); err != nil {
			return err
		}
		if p.scanner.Token.ttype != TOKEN_TYPE_IDN {
			return fmt.Errorf("[parser] Error: invalid multi var definition: expecting identifier")
		}
		idn = p.scanner.Token.val
		goto parseidn
	}
	if err := p.scanner.Next(); err != nil {
		return err
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_COLON {
		return fmt.Errorf("[parser] Error: invalid var definition syntax")
	}
	if err := p.scanner.Next(); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("[parser] Error: invalid var definition syntax: missing var type")
		}
		return err
	}
	vtype := VAR_TYPE_AUTO
	switch p.scanner.Token.ttype {
	case TOKEN_TYPE_INT:
		vtype = VAR_TYPE_INT
	case TOKEN_TYPE_STRING:
		vtype = VAR_TYPE_STRING
	case TOKEN_TYPE_BYTE:
		vtype = VAR_TYPE_BYTE
	default:
		if _, ok := p.globalb.Types[p.scanner.Token.val]; ok {
			vtype = VAR_TYPE_STRUCT
			vtypestr = p.scanner.Token.val
		} else {
			return fmt.Errorf("[parser] Error: invalid var definition syntax: invalid var type")
		}
	}
	if err := p.scanner.Next(); err != nil {
		return err
	}
	if p.scanner.Token.ttype == TOKEN_TYPE_LSB {
		if !p.scanner.Peek(1, TOKEN_TYPE_NUMBER) {
			return fmt.Errorf("[parser] Error: invalid array definition: array length needs to be a number")
		}
		if !p.scanner.Peek(2, TOKEN_TYPE_RSB) {
			fmt.Printf("p.scanner.Token: %v\n", p.scanner.Token)
			return fmt.Errorf("[parser] Error: invalid array definition syntax")
		}
		if err := p.scanner.Next(); err != nil {
			return err
		}
		arrlen64, err := strconv.ParseInt(p.scanner.Token.val, 10, 32)
		if err != nil {
			return err
		}
		arrlen = int(arrlen64)
		isarray = true
		if err := p.scanner.Advance(2); err != nil {
			if errors.Is(err, io.EOF) {
				return fmt.Errorf("[parser] Error: invalid var definition syntax")
			}
			return err
		}
	}
	if p.scanner.Token.ttype == TOKEN_TYPE_LB && p.scanner.Peek(1, TOKEN_TYPE_RB) {
		dalloc = true
		if err := p.scanner.Advance(2); err != nil {
			if errors.Is(err, io.EOF) {
				return fmt.Errorf("[parser] Error: invalid var definition syntax: missing semi colon")
			}
			return err
		}
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_SC {
		return fmt.Errorf("[parser] Error: invalid var definition syntax: missing semi colon")
	}
	for _, ridn := range idns {
		dvar := NewDeclVar(ridn, vtype)
		dvar.arrlen = arrlen
		dvar.isarray = isarray
		dvar.dalloc = dalloc
		dvar.vtypestr = vtypestr
		b.Stmts = append(b.Stmts, dvar)
	}
	return nil
}

func (p *Parser) parse_def_fn(b *Block) error {
	var err error

	fidn := p.scanner.Token.val
	if err := p.scanner.Advance(2); err != nil {
		return err
	}
	fnparams := []*DeclVar{}
	if p.scanner.Token.ttype != TOKEN_TYPE_RP {
		parami := 0
		for {
			token := p.scanner.Token
			if token.ttype != TOKEN_TYPE_IDN {
				return fmt.Errorf("[parser] Error: invalid syntax of function definition invalid parameters")
			}
			pvar := NewDeclVar(token.val, VAR_TYPE_AUTO)
			pvar.fnparam = true
			pvar.parami = parami
			parami++
			if !p.scanner.Peek(1, TOKEN_TYPE_COLON) {
				return fmt.Errorf("[parser] Error: invalid syntax of function definition missing type")
			}
			if err := p.scanner.Advance(2); err != nil {
				if errors.Is(err, io.EOF) {
					return fmt.Errorf("[parser] Error: invalid syntax of function definition missing type")
				}
				return err
			}
			switch p.scanner.Token.ttype {
			case TOKEN_TYPE_INT:
				pvar.vtype = VAR_TYPE_INT
			case TOKEN_TYPE_STRING:
				pvar.vtype = VAR_TYPE_STRING
			case TOKEN_TYPE_BYTE:
				pvar.vtype = VAR_TYPE_BYTE
			default:
				return fmt.Errorf("[parser] Error: invalid syntax of function definition invalid type")
			}
			fnparams = append(fnparams, pvar)
			if p.scanner.Peek(1, TOKEN_TYPE_COMMA) {
				if err := p.scanner.Advance(2); err != nil {
					return err
				}
				continue
			} else if p.scanner.Peek(1, TOKEN_TYPE_RP) {
				if err := p.scanner.Next(); err != nil {
					return err
				}
				break
			}
			return fmt.Errorf("[parser] Error: invalid syntax of function definition")
		}
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_RP {
		return fmt.Errorf("[parser] Error: invalid syntax of function definition missing parenthesis")
	}
	if err := p.scanner.Next(); err != nil {
		return err
	}
	rettype := RET_NIL
	var rettypestr string
	if p.scanner.Token.ttype == TOKEN_TYPE_COLON {
		if err := p.scanner.Next(); err != nil {
			if errors.Is(err, io.EOF) {
				return fmt.Errorf("[parser] Error: function return type is not set")
			}
			return err
		}
		switch p.scanner.Token.ttype {
		case TOKEN_TYPE_INT:
			rettype = VAR_TYPE_INT
		case TOKEN_TYPE_STRING:
			rettype = VAR_TYPE_STRING
		case TOKEN_TYPE_BYTE:
			rettype = VAR_TYPE_BYTE
		default:
			return fmt.Errorf("[parser] Error: function return type is invalid")
		}
		if err := p.scanner.Next(); err != nil {
			return err
		}
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_LB {
		return fmt.Errorf("[parser] Error: function definition missing block")
	}
	if err := p.scanner.Next(); err != nil {
		return err
	}
	fnb := NewBlock()
	fnb.prev = b
	fnb.isfn = true
	if err = p.parse_block(fnb); err != nil {
		return err
	}
	fndecl := NewDeclFn(fidn, fnb, fnparams)
	fndecl.rettype = rettype
	fndecl.rettypestr = rettypestr
	b.Stmts = append(b.Stmts, fndecl)
	return nil
}

func (p *Parser) parse_def_struct(b *Block) error {
	idn := p.scanner.Token.val
	sdecl := &DeclStruct{
		idn: idn,
		properties: map[string]*DeclVar{},
	}
	if err := p.scanner.Advance(2); err != nil {
		return err
	}
	parami := 0
	for {
		vdeclidns := []string{}
		for {
			if p.scanner.Token.ttype == TOKEN_TYPE_SC || p.scanner.Token.ttype == TOKEN_TYPE_RB {
				break
			}
			if p.scanner.Token.ttype != TOKEN_TYPE_IDN {
				return fmt.Errorf("[parser] Error: invalid struct syntax: invalid identifier")
			}
			if p.scanner.Peek(1, TOKEN_TYPE_COMMA) {
				vdeclidns = append(vdeclidns, p.scanner.Token.val)
				if err := p.scanner.Advance(2); err != nil {
					return err
				}
				continue
			}
			if p.scanner.Peek(1, TOKEN_TYPE_COLON) {
				if p.scanner.Token.ttype != TOKEN_TYPE_IDN {
					return fmt.Errorf("[parser] Error: invalid struct syntax: invalid variable type")
				}
				vdeclidns = append(vdeclidns, p.scanner.Token.val)
				if err := p.scanner.Advance(2); err != nil {
					return err
				}
				for _, vidn := range vdeclidns {
					var vtype int
					var err error

					if vtype, err = token_to_vtype(p.scanner.Token); err != nil {
						return err
					}
					dvar := NewDeclVar(vidn, vtype)
					if p.scanner.Peek(1, TOKEN_TYPE_LSB) {
						var index int64

						if err := p.scanner.Advance(2); err != nil {
							return err
						}
						if p.scanner.Token.ttype != TOKEN_TYPE_NUMBER {
							return fmt.Errorf("[parser] Error: invalid struct syntax: invalid array expecting number")
						}
						if !p.scanner.Peek(1, TOKEN_TYPE_RSB) {
							return fmt.Errorf("[parser] Error: invalid struct syntax: invalid array expecting ]")
						}
						if index, err = strconv.ParseInt(p.scanner.Token.val, 10, 32); err != nil {
							return err
						}
						dvar.arrlen = int(index)
						dvar.isarray = true
						if err := p.scanner.Next(); err != nil {
							return err
						}
					}
					dvar.parami = parami
					parami++
					sdecl.properties[vidn] = dvar
				}
			}
			if err := p.scanner.Next(); err != nil {
				return err
			}
		}
		if p.scanner.Token.ttype == TOKEN_TYPE_RB {
			break
		}
		if err := p.scanner.Next(); err != nil {
			return err
		}
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_RB {
		return fmt.Errorf("[parser] Error: invalid struct syntax")
	}
	b.Stmts = append(b.Stmts, sdecl)
	p.globalb.Types[idn] = sdecl
	return nil
}

func (p *Parser) parse_def_enum(b *Block) error {
	if err := p.scanner.Next(); err != nil {
		return err
	}
	iotac := -1
	for {
		if p.scanner.Token.ttype != TOKEN_TYPE_IDN {
			return fmt.Errorf("[parser] Error: invalid def enum syntax expecting identifier")
		}
		idn := p.scanner.Token.val
		if err := p.scanner.Next(); err != nil {
			return err
		}
		if iotac < 0 {
			if p.scanner.Token.ttype != TOKEN_TYPE_EQ && !p.scanner.Peek(1, TOKEN_TYPE_IOTA) {
				return fmt.Errorf("[parser] Error: invalid def eum syntax expecting start of enum")
			}
			if err := p.scanner.Advance(2); err != nil {
				if errors.Is(err, io.EOF) {
					return fmt.Errorf("[parser] Error: invalid def eum syntax expecting comma")
				}
				return err
			}
		}
		if p.scanner.Token.ttype != TOKEN_TYPE_COMMA {
			return fmt.Errorf("[parser] Error: invalid def eum syntax expecting comma")
		}
		dvar := NewDeclVar(idn, VAR_TYPE_INT)
		dvar.allocation = ALLOC_TYPE_STATIC
		iotac++
		dvar.val = iotac
		b.Stmts = append(b.Stmts, dvar)
		if err := p.scanner.Next(); err != nil {
			return err
		}
		if p.scanner.Token.ttype == TOKEN_TYPE_RP {
			break
		}
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_RP {
		return fmt.Errorf("[parser] Error: invalid def eum syntax missing parenthesis")
	}
	if err := p.scanner.Next(); err != nil {
		return err
	}
	if p.scanner.Token.ttype != TOKEN_TYPE_SC {
		return fmt.Errorf("[parser] Error: invalid def eum syntax missing semi colon")
	}
	return nil
}

func (p *Parser) parse_ret(b *Block) error {
	var err error

	if err := p.scanner.Next(); err != nil {
		return fmt.Errorf("[parser] Error: invalid syntax for ret")
	}
	if err = p.parse_expr(); err != nil {
		return err
	}
	stmtret := &StmtRet{currentExpr}
	b.Stmts = append(b.Stmts, stmtret)
	return err
}

func token_to_vtype(t *Token) (int, error) {
	switch t.ttype {
	case TOKEN_TYPE_INT:
		return VAR_TYPE_INT, nil
	case TOKEN_TYPE_STRING:
		return VAR_TYPE_STRING, nil
	case TOKEN_TYPE_BYTE:
		return VAR_TYPE_BYTE, nil
	default:
		return -1, fmt.Errorf("Error: token is not a valid variable type")
	}
}

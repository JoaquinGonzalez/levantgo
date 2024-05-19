package main

import (
	"fmt"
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
		isfn: false,
	}
}

var globalFn map[string]FnCallback = map[string]FnCallback{}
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
			if err = parse_ast_expr(currentExpr, token); err != nil {
				return nil, err
			}
			break
		case TOKEN_TYPE_RP:
			if lpcount == 0 {
				exit = true
			} else {
				lpcount--
				if err = parse_ast_expr(currentExpr, token); err != nil {
					return nil, err
				}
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
	if litem.advance(1) != nil {
		switch litem.next.val.ttype {
		case TOKEN_TYPE_LP:
			tmpexpr := currentExpr
			ftoken := NewToken(TOKEN_TYPE_FN, token.val)
			litem = litem.advance(2)
			for litem != nil {
				litem, err = parse_fnparam(litem)
				if err != nil {
					return nil, err
				}
				if currentExpr == nil {
					break
				}
				ftoken.params = append(ftoken.params, currentExpr)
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
		case TOKEN_TYPE_LSB:
			aitoken := NewToken(TOKEN_TYPE_ARRAYI, token.val)
			tmpexpr := currentExpr
			currentExpr = nil
			exit := false
			litem = litem.advance(2)
			for litem != nil {
				token := litem.val
				switch token.ttype {
				case TOKEN_TYPE_RSB:
					exit = true
				case TOKEN_TYPE_COLON:
					if len(aitoken.params) > 1 {
						return nil, fmt.Errorf("Error: invalid array range index syntax")
					}
					aitoken.params = append(aitoken.params, currentExpr)
					currentExpr = nil
				case TOKEN_TYPE_IDN:
					litem, err = parse_idn(litem)
					if err != nil {
						return nil, err
					}
				case TOKEN_TYPE_LSB:
					litem, err = parse_array(litem)
					if err != nil {
						return nil, err
					}
				default:
					if err = parse_ast_expr(currentExpr, token); err != nil {
						return nil, err
					}
				}
				if exit { break }
				litem = litem.advance(1)
			}
			if currentExpr == nil || litem == nil || litem.val.ttype != TOKEN_TYPE_RSB {
				return nil, fmt.Errorf("Error: invalid array index")
			}
			aitoken.params = append(aitoken.params, currentExpr)
			currentExpr = tmpexpr
			if err = parse_ast_expr(currentExpr, aitoken); err != nil {
				return nil, err
			}
		case TOKEN_TYPE_ASSIGN:
			// TODO implement assign inside expression
		case TOKEN_TYPE_DOT:
			sptoken := NewToken(TOKEN_TYPE_STRUCTP, litem.val.val)
			litem = litem.advance(2)
			if litem.val.ttype != TOKEN_TYPE_IDN {
				return nil, fmt.Errorf("Error: invalid struct item syntax: invalid identifier")
			}
			sptoken.sprop = litem.val.val
			if err = parse_ast_expr(currentExpr, sptoken); err != nil {
				return nil, err
			}
		default:
			if err = parse_ast_expr(currentExpr, token); err != nil {
				return nil, err
			}
			break
		}
	} else {
		if err = parse_ast_expr(currentExpr, token); err != nil {
			return nil, err
		}
	}
	return litem, nil
}

func parse_array(litem *ListItem[*Token]) (*ListItem[*Token], error) {
	var err error
	tmpexpr := currentExpr
	atoken := NewToken(TOKEN_TYPE_ARRAY, "")
	litem = litem.advance(1)
	for litem != nil {
		currentExpr = nil
		exit := false
		for litem != nil {
			token := litem.val
			switch token.ttype {
			case TOKEN_TYPE_RSB:
				fallthrough
			case TOKEN_TYPE_COMMA:
				exit = true
			case TOKEN_TYPE_LSB:
				litem, err = parse_array(litem)
				if err != nil {
					return nil, err
				}
			case TOKEN_TYPE_IDN:
				litem, err = parse_idn(litem)
				if err != nil {
					return nil, err
				}
			default:
				if err = parse_ast_expr(currentExpr, token); err != nil {
					return nil, err
				}
			}
			if exit { break }
			litem = litem.advance(1)
		}
		if exit {
			atoken.params = append(atoken.params, currentExpr)
		}
		if litem == nil || litem.val.ttype == TOKEN_TYPE_RSB {
			break
		}
		litem = litem.advance(1)
	}
	if litem == nil || litem.val.ttype != TOKEN_TYPE_RSB {
		return nil, fmt.Errorf("Error: unclosed array")
	}
	currentExpr = tmpexpr
	if err := parse_ast_expr(currentExpr, atoken); err != nil {
		return nil, err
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
		case TOKEN_TYPE_LSB:
			litem, err = parse_array(litem)
			if err != nil {
				return nil, err
			}
			break
		case TOKEN_TYPE_IDN:
			litem, err = parse_idn(litem)
			if err != nil {
				return nil, err
			}
			break
		default:
			if err = parse_ast_expr(currentExpr, token); err != nil {
				return nil, err
			}
			break
		}
		if exit { break }
		litem = litem.advance(1)
	}
	return litem, nil
}

func parse_if(litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	var err error
	litem, err = parse_expr(litem.advance(1))
	if err != nil {
		return nil, err
	}
	if !peek_token(litem, 0, TOKEN_TYPE_LB) {
		return nil, fmt.Errorf("Error: invalid if syntax")
	}
	condition := currentExpr
	ifb := NewBlock()
	ifb.prev = b
	litem, err = parse_block(litem.advance(1), ifb)
	if err != nil {
		return nil, err
	}
	ifstmt := NewStmtIf(condition, ifb)
	if peek_token(litem, 1, TOKEN_TYPE_ELSE) {
		if !peek_token(litem, 2, TOKEN_TYPE_LB) { 
			return nil, fmt.Errorf("Error: invalid else syntax")
		}
		elseb := NewBlock()
		elseb.prev = b
		litem, err = parse_block(litem.advance(3), elseb)
		if err != nil {
			return nil, err
		}
		ifstmt.stmtElse = elseb
	}
	b.Stmts = append(b.Stmts, ifstmt)
	return litem, nil
}

var inloop = false
func parse_while(litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	var err error
	litem, err = parse_expr(litem.advance(1))
	if err != nil {
		return nil, err
	}
	if !peek_token(litem, 0, TOKEN_TYPE_LB) {
		return nil, fmt.Errorf("Error: invalid while syntax")
	}
	inloop = true
	condition := currentExpr
	whileb := NewBlock()
	whileb.prev = b
	litem, err = parse_block(litem.advance(1), whileb)
	if err != nil {
		return nil, err
	}
	inloop = false
	whilestmt := NewStmtWhile(condition, whileb)
	b.Stmts = append(b.Stmts, whilestmt)
	return litem, nil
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

func parse_switch(litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	var err error
	litem, err = parse_expr(litem.advance(1))
	if err != nil {
		return nil, err
	}
	if litem == nil || litem.val.ttype != TOKEN_TYPE_LB {
		return nil, fmt.Errorf("Error: invalid switch syntax expecting block")
	}
	if currentExpr == nil {
		return nil, fmt.Errorf("Error: invalid switch syntax expecting expression")
	}
	stmt := &StmtSwitch{currentExpr, []*StmtSwitchCase{}, nil}
	litem = litem.advance(1)
	defaultc := 0
	exit := false
	for litem != nil {
		iscase := false
		switch litem.val.ttype {
		case TOKEN_TYPE_CASE:
			iscase = true
		case TOKEN_TYPE_DEFAULT:
			if defaultc > 0 {
				return nil, fmt.Errorf("Error: already defined default case in switch")
			}
			iscase = false
			defaultc++
		case TOKEN_TYPE_RB:
			exit = true
		default:
			return nil, fmt.Errorf("Error: invalid switch syntax expecting case")
		}
		if exit {
			break
		}
		var caseexpr *AstNode
		if iscase {
			litem, err = parse_expr(litem.advance(1))
			if err != nil {
				return nil, err
			}
			if currentExpr == nil {
				return nil, fmt.Errorf("Error: invalid switch case syntax expecting expression")
			}
			caseexpr = currentExpr
		} else {
			litem = litem.advance(1)
		}
		if litem == nil || litem.val.ttype != TOKEN_TYPE_LB {
			return nil, fmt.Errorf("Error: invalid switch case syntax expecting block")
		}
		caseb := NewBlock()
		caseb.prev = b
		litem, err = parse_block(litem.advance(1), caseb)
		if err != nil {
			return nil, err
		}
		casestmt := &StmtSwitchCase{caseexpr, caseb}
		if litem == nil || litem.val.ttype != TOKEN_TYPE_RB {
			return nil, fmt.Errorf("Error: invalid switch case syntax block with no end")
		}
		if iscase {
			stmt.caseChain = append(stmt.caseChain, casestmt)
		} else {
			stmt.defaultCase = casestmt
		}
		litem = litem.advance(1)
	}
	if litem == nil || litem.val.ttype != TOKEN_TYPE_RB {
		return nil, fmt.Errorf("Error: invalid switch syntax block with no end")
	}
	b.Stmts = append(b.Stmts, stmt)
	return litem, nil
}

func parse_def_fn(fidn string, litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	var err error
	litem = litem.advance(1)
	fnparams := []*DeclVar{}
	if litem != nil && litem.val.ttype != TOKEN_TYPE_RP {
		parami := 0
		for litem != nil {
			token := litem.val
			if token.ttype != TOKEN_TYPE_IDN {
				return nil, fmt.Errorf("Error: invalid syntax of function definition invalid parameters")
			}
			pvar := NewDeclVar(token.val, VAR_TYPE_AUTO)
			pvar.fnparam = true
			pvar.parami = parami
			parami++
			if !peek_token(litem, 1, TOKEN_TYPE_COLON) {
				return nil, fmt.Errorf("Error: invalid syntax of function definition missing type")
			}
			litem = litem.advance(2)
			if litem == nil {
				return nil, fmt.Errorf("Error: invalid syntax of function definition missing type")
			}
			switch litem.val.ttype {
			case TOKEN_TYPE_INT:
				pvar.vtype = VAR_TYPE_INT
			case TOKEN_TYPE_STRING:
				pvar.vtype = VAR_TYPE_STRING
			case TOKEN_TYPE_BYTE:
				pvar.vtype = VAR_TYPE_BYTE
			default:
				return nil, fmt.Errorf("Error: invalid syntax of function definition invalid type")
			}
			fnparams = append(fnparams, pvar)
			if peek_token(litem, 1, TOKEN_TYPE_COMMA) {
				litem = litem.advance(2)
				continue
			} else if peek_token(litem, 1, TOKEN_TYPE_RP) {
				litem = litem.advance(1)
				break
			}
			return nil, fmt.Errorf("Error: invalid syntax of function definition")
		}
	}
	if litem == nil || litem.val.ttype != TOKEN_TYPE_RP {
		return nil, fmt.Errorf("Error: invalid syntax of function definition missing parenthesis")
	}
	litem = litem.advance(1)
	rettype := RET_NIL
	var rettypestr string
	if litem.val.ttype == TOKEN_TYPE_COLON {
		litem = litem.advance(1)
		if litem == nil {
			return nil, fmt.Errorf("Error: function return type is not set")
		}
		switch litem.val.ttype {
		case TOKEN_TYPE_INT:
			rettype = VAR_TYPE_INT
		case TOKEN_TYPE_STRING:
			rettype = VAR_TYPE_STRING
		case TOKEN_TYPE_BYTE:
			rettype = VAR_TYPE_BYTE
		default:
			return nil, fmt.Errorf("Error: function return type is invalid")
		}
		litem = litem.advance(1)
	}
	if !peek_token(litem, 0, TOKEN_TYPE_LB) {
		return nil, fmt.Errorf("Error: function definition missing block")
	}
	litem = litem.advance(1)
	fnb := NewBlock()
	fnb.prev = b
	fnb.isfn = true
	litem, err = parse_block(litem, fnb)
	if err != nil {
		return nil, err
	}
	fndecl := NewDeclFn(fidn, fnb, fnparams)
	fndecl.rettype = rettype
	fndecl.rettypestr = rettypestr
	b.Stmts = append(b.Stmts, fndecl)
	return litem, nil
}

func parse_def_var(idn string, litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	if litem.val.ttype != TOKEN_TYPE_COLON {
		return nil, fmt.Errorf("Error: invalid var definition syntax")
	}
	litem = litem.advance(1)
	if litem == nil {
		return nil, fmt.Errorf("Error: invalid var definition syntax: missing var type")
	}
	dvar := NewDeclVar(idn, VAR_TYPE_AUTO)
	switch litem.val.ttype {
	case TOKEN_TYPE_INT:
		dvar.vtype = VAR_TYPE_INT
	case TOKEN_TYPE_STRING:
		dvar.vtype = VAR_TYPE_STRING
	case TOKEN_TYPE_BYTE:
		dvar.vtype = VAR_TYPE_BYTE
	default:
		if _, ok := global.Types[litem.val.val]; ok {
			dvar.vtype = VAR_TYPE_STRUCT
			dvar.vtypestr = litem.val.val
		} else {
			return nil, fmt.Errorf("Error: invalid var definition syntax: invalid var type")
		}
	}
	litem = litem.advance(1)
	if litem.val.ttype == TOKEN_TYPE_LSB {
		if !peek_token(litem, 1, TOKEN_TYPE_NUMBER) {
			return nil, fmt.Errorf("Error: invalid array definition: array length needs to be a number")
		}
		if !peek_token(litem, 2, TOKEN_TYPE_RSB) {
			return nil, fmt.Errorf("Error: invalid array defnition syntax")
		}
		litem = litem.advance(1)
		arrlen, err := strconv.ParseInt(litem.val.val, 10, 32)
		if err != nil {
			return nil, err
		}
		dvar.arrlen = int(arrlen)
		dvar.isarray = true
		litem= litem.advance(2)
	}
	if litem == nil {
		return nil, fmt.Errorf("Error: invalid var definition syntax")
	}
	if litem.val.ttype == TOKEN_TYPE_LB && peek_token(litem, 1, TOKEN_TYPE_RB) {
		dvar.dalloc = true
		litem = litem.advance(2)
	}
	if litem == nil || litem.val.ttype != TOKEN_TYPE_SC {
		return nil, fmt.Errorf("Error: invalid var definition syntax: missing semi colon")
	}
	b.Stmts = append(b.Stmts, dvar)
	return litem, nil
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

func parse_def_struct(idn string, litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	sdecl := &DeclStruct{
		idn: idn,
		properties: map[string]*DeclVar{},
	}
	litem = litem.advance(1)
	parami := 0
	for litem != nil {
		vdeclidns := []string{}
		for litem != nil {
			if litem.val.ttype == TOKEN_TYPE_SC || litem.val.ttype == TOKEN_TYPE_RB {
				break
			}
			if litem.val.ttype != TOKEN_TYPE_IDN {
				return nil, fmt.Errorf("Error: invalid struct syntax: invalid identifier")
			}
			if peek_token(litem, 1, TOKEN_TYPE_COMMA) {
				vdeclidns = append(vdeclidns, litem.val.val)
				litem = litem.advance(2)
				continue
			}
			if peek_token(litem, 1, TOKEN_TYPE_COLON) {
				if litem.val.ttype != TOKEN_TYPE_IDN {
					return nil, fmt.Errorf("Error: invalid struct syntax: invalid variable type")
				}
				vdeclidns = append(vdeclidns, litem.val.val)
				litem = litem.advance(2)
				for _, vidn := range vdeclidns {
					vtype, err := token_to_vtype(litem.val)
					if err != nil {
						return nil, err
					}
					dvar := NewDeclVar(vidn, vtype)
					if peek_token(litem, 1, TOKEN_TYPE_LSB) {
						litem = litem.advance(2)
						if !peek_token(litem, 0, TOKEN_TYPE_NUMBER) {
							return nil, fmt.Errorf("Error: invalid struct syntax: invalid array expecting number")
						}
						if !peek_token(litem, 1, TOKEN_TYPE_RSB) {
							return nil, fmt.Errorf("Error: invalid struct syntax: invalid array expecting ]")
						}
						index, err := strconv.ParseInt(litem.val.val, 10, 32)
						if err != nil {
							return nil, err
						}
						dvar.arrlen = int(index)
						dvar.isarray = true
						litem = litem.advance(1)
					}
					dvar.parami = parami
					parami++
					sdecl.properties[vidn] = dvar
				}
			}
			litem = litem.advance(1)
		}
		if litem.val.ttype == TOKEN_TYPE_RB {
			break
		}
		litem = litem.advance(1)
	}
	if litem.val.ttype != TOKEN_TYPE_RB {
		return nil, fmt.Errorf("Error: invalid struct syntax")
	}
	b.Stmts = append(b.Stmts, sdecl)
	global.Types[idn] = sdecl
	return litem, nil
}

func parse_def_enum(litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	litem = litem.advance(1)
	iotac := -1
	for litem != nil {
		if litem.val.ttype != TOKEN_TYPE_IDN {
			return nil, fmt.Errorf("Error: invalid def enum syntax expecting identifier")
		}
		idn := litem.val.val
		litem = litem.advance(1)
		if iotac < 0 {
			if litem.val.ttype != TOKEN_TYPE_EQ && !peek_token(litem, 1, TOKEN_TYPE_IOTA) {
				return nil, fmt.Errorf("Error: invalid def eum syntax expecting start of enum")
			}
			litem = litem.advance(2)
		}
		if litem == nil || litem.val.ttype != TOKEN_TYPE_COMMA {
			return nil, fmt.Errorf("Error: invalid def eum syntax expecting comma")
		}
		dvar := NewDeclVar(idn, VAR_TYPE_INT)
		dvar.allocation = ALLOC_TYPE_STATIC
		iotac++
		dvar.val = iotac
		b.Stmts = append(b.Stmts, dvar)
		litem = litem.advance(1)
		if litem.val.ttype == TOKEN_TYPE_RP {
			break
		}
	}
	if !peek_token(litem, 0, TOKEN_TYPE_RP) {
		return nil, fmt.Errorf("Error: invalid def eum syntax missing parenthesis")
	}
	litem = litem.advance(1)
	if !peek_token(litem, 0, TOKEN_TYPE_SC) {
		return nil, fmt.Errorf("Error: invalid def eum syntax missing semi colon")
	}
	return litem, nil
}

func parse_def(litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	litem = litem.advance(1)
	if litem.val.ttype == TOKEN_TYPE_LP {
		return parse_def_enum(litem, b)
	}
	if litem == nil || litem.val.ttype != TOKEN_TYPE_IDN {
		return nil, fmt.Errorf("Error: invalid defintion syntax: missing identifier")
	}
	idn := litem.val.val
	litem = litem.advance(1)
	switch litem.val.ttype {
	case TOKEN_TYPE_LP:
		return parse_def_fn(idn, litem, b)
	case TOKEN_TYPE_LB:
		return parse_def_struct(idn, litem, b)
	default:
		return parse_def_var(idn, litem, b)
	}
}

func parse_ret(litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	var err error
	if litem.advance(1) == nil {
		return nil, fmt.Errorf("Error: invalid syntax for ret")
	}
	litem, err = parse_expr(litem.advance(1))
	if err != nil {
		return nil, err
	}
	stmtret := &StmtRet{currentExpr}
	b.Stmts = append(b.Stmts, stmtret)
	return litem, err
}

type StmtAssignStruct struct {
	idn string
	typeIdn string
	properties map[string]*AstNode
}

func (s *StmtAssignStruct) Type() int {
	return STMT_ASSIGN_STRUCT
}

func parse_assign_struct(litem *ListItem[*Token], b *Block) (*ListItem[*Token], error) {
	var err error
	idn := litem.val.val
	litem = litem.advance(2)
	typeIdn := litem.val.val
	stmt := &StmtAssignStruct{idn, typeIdn, map[string]*AstNode{}}
	litem = litem.advance(2)
	for litem != nil {
		if litem.val.ttype != TOKEN_TYPE_IDN || !peek_token(litem, 1, TOKEN_TYPE_ASSIGN) {
			return nil, fmt.Errorf("Error: invalid struct assign syntax: invalid identifier")
		}
		pidn := litem.val.val
		litem = litem.advance(2)
		exit := false
		currentExpr = nil
		for litem != nil {
			token := litem.val
			switch token.ttype {
			case TOKEN_TYPE_COMMA:
				fallthrough
			case TOKEN_TYPE_RB:
				stmt.properties[pidn] = currentExpr
				exit = true
			case TOKEN_TYPE_LSB:
				litem, err = parse_array(litem)
				if err != nil {
					return nil, err
				}
			case TOKEN_TYPE_IDN:
				litem, err = parse_idn(litem)
				if err != nil {
					return nil, err
				}
			default:
				if err = parse_ast_expr(currentExpr, token); err != nil {
					return nil, err
				}
			}
			if exit { break }
			litem = litem.advance(1)
		}
		if litem.val.ttype == TOKEN_TYPE_RB {
			break
		}
		litem = litem.advance(1)
	}
	if litem.val.ttype != TOKEN_TYPE_RB {
		return nil, fmt.Errorf("Error: invalid struct assign syntax")
	}
	litem = litem.advance(1)
	b.Stmts = append(b.Stmts, stmt)
	return litem, nil
}

func parse_lexpr(litem *ListItem[*Token], b *Block) (*ListItem[*Token], bool, error) {
	var err error
	var indexexpr *AstNode
	isarrayitem := false
	idn := litem.val.val
	if peek_token(litem, 1, TOKEN_TYPE_LSB) {
		litem = litem.advance(2)
		exit := false
		currentExpr = nil
		for litem != nil {
			token := litem.val
			switch token.ttype {
			case TOKEN_TYPE_RSB:
				exit = true
			case TOKEN_TYPE_IDN:
				litem, err = parse_idn(litem)
				if err != nil {
					return nil, false, err
				}
			default:
				if err = parse_ast_expr(currentExpr, token); err != nil {
					return nil, false, err
				}
			}
			if exit { break }
			litem = litem.advance(1)
		}
		if litem == nil || litem.val.ttype != TOKEN_TYPE_RSB {
			return nil, false, fmt.Errorf("Error: invalid array index syntax: missing ']'")
		}
		indexexpr = currentExpr
		isarrayitem = true
	}
	if peek_token(litem, 1, TOKEN_TYPE_ASSIGN) {
		if peek_token(litem, 2, TOKEN_TYPE_IDN) && peek_token(litem, 3, TOKEN_TYPE_LB) {
			litem, err = parse_assign_struct(litem, b)
			if err != nil {
				return nil, false, err
			}
		} else {
			litem, err = parse_expr(litem.advance(2))
			if err != nil {
				return nil, false, err
			}
			stmt := NewStmtAssign(idn, currentExpr)
			if isarrayitem {
				stmt.isarrayitem = isarrayitem
				stmt.indexexpr = indexexpr
			}
			b.Stmts = append(b.Stmts, stmt)
		}
		return litem, true, nil
	}
	if peek_token(litem, 1, TOKEN_TYPE_DEFOP) {
		idn := litem.val.val
		litem, err = parse_expr(litem.advance(2))
		if err != nil {
			return nil, false, err
		}
		stmt := &StmtDefOp{idn, VAR_TYPE_AUTO, currentExpr, false, inloop}
		b.Stmts = append(b.Stmts, stmt)
		return litem, true, nil
	}
	return litem, false, nil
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
		case TOKEN_TYPE_WHILE:
			litem, err = parse_while(litem, b)
			if err != nil {
				return  nil, err
			}
			break
		case TOKEN_TYPE_SWITCH:
			litem, err = parse_switch(litem, b)
			if err != nil {
				return nil, err
			}
		case TOKEN_TYPE_DEF:
			litem, err = parse_def(litem, b)
			if err != nil {
				return nil, err
			}
		case TOKEN_TYPE_RET:
			litem, err = parse_ret(litem, b)
			if err != nil {
				return nil, err
			}
		case TOKEN_TYPE_IDN:
			var brk bool
			litem, brk, err = parse_lexpr(litem, b)
			if brk {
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
		litem = litem.advance(1)
	}
	return litem, nil
}

var global *Block
func parse(litem *ListItem[*Token]) (*Block, error) {
	global = NewBlock()
	global.Types = map[string]*DeclStruct{}
	_, err := parse_block(litem, global)
	if err != nil {
		return nil, err
	}
	return global, nil
}

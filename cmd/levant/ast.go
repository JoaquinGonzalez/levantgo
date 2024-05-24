package main

import "fmt"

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

var precedence map[int]int = map[int]int{
	TOKEN_TYPE_NUMBER:    0,
	TOKEN_TYPE_IDN:       0,
	TOKEN_TYPE_FN:        0,
	TOKEN_TYPE_ARRAY:     0,
	TOKEN_TYPE_ARRAYI:    0,
	TOKEN_TYPE_STRUCTP:   0,
	TOKEN_TYPE_STRINGVAL: 0,
	TOKEN_TYPE_CHARVAL:   0,
	TOKEN_TYPE_RP:        1,
	TOKEN_TYPE_LP:        1,
	TOKEN_TYPE_TIMES:     2,
	TOKEN_TYPE_DIV:       2,
	TOKEN_TYPE_PLUS:      3,
	TOKEN_TYPE_MINUS:     3,
	TOKEN_TYPE_LESS:      4,
	TOKEN_TYPE_LESSEQ:    4,
	TOKEN_TYPE_GREATER:   4,
	TOKEN_TYPE_GREATEREQ: 4,
	TOKEN_TYPE_EQ:        4,
	TOKEN_TYPE_NOTEQ:     4,
	TOKEN_TYPE_AND:       5,
	TOKEN_TYPE_OR:        6,
	TOKEN_TYPE_ASSIGN:    7,
}

type Itr struct {
	op int
	addr1 *AddrVal
	addr2 *AddrVal
}

type Prog struct {
	itrq []*Itr // instruction queue
}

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
	Prog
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

type AstNode struct {
	token  *Token
	left   *AstNode
	right  *AstNode
}

func (root *AstNode) Type() int {
	return STMT_EXPR
}

func NewAstNode(t *Token, l *AstNode, r *AstNode) *AstNode {
	return &AstNode{
		token: t,
		left: l,
		right: r,
	}
}

var currentExpr *AstNode
var lastExpr *AstNode
var lpst = Stack[*AstNode]{}
func ast_expr(root *AstNode, t *Token) {
	if root == nil && currentExpr == nil {
		currentExpr = NewAstNode(t, nil, nil)
		if currentExpr.token.ttype == TOKEN_TYPE_LP {
			lpst.push(currentExpr)
		}
		return
	}
	var rp, tp int
	var ok bool
	if rp, ok = precedence[root.token.ttype]; !ok {
		panic(fmt.Sprintf("Error: token has no precedence: %s", root.token))
	}
	if tp, ok = precedence[t.ttype]; !ok {
		panic(fmt.Sprintf("Error: token has no precedence: %s", t))
	}
	var newNode *AstNode
	if root == currentExpr && !lpst.isEmpty() && lpst.top() != root {
		ast_expr(lpst.top(), t)
		return
	}
	if root.token.ttype == TOKEN_TYPE_LP && root.right == nil {
		if t.ttype == TOKEN_TYPE_RP {
			lpst.pop().right = NewAstNode(t, nil, nil)
			return
		}
		if root.left == nil {
			newNode = NewAstNode(t, nil, nil)
			root.left = newNode
		} else {
			lastExpr = root
			ast_expr(root.left, t)
			return
		}
	} else {
		if tp >= rp {
			if lastExpr != nil {
				newNode = NewAstNode(t, root, nil)
				if lastExpr == lpst.top() {
					lastExpr.left = newNode
					lastExpr = nil
				} else {
					lastExpr.right = newNode
				}
			} else {
				newNode = NewAstNode(t, currentExpr, nil)
				currentExpr = newNode
			}
		} else {
			lastExpr = nil
			if root.left == nil {
				newNode = NewAstNode(t, nil, nil)
				root.left = newNode
			} else {
				if root.right == nil {
					newNode = NewAstNode(t, nil, nil)
					root.right = newNode
				} else {
					lastExpr = root
					ast_expr(root.right, t)
					return
				}
			}
		}
	}
	if newNode.token.ttype == TOKEN_TYPE_LP {
		lpst.push(newNode)
	}
}

func (root *AstNode) print(depth int) {
	for i := 0; i < depth; i++ {
		fmt.Printf("---")
	}
	fmt.Println(root.token)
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

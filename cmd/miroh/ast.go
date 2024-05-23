package main

import "fmt"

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

package main

type ListVal interface {
	~*Token | ~*AstNode | ~*Stmt
}

type ListItem[T ListVal] struct {
	val T
	next *ListItem[T]
}

type List[T ListVal] struct {
	root *ListItem[T]
}

func NewList[T ListVal]() *List[T] {
	return &List[T]{
		root: nil,
	}
}

func (list *List[T]) append(val T) {
	item := ListItem[T]{val, nil}
	if list.root == nil {
		list.root = &item
	} else {
		last := list.root
		for last != nil {
			if last.next == nil {
				break
			}
			last = last.next
		}
		last.next = &item
	}
}

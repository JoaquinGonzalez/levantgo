package main

type ListVal interface {
	~*Token | ~*AstNode | ~*Stmt
}

type ListItem[T ListVal] struct {
	val T
	next *ListItem[T]
}

func (l *ListItem[T]) advance(n int) *ListItem[T] {
	tmp := l
	for i := 0; i < n; i++ {
		if tmp.next == nil {
			return nil
		}
		tmp = tmp.next
	}
	return tmp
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

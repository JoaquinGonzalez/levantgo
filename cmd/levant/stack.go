package main

type StackVal interface {
	~*AstNode | ~*Block
}

type Stack[T StackVal] struct {
	items []T
}

func getZero[T StackVal]() T {
	var r T
	return r
}

func (st *Stack[T]) push(val T) {
	if val != getZero[T]() {
		st.items = append(st.items, val)
	}
}

func (st *Stack[T]) pop() T {
	length := len(st.items)
	if length > 0 {
		rt := st.items[length-1]
		st.items = st.items[:(length-1)]
		return rt
	}
	return getZero[T]()
}

func (st *Stack[T]) top() T {
	length := len(st.items)
	if length > 0 {
		return st.items[length - 1]
	}
	return getZero[T]()
}

func (st *Stack[T]) isEmpty() bool {
	return len(st.items) == 0
}

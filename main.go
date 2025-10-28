package main

import "fmt"

type Stack struct {
	values []int
}

func (st *Stack) Push(x int) {
	st.values = append(st.values, x)
}

func (st *Stack) IsEmpty() bool {
	return len(st.values) == 0
}

func (st *Stack) Pop() (int, bool) {
	if st.IsEmpty() {
		return 0, false
	}
	index := len(st.values) - 1
	last := st.values[index]
	st.values = st.values[:index]
	return last, true
}

func (st *Stack) Size() int {
	return len(st.values)
}

func (st *Stack) Clear() {
	st.values = nil
}

func main() {
	var test Stack
	for i := 0; i < 10; i++ {
		test.Push(i)
	}
	fmt.Println(test.Pop())
	fmt.Println(test.Pop())
	fmt.Println(test)
	fmt.Println("Стек пустой:", test.IsEmpty())
	fmt.Println("Размер стека =", test.Size())
	test.Clear()
	fmt.Println(test)
	fmt.Println("Стек пустой:", test.IsEmpty())
}

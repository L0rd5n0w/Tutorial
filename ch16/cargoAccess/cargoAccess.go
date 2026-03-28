package main

import (
	"fmt"
	"reflect"
	"test/ch16/cargo"
	"unsafe"
)

func SetBunsafe(huf *cargo.HasUnexportedField) {
	sf, _ := reflect.TypeOf(huf).Elem().FieldByName("b")
	offset := sf.Offset
	start := unsafe.Pointer(huf)
	pos := unsafe.Add(start, offset)
	b := (*bool)(pos)
	fmt.Println(*b)
	*b = true
}

func main() {
	SetBunsafe(&cargo.HasUnexportedField{})
}
package main

import (
	"fmt"
	//"reflect"
	"unsafe"
)

func main() {

	/*type BoolInt struct {
		b bool
		i int64
	}

	type IntBool struct {
		i int64
		b bool
	}

	fmt.Println(unsafe.Sizeof(BoolInt{}), unsafe.Offsetof(BoolInt{}.b), unsafe.Offsetof(BoolInt{}.i))
	fmt.Println(unsafe.Sizeof(IntBool{}), unsafe.Offsetof(IntBool{}.i), unsafe.Offsetof(IntBool{}.b))*/

	type Data struct {
		Value uint32 // 4 bytes
		Label [10]byte // 10 bytes
		Active bool // 1 byte
		// Go pads this with 1 byte to make it align
	}
	const dataSize = unsafe.Sizeof(Data{})
	fmt.Println(dataSize, unsafe.Offsetof(Data{}.Active))

}

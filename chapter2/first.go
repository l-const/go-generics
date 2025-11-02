package main

import (
	"fmt"
	"reflect"
)

func Stringify[T fmt.Stringer](s T) string {
	fmt.Println(reflect.TypeOf(s), reflect.ValueOf(s))
	return s.String()
}

type MyString struct {
	value string
}

func (ms MyString) String() string {
	return ms.value + " (custom string)"
}

func main() {
	var x MyString = MyString{"Hello, World!"}
	fmt.Println(Stringify(x))
	fmt.Println(Stringify[MyString](MyString{"dsdsds"})) // This will cause a compile-time error
	fmt.Println(x.value)
}

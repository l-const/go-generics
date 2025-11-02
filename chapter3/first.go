package main

import (
	"fmt"
)

type OnlyInt interface {
	int
}

type Un interface {
	string
	int
}

type Pointish interface {
	~struct{ X, Y int }
}

type Point struct {
	X, Y int
}

func main() {
	var y = 42
	fmt.Printf("Type constraints used only in type parameters: %d * 2 = %d \n", y,
		Double(y))
	// Invalid("test") // This will cause a compile-time error
	point := Point{X: 3, Y: 4}
	isPoint(point)
}

func Double[T OnlyInt](val T) T {
	return val * 2
}

func Invalid[T Un](val T) T {
	return val
}

func isPoint[T Pointish](p T) {
	fmt.Println("like a point:", p)
}

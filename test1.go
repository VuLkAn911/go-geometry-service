package main

import (
	"fmt"
	"math"
)

type shape interface {
	Area() float64
	getName() string
}

type square struct {
	Side float64
	Name string
}

type circle struct {
	Radius float64
	Name   string
}

type triangle struct {
	Base   float64
	Height float64
	Name   string
}

func (i square) getName() string {
	return i.Name
}

func (i circle) getName() string {
	return i.Name
}

func (i triangle) getName() string {
	return i.Name
}
func (i square) Area() float64 {
	return i.Side * i.Side
}

func (i circle) Area() float64 {
	return math.Pi * math.Pow(i.Radius, 2)
}

func (i triangle) Area() float64 {
	return i.Base * i.Height / 2
}
func main() {
	s := square{Side: 10.0, Name: "Квадрат"}
	c := circle{Radius: 10.0, Name: "Круг"}
	t := triangle{Base: 10.0, Height: 10.0, Name: "Треугольник"}

	shapes := []shape{s, c, t}

	for _, shape := range shapes {
		fmt.Printf("Площадь %s: %.2f\n", shape.getName(), shape.Area())
	}

}




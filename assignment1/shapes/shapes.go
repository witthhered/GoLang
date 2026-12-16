package shapes

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Height * r.Width
}
func (r Rectangle) Perimeter() float64 {
	return 2*r.Width + 2*r.Height
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * c.Radius * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Perimeter() float64 {
	return s.Side * 4
}
func (s Square) Area() float64 {
	return s.Side * s.Side
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}
func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	return math.Sqrt(p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC))
}

func Runshapes() {
	rectangle := Rectangle{Width: 20, Height: 19}
	circle := Circle{Radius: 5}
	square := Square{Side: 12}
	triangle := Triangle{SideA: 3, SideB: 4, SideC: 5}
	var shapes []Shape
	shapes = append(shapes, rectangle, circle, square, triangle)

	for _, shape := range shapes {

		var kind string
		switch shape.(type) {
		case Rectangle:
			kind = "Rectangle"
		case Circle:
			kind = "Circle"
		case Square:
			kind = "Square"
		case Triangle:
			kind = "Triangle"
		}
		fmt.Printf("%s %.2f %.2f\n", kind, shape.Area(), shape.Perimeter())
	}
}

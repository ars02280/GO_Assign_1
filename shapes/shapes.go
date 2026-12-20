// Store at least one of each shape in a []Shape and print every shape's type, area and perimeter
// in a loop, with 2 decimals.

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
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Triangle struct {
	Side1 float64
	Side2 float64
	Side3 float64
}

func (t Triangle) Area() float64 {
	s := (t.Side1 + t.Side2 + t.Side3) / 2
	return math.Sqrt(s * (s - t.Side1) * (s - t.Side2) * (s - t.Side3))
}

func (t Triangle) Perimeter() float64 {
	return t.Side1 + t.Side2 + t.Side3
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

func Run() {
	shapes := []Shape{
		Rectangle{Width: 5, Height: 10},
		Circle{Radius: 5},
		Triangle{Side1: 3, Side2: 4, Side3: 5},
		Square{Side: 5},
	}

	for _, shape := range shapes {
		switch s := shape.(type) {
		case Rectangle:
			fmt.Printf("Rectangle: Area = %.2f, Perimeter = %.2f\n", s.Area(), s.Perimeter())
		case Circle:
			fmt.Printf("Circle: Area = %.2f, Perimeter = %.2f\n", s.Area(), s.Perimeter())
		case Triangle:
			fmt.Printf("Triangle: Area = %.2f, Perimeter = %.2f\n", s.Area(), s.Perimeter())
		case Square:
			fmt.Printf("Square: Area = %.2f, Perimeter = %.2f\n", s.Area(), s.Perimeter())
		}
	}
}

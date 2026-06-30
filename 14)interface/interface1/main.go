package main

import (
    "fmt"
    "math"
)

type Shape interface {
    Area() float64
    Perimeter() float64
}


type Circle struct {
    Radius float64
}

type Rectangle struct {
    Width, Height float64
}


// Circle implements Shape
func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

// Rectangle implements Shape
func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }



// Accepts any Shape
func PrintShapeInfo(s Shape) {
    fmt.Printf("Type       : %T\n", s)
    fmt.Printf("Area       : %.2f\n", s.Area())
    fmt.Printf("Perimeter  : %.2f\n", s.Perimeter())
    fmt.Println("-------------------")
}

func main() {
    shapes := []Shape{
        Circle{Radius: 5},
        Rectangle{Width: 4, Height: 6},
    }

    for _, s := range shapes {
        PrintShapeInfo(s)
    }
}
package shapes

import "math"

// TODO: define the Shape interface.
type Shape interface {
	Area() float64
}

type Rect struct {
	W, H float64
}

func (r Rect) Area() float64 {
	return r.W * r.H
}

type Circle struct {
	R float64
}

func (c Circle) Area() float64 {
	return math.Pi * (c.R * c.R)
}

// TODO: Area methods for Rect and Circle.
func TotalArea(s ...Shape) float64 {
	ta := 0.0
	for _, shape := range s {
		ta += shape.Area()
	}
	return ta
}

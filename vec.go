package main

import (
	"math"
)

type Vec struct {
	X, Y, Z float32
}

func (v Vec) Components() [3]float32 {
	return [3]float32{v.X, v.Y, v.Z}
}

func (v Vec) Component(axis int) float32 {
	return v.Components()[axis]
}

func (v Vec) Sub(u Vec) Vec {
	return Vec{
		X: v.X - u.X,
		Y: v.Y - u.Y,
		Z: v.Z - u.Z,
	}
}

func (v Vec) Add(other Vec) Vec {
	return Vec{
		X: v.X + other.X,
		Y: v.Y + other.Y,
		Z: v.Z + other.Z,
	}
}

func (v Vec) Scale(f float32) Vec {
	return Vec{
		X: v.X * f,
		Y: v.Y * f,
		Z: v.Z * f,
	}
}

func (v Vec) Normalized() Vec {
	norm := float32(math.Sqrt(float64(v.Dot(v))))
	return v.Scale(1 / norm)
}

func (v Vec) Dot(u Vec) float32 {
	return v.X*u.X + v.Y*u.Y + v.Z*u.Z
}

func (v Vec) Cross(u Vec) Vec {
	return Vec{
		X: v.Y*u.Z - v.Z*u.Y,
		Y: v.Z*u.X - v.X*u.Z,
		Z: v.X*u.Y - v.Y*u.X,
	}
}

func (v Vec) Rotate(zAngle, yAngle float32) Vec {
	cz := float32(math.Cos(float64(zAngle)))
	sz := float32(math.Sin(float64(zAngle)))

	x1 := v.X*cz - v.Y*sz
	y1 := v.X*sz + v.Y*cz
	z1 := v.Z

	cy := float32(math.Cos(float64(yAngle)))
	sy := float32(math.Sin(float64(yAngle)))

	x2 := x1*cy + z1*sy
	y2 := y1
	z2 := -x1*sy + z1*cy

	return Vec{X: x2, Y: y2, Z: z2}
}

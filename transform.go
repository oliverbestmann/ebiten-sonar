package main

type Transform struct {
	Translation Vec
	Rotation    Vec
}

func (t Transform) RotationMat() Mat {
	rx := RotateX(t.Rotation.X)
	ry := RotateY(t.Rotation.Y)
	rz := RotateZ(t.Rotation.Z)

	return rz.Multiply(ry).Multiply(rx)
}

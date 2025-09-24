package main

type AABB struct {
	Min, Max Vec
}

func AABBForTriangle(tri *Triangle) AABB {
	minX := min(tri.A.X, tri.B.X, tri.C.X)
	maxX := max(tri.A.X, tri.B.X, tri.C.X)

	minY := min(tri.A.Y, tri.B.Y, tri.C.Y)
	maxY := max(tri.A.Y, tri.B.Y, tri.C.Y)

	minZ := min(tri.A.Z, tri.B.Z, tri.C.Z)
	maxZ := max(tri.A.Z, tri.B.Z, tri.C.Z)

	return AABB{
		Min: Vec{X: minX, Y: minY, Z: minZ},
		Max: Vec{X: maxX, Y: maxY, Z: maxZ},
	}
}

func AABBForTriangles(tris []Triangle) AABB {
	if len(tris) == 0 {
		return AABB{}
	}

	res := AABBForTriangle(&tris[0])

	for idx := 1; idx < len(tris); idx++ {
		bbox := AABBForTriangle(&tris[idx])
		res.Extend(&bbox)
	}

	return res
}

func (a *AABB) Extend(other *AABB) {
	a.Min.X = min(a.Min.X, other.Min.X)
	a.Min.Y = min(a.Min.Y, other.Min.Y)
	a.Min.Z = min(a.Min.Z, other.Min.Z)

	a.Max.X = max(a.Max.X, other.Max.X)
	a.Max.Y = max(a.Max.Y, other.Max.Y)
	a.Max.Z = max(a.Max.Z, other.Max.Z)
}

func IntersectAABB(ray *Ray, bb *AABB) bool {
	tx1 := (bb.Min.X - ray.Origin.X) / (ray.Direction.X)
	tx2 := (bb.Max.X - ray.Origin.X) / (ray.Direction.X)
	tmin := min(tx1, tx2)
	tmax := max(tx1, tx2)

	ty1 := (bb.Min.Y - ray.Origin.Y) / (ray.Direction.Y)
	ty2 := (bb.Max.Y - ray.Origin.Y) / (ray.Direction.Y)
	tmin = max(tmin, min(ty1, ty2))
	tmax = min(tmax, max(ty1, ty2))

	tz1 := (bb.Min.Z - ray.Origin.Z) / (ray.Direction.Z)
	tz2 := (bb.Max.Z - ray.Origin.Z) / (ray.Direction.Z)

	tmin = max(tmin, min(tz1, tz2))
	tmax = min(tmax, max(tz1, tz2))

	return tmax >= tmin && tmax > 0
}

package main

import "math"

type Ray struct {
	Origin    Vec
	Direction Vec
}

func IntersectScene(ray *Ray, scene Scene) Hit {
	result := NoHit

	for idx := range scene.Meshes {
		mesh := &scene.Meshes[idx]
		result.Update(IntersectBVH(ray, &mesh.BVH))
	}

	// for _, mesh := range scene.Meshes {
	// 	for idx := range mesh.Triangles {
	// 		tri := &mesh.Triangles[idx]
	// 		result.Update(IntersectTriangle(ray, tri))
	// 	}
	// }

	return result
}

func IntersectTriangle(r *Ray, tri *Triangle) Hit {
	e1 := tri.B.Sub(tri.A)
	e2 := tri.C.Sub(tri.A)

	p := r.Direction.Cross(e2)
	det := e1.Dot(p)

	const EPSILON = 1e-6
	if det > -EPSILON && det < EPSILON {
		return NoHit
	}

	invDet := 1.0 / det

	t := r.Origin.Sub(tri.A)
	u := t.Dot(p) * invDet
	if u < 0 || u > 1 {
		return NoHit
	}

	q := t.Cross(e1)
	v := r.Direction.Dot(q) * invDet
	if v < 0 || u+v > 1 {
		return NoHit
	}

	dist := e2.Dot(q) * invDet
	if dist <= 0 {
		return NoHit
	}

	return Hit{Distance: dist, Normal: tri.Normal()}
}

func IntersectBVH(r *Ray, bvh *BVH) Hit {
	return intersectBVHNode(r, &bvh.root)
}

func intersectBVHNode(r *Ray, node *bvhNode) Hit {
	if !IntersectAABB(r, &node.BBox) {
		// ray misses this node
		return NoHit
	}

	result := NoHit

	for idx := range node.Children {
		result.Update(intersectBVHNode(r, &node.Children[idx]))
	}

	for idx := range node.Triangles {
		result.Update(IntersectTriangle(r, &node.Triangles[idx]))
	}

	return result
}

type Hit struct {
	Distance float32
	Normal   Vec
}

func (h *Hit) Valid() bool {
	return h.Distance < float32(math.Inf(1))
}

func (h *Hit) Update(other Hit) {
	if other.Distance < h.Distance {
		*h = other
	}
}

var NoHit = Hit{Distance: float32(math.Inf(1))}

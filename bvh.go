package main

type BVH struct {
	root bvhNode
}

func BuildBVH(triangles []Triangle) BVH {
	node := buildNode(triangles)
	node.Split()
	return BVH{root: node}
}

type bvhNode struct {
	BBox      AABB
	Children  []bvhNode
	Triangles []Triangle
}

func buildNode(tris []Triangle) bvhNode {
	node := bvhNode{
		BBox:      AABBForTriangles(tris),
		Triangles: tris,
	}

	node.Split()

	return node
}

func (n *bvhNode) CountChildren() int {
	var sum int
	for idx := range n.Children {
		sum += n.Children[idx].CountChildren()
	}

	return sum
}

func (n *bvhNode) Split() {
	if len(n.Triangles) < 4 {
		return
	}

	axis := largestAxis(n.BBox.Max.Sub(n.BBox.Min))

	// split at mid point of axis
	splitAt := (n.BBox.Min.Component(axis) + n.BBox.Max.Component(axis)) * 0.5

	var i int
	j := len(n.Triangles) - 1

	for i <= j {
		tri := &n.Triangles[i]
		center := tri.A.Add(tri.B).Add(tri.C).Scale(1 / 3.0)

		if center.Component(axis) < splitAt {
			i += 1
		} else {
			n.Triangles[i], n.Triangles[j] = n.Triangles[j], n.Triangles[i]
			j -= 1
		}
	}

	if lhs := n.Triangles[:i]; len(lhs) > 0 {
		if len(lhs) == len(n.Triangles) {
			return
		}

		n.Children = append(n.Children, buildNode(lhs))
	}

	if rhs := n.Triangles[i:]; len(rhs) > 0 {
		if len(rhs) == len(n.Triangles) {
			return
		}

		n.Children = append(n.Children, buildNode(rhs))
	}

	n.Triangles = nil
}

func largestAxis(v Vec) int {
	var axis int
	if v.Y > v.X {
		axis = 1
	}

	if v.Z > v.Component(axis) {
		axis = 2
	}

	return axis
}

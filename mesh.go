package main

import (
	"errors"
	"strconv"
	"strings"
)

type Triangle struct {
	A, B, C Vec
}

func (t Triangle) Normal() Vec {
	u := t.A.Sub(t.B)
	v := t.C.Sub(t.B)
	return u.Cross(v).Normalized()
}

type Mesh struct {
	Name      string
	Triangles []Triangle
	BVH       BVH
}

func LoadMeshes(obj string) ([]Mesh, error) {
	var vertices []Vec

	var mesh Mesh
	var meshes []Mesh

	finalize := func() {
		if len(mesh.Triangles) == 0 {
			return
		}

		mesh.BVH = BuildBVH(mesh.Triangles)
		meshes = append(meshes, mesh)
	}

	for line := range strings.Lines(obj) {
		if strings.HasPrefix(line, "o ") {
			finalize()
			mesh = Mesh{}
		}

		if strings.HasPrefix(line, "v ") {
			fields := strings.Fields(line[2:])
			if len(fields) != 3 {
				return nil, errors.New("expected three coordinates in vertex")
			}

			x, errX := strconv.ParseFloat(fields[0], 64)
			y, errY := strconv.ParseFloat(fields[1], 64)
			z, errZ := strconv.ParseFloat(fields[2], 64)

			if errX != nil || errY != nil || errZ != nil {
				return nil, errors.Join(errX, errY, errZ)
			}

			vertices = append(vertices, Vec{X: float32(x), Y: float32(y), Z: float32(z)})
			continue
		}

		if strings.HasPrefix(line, "f ") {
			fields := strings.Fields(line[2:])
			if len(fields) != 3 {
				return nil, errors.New("expected three coordinates in vertex")
			}

			a, errA := strconv.Atoi(fields[0])
			b, errB := strconv.Atoi(fields[1])
			c, errC := strconv.Atoi(fields[2])

			if errA != nil || errB != nil || errC != nil {
				return nil, errors.Join(errA, errB, errC)
			}

			mesh.Triangles = append(mesh.Triangles, Triangle{
				A: vertices[a-1],
				B: vertices[b-1],
				C: vertices[c-1],
			})

			continue
		}
	}

	finalize()

	return meshes, nil
}

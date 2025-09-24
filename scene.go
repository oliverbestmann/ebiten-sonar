package main

import (
	_ "embed"
	"fmt"
	"log/slog"
)

//go:embed sonar.obj
var sonarObj string

type Scene struct {
	Meshes  []Mesh
	Objects []BVH
}

func LoadScene() (Scene, error) {
	slog.Info("Loading Mesh")
	meshes, err := LoadMeshes(sonarObj)
	if err != nil {
		return Scene{}, fmt.Errorf("load mesh: %w", err)
	}

	scene := Scene{
		Meshes: meshes,
	}

	return scene, nil
}

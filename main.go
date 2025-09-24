package main

import (
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Camera struct {
	Transform Transform
}

type Game struct {
	Scene   Scene
	Camera  Camera
	Sonar   *ebiten.Image
	SonarPx []byte

	Visual   *ebiten.Image
	VisualPx []byte

	X int

	TimeAcc     time.Duration
	PrevTime    time.Time
	SwitchViews bool
	MaxDistance float32
}

func (g *Game) Update() error {
	if g.PrevTime.IsZero() {
		g.PrevTime = time.Now()
	}

	dt := time.Since(g.PrevTime)
	g.TimeAcc += dt
	g.PrevTime = g.PrevTime.Add(dt)

	for g.TimeAcc >= 1*time.Second/60 {
		g.TimeAcc -= 1 * time.Second / 60
		g.subStep(1.0 / 60.0)
	}

	g.subStep(1 / 60.0)

	return nil
}

func (g *Game) subStep(dt float32) {
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		g.Camera.Transform.Rotation.Z -= rad(90) * dt
	}

	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		g.Camera.Transform.Rotation.Z += rad(90) * dt
	}

	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		g.Camera.Transform.Rotation.Y -= rad(45) * dt
	}

	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		g.Camera.Transform.Rotation.Y += rad(45) * dt
	}

	mat := g.Camera.Transform.RotationMat()
	forward := mat.TransformVec(Vec{X: 1})
	right := mat.TransformVec(Vec{Y: 1})

	tr := &g.Camera.Transform.Translation
	const speed = 5
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		*tr = tr.Add(forward.Scale(speed * dt))
	}

	if ebiten.IsKeyPressed(ebiten.KeyS) {
		*tr = tr.Add(forward.Scale(speed * dt * -1))
	}

	if ebiten.IsKeyPressed(ebiten.KeyA) {
		*tr = tr.Add(right.Scale(speed * -dt))
	}

	if ebiten.IsKeyPressed(ebiten.KeyD) {
		*tr = tr.Add(right.Scale(speed * dt))
	}

	if ebiten.IsKeyPressed(ebiten.KeyE) {
		tr.Z += speed * dt
	}

	if ebiten.IsKeyPressed(ebiten.KeyQ) {
		tr.Z -= speed * dt
	}

	if ebiten.IsKeyPressed(ebiten.KeyM) {
		g.MaxDistance += 10 * dt
	}

	if ebiten.IsKeyPressed(ebiten.KeyN) {
		g.MaxDistance = max(5, g.MaxDistance-10*dt)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyV) {
		g.SwitchViews = !g.SwitchViews
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.refreshSonar()

	w := float64(g.Sonar.Bounds().Dx())
	h := float64(g.Sonar.Bounds().Dy())

	main, side := g.Sonar, g.Visual
	if g.SwitchViews {
		main, side = side, main
	}

	dop := &ebiten.DrawImageOptions{}
	dop.GeoM.Scale(1000.0/w, 600/h)
	screen.DrawImage(main, dop)

	*dop = ebiten.DrawImageOptions{}
	dop.GeoM.Scale(1000.0/w/3, 600/h/3)
	dop.GeoM.Translate(1000.0-1000.0/3, 600-600/3)
	screen.DrawImage(side, dop)

	text := "wasd to move, q/e to go up/down, arrows to turn, n/m to zoom, v to switch view"
	ebitenutil.DebugPrintAt(screen, text, 16, 16)

	text = fmt.Sprintf("Max distance %1.2f", g.MaxDistance)
	ebitenutil.DebugPrintAt(screen, text, 16, 32)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 1000, 600
}

func (g *Game) refreshSonar() {
	const sonarWidth = 1000 / 4
	const sonarHeight = 600 / 4

	if g.Sonar == nil {
		g.Sonar = ebiten.NewImage(sonarWidth, sonarHeight)
		g.SonarPx = make([]byte, sonarWidth*sonarHeight*4)

		g.Visual = ebiten.NewImage(sonarWidth, sonarHeight)
		g.VisualPx = make([]byte, sonarWidth*sonarHeight*4)
	}

	clear(g.SonarPx)

	ct := g.Camera.Transform.RotationMat()
	forward := ct.TransformVec(Vec{X: 0.5})
	right := ct.TransformVec(Vec{Y: 1})
	up := ct.TransformVec(Vec{Z: -0.6})

	for range sonarWidth {
		x := g.X % sonarWidth
		g.X += 1

		fy := float32(x)/sonarWidth - 0.5

		for y := 0; y < sonarHeight; y++ {
			fz := float32(y)/sonarHeight - 0.5
			direction := forward.Add(right.Scale(fy)).Add(up.Scale(fz))
			origin := g.Camera.Transform.Translation

			direction.X += (rand.Float32() - 0.5) * 0.005
			direction.Y += (rand.Float32() - 0.5) * 0.005
			direction.Z += (rand.Float32() - 0.5) * 0.005

			ray := Ray{
				Origin:    origin,
				Direction: direction.Normalized(),
			}

			hit := IntersectScene(&ray, g.Scene)

			// use the normal to calculate the volume of the response
			resp := math.Abs(float64(hit.Normal.Dot(ray.Direction)))
			resp = resp * resp
			value := uint8(255 * resp)

			idx := 4 * (sonarWidth*y + x)
			g.VisualPx[idx+3] = 0xff
			g.VisualPx[idx+2] = value
			g.VisualPx[idx+1] = value
			g.VisualPx[idx] = value

			// draw sonar
			var x, y float64
			if hit.Valid() {
				var gm ebiten.GeoM
				gm.Scale(sonarWidth, -sonarHeight)
				gm.Rotate(float64(rad(120) * fy))
				gm.Translate(sonarWidth/2, sonarHeight)
				x, y = gm.Apply(0, float64(hit.Distance/g.MaxDistance))
			}

			if x >= 0 && x < sonarWidth && y >= 0 && y < sonarHeight {
				value := uint8(255 * resp)

				idx := 4 * (sonarWidth*int(y) + int(x))
				g.SonarPx[idx+3] = 0xff
				g.SonarPx[idx+2] = value / 3
				g.SonarPx[idx+1] = value
				g.SonarPx[idx] = value / 3
			}

		}
	}

	g.Sonar.WritePixels(g.SonarPx)
	g.Visual.WritePixels(g.VisualPx)
}
func rad(deg float32) float32 {
	return deg * math.Pi / 180
}
func main() {
	// defer profile.Start(profile.CPUProfile).Stop()

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSize(1000, 600)

	slog.Info("Loading scene")
	scene, err := LoadScene()
	if err != nil {
		panic(err)
	}

	game := &Game{
		Scene:       scene,
		MaxDistance: 32,
		Camera: Camera{
			Transform: Transform{
				Translation: Vec{X: -10, Z: 5},
				Rotation:    Vec{Y: 30 * math.Pi / 180},
			},
		},
	}

	slog.Info("Starting game")
	_ = ebiten.RunGameWithOptions(game, &ebiten.RunGameOptions{
		SingleThread: true,
	})
}

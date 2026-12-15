package main

import (
	"flag"
	"fmt"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type stringSlice []string

func (s *stringSlice) String() string { return fmt.Sprint(*s) }
func (s *stringSlice) Set(v string) error {
	*s = append(*s, v)
	return nil
}

type Slider struct {
	Label    string
	Uniform  string
	Min, Max float32
	Value    float32
	X, Y     float32
	W, H     float32
	dragging bool
}

func (s *Slider) Update(cx, cy int, pressed, justPressed bool) bool {
	fx, fy := float32(cx), float32(cy)
	inBounds := fx >= s.X-6 && fx <= s.X+s.W+6 && fy >= s.Y-8 && fy <= s.Y+s.H+8

	if justPressed && inBounds {
		s.dragging = true
	}
	if !pressed {
		s.dragging = false
	}
	if s.dragging {
		t := clamp01((fx - s.X) / s.W)
		s.Value = s.Min + t*(s.Max-s.Min)
		return true
	}
	return inBounds
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (s *Slider) Draw(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, s.X, s.Y, s.W, s.H, color.RGBA{30, 36, 48, 210}, false)
	t := (s.Value - s.Min) / (s.Max - s.Min)
	vector.DrawFilledRect(screen, s.X, s.Y, s.W*t, s.H, color.RGBA{70, 190, 240, 240}, false)
	knobX := s.X + s.W*t
	vector.DrawFilledCircle(screen, knobX, s.Y+s.H*0.5, 7, color.RGBA{255, 255, 255, 255}, true)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%s: %.3f", s.Label, s.Value), int(s.X), int(s.Y)-16)
}

type ShaderPass struct {
	path      string
	lastMod   time.Time
	shader    *ebiten.Shader
	lastError string
}

type Runner struct {
	passes     []*ShaderPass
	buffers    [2]*ebiten.Image // Ping-pong intermediate buffers for chaining passes
	baseImages [4]*ebiten.Image
	sliders    []*Slider
	hideUI     bool
	start      time.Time
	lastMouseX float32
	lastMouseY float32
}

func createDefaultTextures(w, h int) (*ebiten.Image, *ebiten.Image) {
	diffuse := ebiten.NewImage(w, h)
	normal := ebiten.NewImage(w, h)
	diffPix := make([]byte, w*h*4)
	normPix := make([]byte, w*h*4)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := (y*w + x) * 4
			u := float64(x)/float64(w)*2.0 - 1.0
			v := float64(y)/float64(h)*2.0 - 1.0
			checker := ((x/40)+(y/40))%2 == 0
			r, g, b := uint8(45), uint8(65), uint8(110)
			if checker {
				r, g, b = 220, 170, 95
			}
			diffPix[idx], diffPix[idx+1], diffPix[idx+2], diffPix[idx+3] = r, g, b, 255
			nx := math.Sin(u*math.Pi*3.0) * 0.55
			ny := math.Sin(v*math.Pi*3.0) * 0.55
			nz := math.Sqrt(math.Max(0.01, 1.0-nx*nx-ny*ny))
			normPix[idx] = uint8((nx*0.5 + 0.5) * 255)
			normPix[idx+1] = uint8((ny*0.5 + 0.5) * 255)
			normPix[idx+2] = uint8((nz*0.5 + 0.5) * 255)
			normPix[idx+3] = 255
		}
	}
	diffuse.WritePixels(diffPix)
	normal.WritePixels(normPix)
	return diffuse, normal
}

func (r *Runner) reloadChangedPasses() {
	for _, p := range r.passes {
		info, err := os.Stat(p.path)
		if err != nil {
			p.lastError = err.Error()
			continue
		}
		if !info.ModTime().After(p.lastMod) && p.shader != nil {
			continue
		}
		p.lastMod = info.ModTime()

		src, err := os.ReadFile(p.path)
		if err != nil {
			p.lastError = err.Error()
			continue
		}
		s, err := ebiten.NewShader(src)
		if err != nil {
			p.lastError = fmt.Sprintf("[%s] %v", p.path, err)
			fmt.Println("Compile error:", p.lastError)
			continue
		}
		if p.shader != nil {
			p.shader.Deallocate()
		}
		p.shader = s
		p.lastError = ""
		fmt.Println("Reloaded pass:", p.path)
	}
}

func (r *Runner) ensureBuffers(w, h int) {
	if len(r.passes) <= 1 {
		return
	}
	if r.buffers[0] == nil || r.buffers[0].Bounds().Dx() != w || r.buffers[0].Bounds().Dy() != h {
		for i := range r.buffers {
			if r.buffers[i] != nil {
				r.buffers[i].Deallocate()
			}
			r.buffers[i] = ebiten.NewImage(w, h)
		}
	}
}

func (r *Runner) Update() error {
	r.reloadChangedPasses()

	if inpututil.IsKeyJustPressed(ebiten.KeyH) {
		r.hideUI = !r.hideUI
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		for _, sl := range r.sliders {
			switch sl.Uniform {
			case "BaseIOR":
				sl.Value = 1.45
			case "Dispersion":
				sl.Value = 0.22
			case "BlendK":
				sl.Value = 0.42
			}
		}
	}

	cx, cy := ebiten.CursorPosition()
	pressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	justPressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	interactingWithUI := false
	if !r.hideUI {
		for _, sl := range r.sliders {
			if sl.Update(cx, cy, pressed, justPressed) {
				interactingWithUI = true
			}
		}
	}
	if !interactingWithUI {
		r.lastMouseX = float32(cx)
		r.lastMouseY = float32(cy)
	}
	return nil
}

func (r *Runner) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{15, 18, 26, 255})
	w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return
	}
	r.ensureBuffers(w, h)

	uniforms := map[string]any{
		"Time":  float32(time.Since(r.start).Seconds()),
		"Mouse": []float32{r.lastMouseX, r.lastMouseY},
	}
	for _, sl := range r.sliders {
		uniforms[sl.Uniform] = sl.Value
	}

	var prevOutput *ebiten.Image

	for i, pass := range r.passes {
		if pass.shader == nil {
			continue
		}

		isLast := i == len(r.passes)-1
		var target *ebiten.Image
		if isLast {
			target = screen
		} else {
			target = r.buffers[i%2]
		}

		imgs := r.baseImages
		if i > 0 && prevOutput != nil {
			imgs[0] = prevOutput
		}

		opts := &ebiten.DrawRectShaderOptions{
			Images:   imgs,
			Uniforms: uniforms,
		}
		target.DrawRectShader(w, h, pass.shader, opts)
		prevOutput = target
	}

	if !r.hideUI {
		vector.DrawFilledRect(screen, 10, 10, 225, 165, color.RGBA{10, 12, 18, 175}, false)
		for _, sl := range r.sliders {
			sl.Draw(screen)
		}
		ebitenutil.DebugPrintAt(screen, "[H] Hide UI   [R] Reset Sliders", 20, 152)
	}

	errY := 16
	for _, pass := range r.passes {
		if pass.lastError != "" {
			ebitenutil.DebugPrintAt(screen, "ERROR: "+pass.lastError, 250, errY)
			errY += 36
		}
	}
}

func (r *Runner) Layout(w, h int) (int, int) { return w, h }

func main() {
	var imgPaths stringSlice
	flag.Var(&imgPaths, "i", "input image path for Pass 0 (up to 4)")
	flag.Parse()

	if flag.NArg() < 1 {
		log.Fatal("usage: go run ./cmd/runner [-i img.png] <pass1.kage> [pass2.kage ...]")
	}

	var imgs [4]*ebiten.Image
	if len(imgPaths) == 0 {
		imgs[0], imgs[1] = createDefaultTextures(900, 650)
	} else {
		for i := 0; i < len(imgPaths) && i < 4; i++ {
			img, _, err := ebitenutil.NewImageFromFile(imgPaths[i])
			if err != nil {
				log.Fatalf("failed to load %s: %v", imgPaths[i], err)
			}
			imgs[i] = img
		}
	}

	var passes []*ShaderPass
	for _, shaderPath := range flag.Args() {
		passes = append(passes, &ShaderPass{path: shaderPath})
	}

	sliders := []*Slider{
		{Label: "Base IOR", Uniform: "BaseIOR", Min: 1.00, Max: 2.40, Value: 1.45, X: 22, Y: 36, W: 195, H: 6},
		{Label: "Prism Spread", Uniform: "Dispersion", Min: 0.00, Max: 0.60, Value: 0.22, X: 22, Y: 78, W: 195, H: 6},
		{Label: "Liquid Blend", Uniform: "BlendK", Min: 0.01, Max: 0.85, Value: 0.42, X: 22, Y: 120, W: 195, H: 6},
	}

	ebiten.SetWindowSize(900, 650)
	ebiten.SetWindowTitle("Kage Multi-Pass Chain Runner")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(&Runner{
		passes:     passes,
		baseImages: imgs,
		sliders:    sliders,
		start:      time.Now(),
		lastMouseX: 450,
		lastMouseY: 280,
	}); err != nil {
		log.Fatal(err)
	}
}
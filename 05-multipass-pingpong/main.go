package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Preset struct {
	name string
	feed float32
	kill float32
}

var presets = []Preset{
	{"Mitosis (Dividing Cells)", 0.0367, 0.0649},
	{"Coral Growth", 0.0545, 0.0620},
	{"Fingerprint Maze", 0.0290, 0.0570},
	{"Pulsing Solitons", 0.0250, 0.0600},
}

type ReactionSim struct {
	simShader    *ebiten.Shader
	renderShader *ebiten.Shader
	bufA, bufB   *ebiten.Image
	lastModSim   time.Time
	lastModRen   time.Time
	lastError    string
	presetIdx    int
	needsReset   bool
}

func (g *ReactionSim) reloadShaders() {
	load := func(path string, prev *ebiten.Shader, lastMod *time.Time) *ebiten.Shader {
		info, err := os.Stat(path)
		if err != nil {
			g.lastError = err.Error()
			return prev
		}
		if !info.ModTime().After(*lastMod) && prev != nil {
			return prev
		}
		*lastMod = info.ModTime()
		src, err := os.ReadFile(path)
		if err != nil {
			g.lastError = err.Error()
			return prev
		}
		s, err := ebiten.NewShader(src)
		if err != nil {
			g.lastError = err.Error()
			fmt.Println("Shader error:", err)
			return prev
		}
		if prev != nil {
			prev.Deallocate()
		}
		g.lastError = ""
		fmt.Println("Reloaded:", path)
		return s
	}

	g.simShader = load("05-multipass-pingpong/sim_reaction.kage", g.simShader, &g.lastModSim)
	g.renderShader = load("05-multipass-pingpong/render_palette.kage", g.renderShader, &g.lastModRen)
}

func (g *ReactionSim) ensureBuffers(w, h int) {
	if g.bufA == nil || g.bufA.Bounds().Dx() != w || g.bufA.Bounds().Dy() != h {
		if g.bufA != nil {
			g.bufA.Deallocate()
			g.bufB.Deallocate()
		}
		g.bufA = ebiten.NewImage(w, h)
		g.bufB = ebiten.NewImage(w, h)
		g.needsReset = true
	}
}

func (g *ReactionSim) Update() error {
	g.reloadShaders()

	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.needsReset = true
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.presetIdx = (g.presetIdx + 1) % len(presets)
		g.needsReset = true
	}
	return nil
}

func (g *ReactionSim) Draw(screen *ebiten.Image) {
	w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
	if w <= 0 || h <= 0 || g.simShader == nil || g.renderShader == nil {
		return
	}
	g.ensureBuffers(w, h)

	cx, cy := ebiten.CursorPosition()
	pressed := float32(0.0)
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		pressed = 1.0
	}

	resetFlag := float32(0.0)
	if g.needsReset {
		resetFlag = 1.0
		g.needsReset = false
	}

	p := presets[g.presetIdx]

	// Run 8 PDE solver sub-steps per frame for fast, organic pattern growth
	for step := 0; step < 8; step++ {
		simOpts := &ebiten.DrawRectShaderOptions{}
		simOpts.Images[0] = g.bufA
		simOpts.Uniforms = map[string]any{
			"Cursor":  []float32{float32(cx), float32(cy)},
			"Pressed": pressed,
			"Reset":   resetFlag,
			"Feed":    p.feed,
			"Kill":    p.kill,
		}
		g.bufB.DrawRectShader(w, h, g.simShader, simOpts)

		// Swap ping-pong buffers after every single step!
		g.bufA, g.bufB = g.bufB, g.bufA
		resetFlag = 0.0
	}

	// Render the final chemical state to the visible screen
	renderOpts := &ebiten.DrawRectShaderOptions{}
	renderOpts.Images[0] = g.bufA
	screen.DrawRectShader(w, h, g.renderShader, renderOpts)

	hud := fmt.Sprintf("Preset [SPACE]: %s (F=%.4f, K=%.4f) | Click/Drag to seed | [R] Reset", p.name, p.feed, p.kill)
	ebitenutil.DebugPrint(screen, hud)

	if g.lastError != "" {
		ebitenutil.DebugPrintAt(screen, "ERROR:\n"+g.lastError, 10, 28)
	}
}

func (g *ReactionSim) Layout(outsideWidth, outsideHeight int) (int, int) {
	// Running the simulation at 1/2 resolution keeps 8 sub-steps silky smooth at 60 FPS
	return outsideWidth / 2, outsideHeight / 2
}

func main() {
	ebiten.SetWindowSize(900, 650)
	ebiten.SetWindowTitle("Week 5: Gray-Scott Reaction-Diffusion")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(&ReactionSim{needsReset: true}); err != nil {
		log.Fatal(err)
	}
}
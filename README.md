# Kage Mastery — Generative Art Tutorial in Go

> A 6-week, 31-shader curriculum for learning GPU creative coding with **Ebitengine's Kage shading language**. Runs natively in Go — no C/C++, no WebAssembly, no browser required.

## Why This Exists

Most generative art tutorials target Shadertoy (GLSL), Processing (Java), or TouchDesigner (visual nodes). **Kage Mastery** brings the same power to **pure Go** — leveraging:

- **Ebitengine's Kage**: Go-syntax shaders that compile to Metal/Vulkan/DirectX/WebGL
- **Zero CGO**: Pure Go, cross-compiles everywhere
- **Hot reload**: Edit `.kage` files, see changes instantly
- **Composable pipelines**: Chain shaders like Unix pipes
- **Live sliders**: Tweak parameters without recompiling

## Quick Start

```bash
# Clone & enter
git clone https://github.com/mkohlhaas/Go-Kage-Tutorial
cd Go-Kage-Tutorial

# Install deps
go mod tidy
```

> **Note**: If you cloned into a different folder name, `cd` into that folder instead.

```bash
# Week 1: UV coordinates & color
go run ./cmd/runner 01-shaping-and-color/01_uv_gradient.kage

# Week 2: SDFs & symmetry
go run ./cmd/runner 02-sdfs-and-symmetry/03_kaleidoscope.kage

# Week 3: Noise & fractals
go run ./cmd/runner 03-noise-and-fractals/03_fractal_tunnel.kage

# Week 4: Image processing (with your photo!)
go run ./cmd/runner -i your_photo.png 04-images-and-atlases/04_kuwahara_paint.kage

# Week 5: Reaction-diffusion (dedicated host)
go run ./05-multipass-pingpong

# Week 6: 3D raymarching
go run ./cmd/runner 06-capstone-project/mandelbox_3d.kage

# 🎨 SHADER CHAINING — the magic:
go run ./cmd/runner 06-capstone-project/raymarch_3d.kage 04-images-and-atlases/04_kuwahara_paint.kage
go run ./cmd/runner 06-capstone-project/soap_bubble.kage 04-images-and-atlases/05_halftone_bayer.kage
go run ./cmd/runner 03-noise-and-fractals/03_fractal_tunnel.kage 04-images-and-atlases/06_crt_bloom.kage
```

## Repository Structure

```
.
├── cmd/runner/main.go          # Multi-pass hot-reload runner with sliders
├── 01-shaping-and-color/       # Week 1: UV, shaping, palettes (3 shaders)
├── 02-sdfs-and-symmetry/       # Week 2: SDFs, metaballs, kaleidoscopes (3)
├── 03-noise-and-fractals/      # Week 3: Noise, fBm, fractals, Voronoi (4)
├── 04-images-and-atlases/      # Week 4: Textures, post-FX (6)
├── 05-multipass-pingpong/      # Week 5: Reaction-diffusion (1 host + 2 shaders)
├── 06-capstone-project/        # Week 6: 3D raymarching (10 shaders)
├── docs/                       # Per-week guides + reference
└── screenshots/                # Gallery images (create this folder for exports)
```

## Controls

| Key | Action |
|-----|--------|
| Mouse drag | Orbit 3D camera / interact with 2D shaders |
| `H` | Hide/show UI panel |
| `R` | Reset sliders to defaults |
| `SPACE` | (Week 5) Cycle reaction-diffusion presets |
| Save `.kage` file | **Hot reload** — instant update! |

## Slider Uniforms (available to all shaders)

| Slider | Uniform | Range | Default |
|--------|---------|-------|---------|
| Base IOR | `BaseIOR` | 1.0–2.4 | 1.45 |
| Prism Spread | `Dispersion` | 0.0–0.6 | 0.22 |
| Liquid Blend | `BlendK` | 0.01–0.85 | 0.42 |

Access in any shader:
```glsl
var BaseIOR float
var Dispersion float
var BlendK float
```

## Curriculum Overview

### Week 1: Shaping & Color
- `01_uv_gradient.kage` — Aspect-corrected UV, mouse spotlight
- `02_shaping_waves.kage` — `smoothstep` curves, animated sine waves
- `03_cosine_palette.kage` — Inigo Quilez cosine color palettes

### Week 2: SDFs & Symmetry
- `01_primitives.kage` — Circle, box, segment SDFs + boolean ops
- `02_metaballs.kage` — Polynomial `smin` blending, rotation
- `03_kaleidoscope.kage` — Polar folding, infinite symmetry

### Week 3: Noise & Fractals
- `01_random_grid.kage` — Hash-based Truchet maze
- `02_fbm_clouds.kage` — Value noise + fBm + domain warping
- `03_fractal_tunnel.kage` — Space-folding Apollonian fractal
- `04_voronoi_cells.kage` — F1/F2 Voronoi with mouse repulsion

### Week 4: Images & Post-Processing
- `01_chromatic_glitch.kage` — RGB channel splitting
- `02_water_ripple.kage` — Radial displacement waves
- `03_normal_spotlight.kage` — Diffuse + specular from normal map
- `04_kuwahara_paint.kage` — Edge-preserving oil paint filter
- `05_halftone_bayer.kage` — 1-bit Bayer + CMYK comic halftone
- `06_crt_bloom.kage` — Barrel distortion + phosphor bloom + scanlines

### Week 5: Multi-Pass Simulation
- Dedicated host (`05-multipass-pingpong/main.go`) runs **8 PDE sub-steps/frame**
- `sim_reaction.kage` — Gray-Scott reaction-diffusion (4 presets)
- `render_palette.kage` — Fake 3D lighting from chemical gradients

### Week 6: 3D Raymarching Capstones
| Shader | Technique |
|--------|-----------|
| `raymarch_3d.kage` | Base: torus, sphere, floor, pillars, shadows, AO |
| `raymarch_reflections.kage` | 3-bounce reflections with Fresnel |
| `raymarch_glass.kage` | Snell's law refraction + Beer's law absorption |
| `raymarch_dispersion.kage` | 3-channel (RGB) prism dispersion |
| `raymarch_6band_prism.kage` | 6-band spectral dispersion (Cauchy IOR) |
| `volumetric_nebula.kage` | 3D fBm volume + Beer-Lambert transmittance |
| `mandelbox_3d.kage` | Box/sphere folding fractal + orbit trap coloring |
| `soap_bubble.kage` | Thin-film interference + Marangoni swirls |
| `moonlit_ocean.kage` | Gerstner waves + subsurface scatter + moon path |
| `water_caustics.kage` | Iterative trigonometric caustic interference |

## Documentation

| Guide | Description |
|-------|-------------|
| [Week 1: Shaping & Color](docs/week1-shaping.md) | UV coordinates, smooth curves, cosine palettes |
| [Week 2: SDFs & Symmetry](docs/week2-sdfs.md) | Distance fields, boolean ops, kaleidoscopes |
| [Week 3: Noise & Fractals](docs/week3-noise.md) | Hashing, fBm, space folding, Voronoi |
| [Week 4: Images & Post-FX](docs/week4-images.md) | Atlas UVs, normal maps, Kuwahara, halftone, CRT |
| [Week 5: Ping-Pong](docs/week5-pingpong.md) | Reaction-diffusion, multi-substep PDEs |
| [Week 6: Raymarching](docs/week6-raymarching.md) | 3D SDFs, reflections, glass, dispersion, volumes, fractals |
| [Chaining Passes](docs/chaining-passes.md) | Multi-pass pipelines, uniform flow, best combos |
| [Kage Reference](docs/reference.md) | Syntax, built-ins, porting from Shadertoy |

## Requirements

- **Go 1.23+** (tested on 1.27.5)
- No C compiler, no CGO, no external dependencies beyond Go modules

## Building

```bash
# Build runner binary
go build -o kage-runner ./cmd/runner

# Run any shader
./kage-runner 06-capstone-project/mandelbox_3d.kage

# Chain multiple
./kage-runner 06-capstone-project/raymarch_3d.kage 04-images-and-atlases/04_kuwahara_paint.kage
```

## Gallery

Run these commands to see the effects live — screenshots are generated by you!

| Effect | Command |
|--------|---------|
| **Mandelbox Fractal** | `go run ./cmd/runner 06-capstone-project/mandelbox_3d.kage` |
| **Glass Prism (6-band dispersion)** | `go run ./cmd/runner 06-capstone-project/raymarch_6band_prism.kage` |
| **Volumetric Nebula** | `go run ./cmd/runner 06-capstone-project/volumetric_nebula.kage` |
| **Soap Bubble (thin-film interference)** | `go run ./cmd/runner 06-capstone-project/soap_bubble.kage` |
| **Oil-Painted Fractal** (chained) | `go run ./cmd/runner 06-capstone-project/mandelbox_3d.kage 04-images-and-atlases/04_kuwahara_paint.kage` |
| **CRT Nebula** (chained) | `go run ./cmd/runner 06-capstone-project/volumetric_nebula.kage 04-images-and-atlases/06_crt_bloom.kage` |

## Learning Path

1. **Start with Week 1** — understand UV space and shaping functions
2. **Week 2** — learn to "draw with math" via SDFs
3. **Week 3** — master noise for organic variation
4. **Week 4** — apply effects to images/photos
5. **Week 5** — discover time-evolving simulations
6. **Week 6** — build 3D worlds with pure math

Each week builds on the previous. Shader files are heavily commented with `TODO` challenges.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). PRs welcome for:
- New shader effects
- Documentation improvements
- Bug fixes
- Performance optimizations

## License

MIT License — see [LICENSE](LICENSE). Use freely in your own projects.

## Credits

- **Ebitengine team** — Kage shading language & engine
- **Inigo Quilez** — SDFs, palettes, noise, raymarching foundations
- **The Book of Shaders** — Pedagogical structure
- **Shadertoy community** — Endless inspiration
- **Kishimisu, SimonDev, Tinne26** — Kage tutorials & tooling

---

**Happy shading!** 🎨

```bash
go run ./cmd/runner 06-capstone-project/mandelbox_3d.kage 04-images-and-atlases/04_kuwahara_paint.kage 04-images-and-atlases/06_crt_bloom.kage
```
# Shader Chaining Reference

## How It Works

The `cmd/runner` executes each `.kage` file in sequence:
1. **Pass 0**: Reads base images (`Images[0..3]`) → writes to `buffer[0]`
2. **Pass N**: Reads `buffer[(N-1)%2]` as `Images[0]` → writes to `buffer[N%2]`
3. **Final Pass**: Writes to screen

```
Input Images → [Pass 0] → Buffer 0 → [Pass 1] → Buffer 1 → [Pass 2] → Screen
                        ↓              ↓
                   ping-pong      ping-pong
```

## Uniform Propagation
All uniforms (`Time`, `Mouse`, `BaseIOR`, `Dispersion`, `BlendK`, etc.) are passed to **every pass automatically**. Each shader declares only the uniforms it needs — extras are silently ignored.

## Texture Flow
- **Pass 0**: Sees your `-i` input images in `Images[0..3]`
- **Pass 1+**: Sees previous pass output in `Images[0]`, original inputs in `Images[1..3]`
- Inside shader: `imageSrc0At(srcPos)` samples the previous pass

## Common Patterns

### Generator → Post-Process
```bash
go run ./cmd/runner generator.kage postprocess.kage
```
- Pass 0: Generative art (raymarch, fractal, noise)
- Pass 1: Style transfer (kuwahara, halftone, CRT, glitch)

### Generator → Post-Process → Post-Process
```bash
go run ./cmd/runner gen.kage paint.kage crt.kage
```
- Pass 0: 3D raymarcher
- Pass 1: Kuwahara oil paint
- Pass 2: CRT scanlines + bloom

### Image Input → Multi-Effect Chain
```bash
go run ./cmd/runner -i photo.png glitch.kage halftone.kage crt.kage
```
- Pass 0: Chromatic aberration on photo
- Pass 1: Halftone on glitched result
- Pass 2: CRT on halftone

## Uniforms Available to All Passes

| Uniform | Type | Source |
|---------|------|--------|
| `Time` | `float` | Elapsed seconds |
| `Mouse` | `vec2` | Current cursor (frozen while dragging sliders) |
| `BaseIOR` | `float` | Slider 1 (1.0–2.4) |
| `Dispersion` | `float` | Slider 2 (0.0–0.6) |
| `BlendK` | `float` | Slider 3 (0.01–0.85) |

Add custom sliders in `main.go`:
```go
{Label: "My Param", Uniform: "MyParam", Min: 0, Max: 1, Value: 0.5, X: 22, Y: 162, W: 195, H: 6}
```

## Writing Chain-Compatible Shaders

### Pass 0 (Generator)
```glsl
//kage:unit pixels
package main
var Time float
var Mouse vec2
// ... generate from math ...
func Fragment(...) vec4 { return vec4(color, 1.0) }
```

### Pass N (Post-Process)
```glsl
//kage:unit pixels
package main
var Time float
var Mouse vec2
// Read previous pass via Images[0]
func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
    origin := imageSrc0Origin()
    size := imageSrc0Size()
    uv := (srcPos - origin) / size
    prevColor := imageSrc0At(origin + uv*size)
    // ... modify prevColor ...
    return vec4(modified, 1.0)
}
```

**Key**: Use `srcPos` (not `dstPos`) to sample the previous pass — it carries the correct atlas coordinates!

## Resolution Handling
- All passes render at **window resolution** (set by `ebiten.SetWindowSize`)
- For heavy 3D passes, consider rendering at 1/2 res in the shader:
  ```glsl
  // In Pass 0: render at half resolution
  uv := dstPos.xy / (res * 0.5)
  // ... compute ...
  // Pass 1 receives full-res buffer but content is 2× pixelated
  ```

## Debugging Chains
1. Press `H` to hide UI and see full output
2. Shader compile errors appear top-right with file name
3. Press `R` to reset sliders to defaults
4. Modify any `.kage` file — hot-reload triggers instantly

## Performance Notes
- Each pass = one full-screen draw call
- 3 passes at 900×650 @ 60 FPS ≈ 100M fragments/sec (trivial for modern GPUs)
- Ping-pong buffers allocated once, reused
- Memory: 2 × 900×650×4 bytes ≈ 4.7 MB for chain buffers

## Best Combos to Try

| Generator | + | Post 1 | + | Post 2 | = |
|-----------|---|--------|---|--------|---|
| `mandelbox_3d` | | `kuwahara_paint` | | `crt_bloom` | Oil-painted retro fractal |
| `soap_bubble` | | `halftone_bayer` | | | Comic-book iridescent |
| `volumetric_nebula` | | `chromatic_glitch` | | `crt_bloom` | Glitched space tube |
| `raymarch_3d` | | `kuwahara_paint` | | `crt_bloom` | Studio Ghibli 3D |
| `mandelbox_3d` | | `halftone_bayer` | | `crt_bloom` | 1-bit arcade cabinet |
| `raymarch_6band_prism` | | `kuwahara_paint` | | | Painterly crystal |

## Creating Your Own Chains
1. Drop any `.kage` in any folder
2. Run with `go run ./cmd/runner path/to/a.kage path/to/b.kage ...`
3. Shaders auto-reload on save — iterate live!
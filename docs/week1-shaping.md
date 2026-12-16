# Week 1: Coordinate Spaces & Shaping Functions

## Learning Objectives
- Master UV coordinate normalization and aspect-ratio correction
- Replace `if/else` branching with smooth mathematical curves
- Build procedural color palettes using cosine interpolation

## Core Concepts

### UV Coordinates
Every fragment shader runs once per pixel. The GPU gives you `dstPos.xy` (pixel coordinates), but creative coding works in **normalized coordinates** where `(0,0)` to `(1,1)` spans the viewport.

```glsl
// Aspect-corrected UV (circles stay circular!)
uv := (dstPos.xy*2.0 - res) / res.y
```

**Key insight**: Divide by `res.y` (not `res.x`) so the shorter dimension maps to `[-1, 1]`. This preserves aspect ratio automatically.

### Shaping Functions
Instead of `if (x > 0.5) { ... }` which creates jagged edges and GPU branch divergence, use smooth curves:

| Function | Purpose | Example |
|----------|---------|---------|
| `smoothstep(edge0, edge1, x)` | Smooth 0→1 transition | `smoothstep(0.3, 0.7, x)` |
| `mix(a, b, t)` | Linear interpolation | `mix(colorA, colorB, 0.5)` |
| `step(edge, x)` | Hard threshold (0 or 1) | `step(0.5, x)` |
| `fract(x)` | Fractional part, repeats | `fract(uv * 4.0)` tiles 4× |
| `sin/cos` | Oscillation, waves | `sin(uv.x * 10.0 + time)` |

### Cosine Color Palettes (Inigo Quilez)
```glsl
func palette(t float) vec3 {
    a := vec3(0.5, 0.5, 0.5)
    b := vec3(0.5, 0.5, 0.5)
    c := vec3(1.0, 1.0, 1.0)
    d := vec3(0.00, 0.33, 0.67) // 120° phase shifts
    return a + b*cos(6.28318*(c*t+d))
}
```
- `t` ∈ [0, 1] → full rainbow cycle
- Change `d` for different color schemes (sunset, neon, pastel)
- Zero branches, infinite resolution, 4 vec3 constants

## Exercises

### 01_uv_gradient.kage
- Visualize raw UV coordinates
- Add mouse-tracking spotlight with aspect correction
- **Challenge**: Create animated 4×4 grid using `fract(uv * 4.0 + time)`

### 02_shaping_waves.kage
- Plot mathematical curves with `smoothstep` anti-aliasing
- Replace static curve with animated `sin` wave
- **Challenge**: Add second wave in coral color, control amplitude with mouse Y

### 03_cosine_palette.kage
- Generate interference pattern from distance + angle
- Feed into cosine palette for psychedelic colors
- **Challenge**: Posterize with `floor(pattern * 6.0) / 6.0` for 6 color bands

## Key Takeaways
1. **Think in UV space**, not pixel space
2. **Smooth curves > conditionals** for both aesthetics and performance
3. **Cosine palettes** give you infinite color schemes in 4 lines
4. **Time + Mouse** = infinite interactive variations

## Further Reading
- [The Book of Shaders - Shaping Functions](https://thebookofshaders.com/05/)
- [Inigo Quilez - Palette Article](https://iquilezles.org/articles/palettes/)
- [Shadertoy - UV Coordinates](https://www.shadertoy.com/view/MdX3zB)
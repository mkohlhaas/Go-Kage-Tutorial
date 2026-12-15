# Week 2: 2D Signed Distance Functions (SDFs)

## Learning Objectives
- Draw crisp, resolution-independent shapes using distance math
- Combine shapes with boolean operations (union, subtraction, intersection)
- Blend shapes organically with smooth minimum (`smin`)
- Create infinite symmetry with polar coordinate folding

## Core Concepts

### What is an SDF?
A **Signed Distance Function** returns the shortest distance from any point to a shape's surface:
- **Negative** = inside the shape
- **Zero** = exactly on the boundary
- **Positive** = outside the shape

```glsl
// Circle SDF
func sdCircle(p vec2, r float) float {
    return length(p) - r
}

// Rounded Box SDF
func sdBox(p vec2, b vec2, r float) float {
    q := abs(p) - b + vec2(r)
    return length(max(q, vec2(0.0))) + min(max(q.x, q.y), 0.0) - r
}
```

### Boolean Operations
| Operation | Formula | Visual |
|-----------|---------|--------|
| **Union** | `min(d1, d2)` | Merge shapes |
| **Subtraction** | `max(d1, -d2)` | Carve d2 out of d1 |
| **Intersection** | `max(d1, d2)` | Overlap only |

### Smooth Minimum (Organic Blending)
```glsl
func smin(a, b, k float) float {
    h := clamp(0.5+0.5*(b-a)/k, 0.0, 1.0)
    return mix(b, a, h) - k*h*(1.0-h)
}
```
- `k` controls blend radius (try 0.02 → rigid, 0.6 → gooey)
- Creates metaball-like liquid merging

### Anti-Aliased Rendering
```glsl
// Crisp edge at d = 0
edge := 1.0 - smoothstep(-0.008, 0.008, d)
// Or use distance directly for glow
glow := 0.01 / (d + 0.001)
```

### Polar Symmetry (Kaleidoscopes)
```glsl
// Convert to polar
r := length(p)
a := atan2(p.y, p.x)

// Fold into N slices
slices := 8.0
sector := 2*PI / slices
a = mod(a, sector) - sector*0.5  // Wrap to single slice
a = abs(a)                        // Mirror across center

// Reconstruct Cartesian
foldedP := vec2(cos(a), sin(a)) * r
```
Any shape drawn in `foldedP` instantly mirrors across all slices!

## Exercises

### 01_primitives.kage
- Circle, rounded box, line segment SDFs
- Boolean subtraction: carve mouse circle from square
- **Challenge**: Swap to union/intersection, add capsule SDF

### 02_metaballs.kage
- 3 orbiting blobs merged with `smin`
- Mouse-attached interactive blob
- **Challenge**: Vary `k` from 0.02 to 0.6, add 4th blob in loop

### 03_kaleidoscope.kage
- Polar folding with `mod` + `abs`
- Rotating diamond + concentric rings
- **Challenge**: Mouse-controlled slice count (3-16), radial `fract` repetition

## Pro Tips
1. **SDFs compose** — build complex scenes from simple primitives
2. **Visualize distance fields** with `cos(d * 60.0)` for debugging
3. **Rotate before folding** for animated kaleidoscopes
4. **Use `mat2` for 2D rotation** — cheaper than `sin/cos` per component

## Further Reading
- [Inigo Quilez - 2D Distance Functions](https://iquilezles.org/articles/distfunctions2d/)
- [The Book of Shapes - SDFs](https://thebookofshaders.com/07/)
- [Shadertoy - SDF Collection](https://www.shadertoy.com/view/Xds3zN)
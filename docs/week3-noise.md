# Week 3: Procedural Noise & Space-Folding Fractals

## Learning Objectives
- Build deterministic GPU hashes without `math/rand`
- Implement smooth Value noise and Fractional Brownian Motion (fBm)
- Create infinite fractals via space folding (`abs`, `fract`, rotation)
- Generate Voronoi/Worley cellular patterns

## Core Concepts

### Deterministic Hashing
GPUs have no random state — we need **stateless hash functions**:
```glsl
func hash21(p vec2) float {
    p = fract(p * vec2(127.1, 311.7))
    p += dot(p, p+34.23)
    return fract(p.x * p.y)
}
```
- Same input → same output (deterministic)
- Good distribution across [0, 1)
- Fast: just multiplies, adds, `fract`, `dot`

### Value Noise (Grid-Based)
1. **Find cell corners**: `i := floor(p)` + 4 neighbors
2. **Hash each corner**: `hash21(i + offset)`
3. **Smooth interpolate**: Quintic Hermite `u = f*f*f*(f*(f*6-15)+10)`
4. **Bilinear blend** across cell

### Fractional Brownian Motion (fBm)
Layer multiple noise octaves at increasing frequency, decreasing amplitude:
```glsl
func fbm(p vec2) float {
    val := 0.0
    amp := 0.5
    rot := mat2(0.80, -0.60, 0.60, 0.80)  // Rotation breaks grid alignment
    for i := 0; i < 5; i++ {
        val += amp * noise(p)
        p = rot*p*2.02 + vec2(1.7, 9.2)
        amp *= 0.5
    }
    return val
}
```
- Each octave: frequency ×2, amplitude ×0.5
- Rotation matrix prevents axis-aligned artifacts
- Offset constants (`1.7, 9.2`) decorrelate octaves

### Domain Warping
Feed fBm output back as coordinate offset for organic swirls:
```glsl
q := vec2(fbm(p), fbm(p+vec2(5.2)))
warped := fbm(p + warpStrength * q)
```

### Space-Folding Fractals
Instead of iterating a formula per-pixel, **fold space itself**:
```glsl
for i := 0; i < 6; i++ {
    p = abs(p)                    // Mirror quadrants
    if p.x < p.y { p = p.yx }     // Fold diagonal
    p -= vec2(0.55, 0.22)         // Translate
    p = rot2D(angle) * p          // Rotate
    p *= 1.65                     // Scale up
}
```
Creates infinite Apollonian/Kleinian fractal detail in constant time!

### Voronoi (Worley) Noise
Scatter one feature point per grid cell, measure distance to nearest (F1) and second-nearest (F2):
```glsl
// Search 3×3 neighborhood
for j := -1; j <= 1; j++ {
    for i := -1; i <= 1; i++ {
        cellID := n + vec2(float(i), float(j))
        pt := hash22(cellID) - f
        d := length(pt)
        // Track f1 (closest) and f2 (second closest)
    }
}
edgeDist := f2 - f1  // 0.0 exactly on cell borders!
```

## Exercises

### 01_random_grid.kage
- `hash21` → 10×10 Truchet maze
- Diagonal lines per cell, 50% flipped
- **Challenge**: Quarter-circle arcs, animated tile flips

### 02_fbm_clouds.kage
- 2D Value noise with quintic interpolation
- 5-octave fBm + domain warping
- **Challenge**: Ridged noise `1.0 - abs(noise*2-1)` for lightning

### 03_fractal_tunnel.kage
- 6 iterations of space folding (abs + diagonal fold + rotate + scale)
- Glowing line segments in folded space
- **Challenge**: 9 iterations, circle SDF instead of lines

### 04_voronoi_cells.kage
- F1/F2 Voronoi with animated feature points
- Mouse repulsion via `exp(-dist)`
- **Challenge**: Manhattan distance for crystals, invert for bio-cells

## Pro Tips
1. **Hash quality matters** — test with `col = vec3(hash21(id))`
2. **Rotate between fBm octaves** — prevents grid artifacts
3. **Domain warp fBm with fBm** — creates liquid/smoke behavior
4. **Voronoi `f2 - f1`** = perfect cell borders for stained glass

## Further Reading
- [The Book of Shaders - Noise](https://thebookofshaders.com/10/)
- [Inigo Quilez - Voronoi](https://iquilezles.org/articles/voronoise/)
- [Shadertoy - Space Folding](https://www.shadertoy.com/view/ltc3Dn)
- [Kishimisu - fBm Tutorial](https://www.youtube.com/@kishimisu)
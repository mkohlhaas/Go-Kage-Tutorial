# Week 6: 3D Raymarching & Advanced Capstones

## Learning Objectives
- Build complete 3D raymarchers with SDF scenes
- Implement multi-bounce reflections with Fresnel
- Simulate glass refraction (Snell's law + Beer's law)
- Create spectral dispersion (prism rainbows)
- Render volumetric clouds/nebulae
- Explore Mandelbox fractal architecture
- Simulate thin-film soap bubble iridescence
- Raymarch ocean waves with subsurface scattering

## Core Concepts

### Sphere Tracing (Raymarching)
Instead of intersecting triangles, step along ray by **signed distance**:
```glsl
t := 0.0
for i := 0; i < 96; i++ {
    p := ro + rd*t
    d := map(p)  // SDF of entire scene
    if d < 0.001 { hit = true; break }
    t += d  // Jump exactly to nearest surface
}
```
- `map(p)` returns shortest distance to ANY surface
- Guaranteed no overstepping (unlike fixed-step)
- Natural LOD: distant objects take fewer steps

### 3D SDF Primitives
```glsl
// Torus
func sdTorus(p vec3, t vec2) float {
    q := vec2(length(p.xz)-t.x, p.y)
    return length(q) - t.y
}

// Rounded Box
func sdRoundBox(p vec3, b vec3, r float) float {
    q := abs(p) - b + vec3(r)
    return length(max(q, vec3(0))) + min(max(q.x,max(q.y,q.z)),0) - r
}
```

### Smooth Blending (`smin`)
```glsl
func smin(a, b, k float) float {
    h := clamp(0.5+0.5*(b-a)/k, 0.0, 1.0)
    return mix(b, a, h) - k*h*(1.0-h)
}
```
- `k = 0` → sharp union
- `k > 0` → organic melting (liquid metal look)

### Surface Normals (Finite Differences)
```glsl
func calcNormal(p vec3) vec3 {
    e := 0.001
    return normalize(vec3(
        map(p+vec3(e,0,0))-map(p-vec3(e,0,0)),
        map(p+vec3(0,e,0))-map(p-vec3(0,e,0)),
        map(p+vec3(0,0,e))-map(p-vec3(0,0,e)),
    ))
}
```

### Lighting: Soft Shadows + AO
```glsl
// Soft shadow (cone tracing)
func calcSoftShadow(ro, rd, mint, maxt, k float) float {
    res := 1.0
    t := mint
    for i := 0; i < 48; i++ {
        h := map(ro + rd*t)
        res = min(res, k*h/t)
        t += clamp(h, 0.02, 0.25)
    }
    return clamp(res, 0, 1)
}

// Ambient Occlusion (fake, from normal)
func calcAO(pos, nor vec3) float {
    occ := 0.0; sca := 1.0
    for i := 0; i < 5; i++ {
        h := 0.02 + 0.12*float(i)/4.0
        d := map(pos + h*nor)
        occ += (h - d) * sca; sca *= 0.75
    }
    return clamp(1.0-2.5*occ, 0, 1)
}
```

## Capstone Projects

### 1. Base Raymarcher (`raymarch_3d.kage`)
- Torus + orbiting sphere (smin blend) + floor + pillars
- Orbit camera with mouse
- Soft shadows, AO, fog, gamma correction

### 2. Multi-Bounce Reflections (`raymarch_reflections.kage`)
```glsl
for bounce := 0; bounce < 3; bounce++ {
    // Raymarch...
    // Shade with Fresnel...
    throughput *= fresnel
    ro = p + n*0.005  // Offset to prevent self-intersection
    rd = reflect(rd, n)
}
```
- Energy conservation via `throughput`
- Schlick Fresnel: grazing angles = mirror
- Distance fog kills distant reflections

### 3. Glass Refraction (`raymarch_glass.kage`)
```glsl
side := 1.0  // 1=air, -1=inside glass
// ...
if side > 0 {  // Entering
    rd = refract(rd, n, 1.0/IOR)
    ro = p - n*0.006
    side = -1.0
} else {  // Exiting
    outNormal := -n
    refracted := refract(rd, outNormal, IOR)
    if length(refracted) < 0.001 {  // TIR!
        rd = reflect(rd, outNormal)
    } else {
        rd = refracted; side = 1.0
    }
}
```
- **Side tracking**: multiply SDF by `side` to march inside glass
- **Beer's Law**: `throughput *= exp(-absorption * distance)`
- **TIR handling**: reflect when `refract` returns zero

### 4. Spectral Dispersion (`raymarch_dispersion.kage`, `raymarch_6band_prism.kage`)
```glsl
// 3-channel
r := trace(IOR=1.43).r
g := trace(IOR=1.52).g
b := trace(IOR=1.61).b

// 6-band (smoother rainbows)
for band := 0; band < 6; band++ {
    u := float(band)/5.0
    ior := BaseIOR + Dispersion*(0.65*u+0.35*u*u)
    col += trace(ior) * spectralWeight(u)
}
```
- **Fast path**: Only trace 6 bands for pixels hitting glass
- **Cauchy IOR**: `ior = A + B/λ²` approximated by polynomial

### 5. Volumetric Nebula (`volumetric_nebula.kage`)
- 3D fBm density field + spherical envelope
- **Fixed-step raymarching** (no sphere tracing — volume has no surface)
- **Beer-Lambert transmittance**: `T *= exp(-density * step * scale)`
- **In-scattering**: `light += absorbed * color * coreBrightness`
- **IGN dither** on ray start prevents banding

### 6. Mandelbox (`mandelbox_3d.kage`)
```glsl
for i := 0; i < 12; i++ {
    // Box fold
    z = clamp(z, -1, 1)*2 - z
    // Sphere fold
    r2 := dot(z, z)
    if r2 < 0.25 { z *= 4; dr *= 4 }
    else if r2 < 1.0 { z /= r2; dr /= r2 }
    // Scale
    z = z*scale + pos
    dr = dr*abs(scale) + 1
    orbitTrap = min(orbitTrap, vec4(abs(z), r2))
}
dist := (length(z) - abs(scale-1)) / abs(dr)
```
- **Orbit traps** color by closest approach to axes/origin
- **Step-count AO**: more steps = deeper crevice = darker
- **Scale morphing** via mouse: -1.62 → solid, -2.07 → lace

### 7. Soap Bubble (`soap_bubble.kage`)
- **Thin-film interference** physics:
  - `OPD = 2 * n * d * cos(θ_transmitted)`
  - Phase = `2π * OPD / λ + π` (π from air→soap phase flip)
  - λ = 650/530/460 nm for R/G/B
- **Marangoni swirls**: 3D fBm on surface animates thickness
- **Gravity gradient**: bottom thicker (850nm) than top (220nm)
- **Fresnel**: clear center (0.03), reflective edges (→1.0)

### 8. Moonlit Ocean (`moonlit_ocean.kage`)
- **Gerstner-style waves**: `1 - abs(sin(...))` for sharp crests
- 6 rotated octaves with golden-angle rotation matrix
- **Subsurface scattering**: `pow(crestHeight, 2.2) * backLight`
- **Moon path glitter**: `pow(max(dot(n, halfVec), 0), 420)` sharp + broad
- `reflDir.y = abs(reflDir.y)` prevents horizon holes

### 9. Water Caustics (`water_caustics.kage`)
- Iterative trigonometric interference (no SDF, pure math)
- RGB phase offsets for prism shimmer
- Mouse swirl distortion

## Shader Chaining Examples
```bash
# Oil-painted fractal
go run ./cmd/runner 06-capstone-project/mandelbox_3d.kage 04-images-and-atlases/04_kuwahara_paint.kage

# Halftone soap bubble
go run ./cmd/runner 06-capstone-project/soap_bubble.kage 04-images-and-atlases/05_halftone_bayer.kage

# CRT volumetric nebula
go run ./cmd/runner 06-capstone-project/volumetric_nebula.kage 04-images-and-atlases/06_crt_bloom.kage

# 3-pass chain
go run ./cmd/runner 06-capstone-project/raymarch_3d.kage 04-images-and-atlases/04_kuwahara_paint.kage 04-images-and-atlases/06_crt_bloom.kage
```

## Pro Tips
1. **Hit threshold scales with distance**: `d < 0.0008 * max(1, t)` for close detail
2. **Conservative step factor** (0.55) for heightfields prevents overshoot
3. **Orbit traps** = free procedural coloring for fractals
4. **Step-count AO** = zero-cost ambient occlusion for fractals
5. **Fast-path primary march** avoids wasted work in multi-spectral tracers

## Further Reading
- [Inigo Quilez - Raymarching](https://iquilezles.org/articles/raymarching/)
- [Shadertoy - Raymarching Tutorial](https://www.shadertoy.com/view/lds3zl)
- [Jamie Wong - Raymarching](https://jamie-wong.com/2016/07/15/ray-marching-signed-distance-functions/)
- [Mandelbox - Tom Lowe](https://sites.google.com/site/mandelbox/)
- [Thin Film Interference - GPU Gems](https://developer.nvidia.com/gpugems/gpugems2/part-vi-simulation-and-algorithms/chapter-34-simulating-physics-based)
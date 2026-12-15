# Week 4: Ebitengine Images, Texture Atlases & Post-Processing

## Learning Objectives
- Master Kage's `//kage:unit pixels` and atlas-safe UV conversion
- Sample input textures with `imageSrc0At()` / `imageSrc0UnsafeAt()`
- Build multi-texture shaders (diffuse + normal maps)
- Create post-processing effects: chromatic aberration, water ripple, Kuwahara, halftone, CRT

## Core Concepts

### The Atlas Problem
Ebitengine packs sprites into **internal texture atlases** for batching. Your shader's `srcPos` is in **atlas pixel coordinates**, not `[0,1]` UVs!

```glsl
// ALWAYS do this first:
origin := imageSrc0Origin()   // Top-left of your image in the atlas
size   := imageSrc0Size()     // Your image dimensions in pixels

// Convert to normalized UV [0,1]
uv := (srcPos - origin) / size

// Convert BACK to atlas coords for sampling:
atlasPos := origin + uv * size
color := imageSrc0At(atlasPos)
```

### Multi-Texture Sampling
Pass up to 4 images via `opts.Images[0..3]`:
```glsl
// In Go: opts.Images[0] = diffuse; opts.Images[1] = normalMap
albedo := imageSrc0At(srcPos)           // Diffuse color
normal := imageSrc1At(srcPos).rgb       // Normal map (packed in RGB)
```

### Post-Processing Pipeline
Render generative shader → offscreen buffer → post-process shader → screen

The **generic runner** handles this automatically when you pass multiple `.kage` files!

## Effect Breakdown

### 1. Chromatic Aberration (`01_chromatic_glitch.kage`)
Split RGB channels with horizontal offsets:
```glsl
uvR := uv + vec2(-strength, 0)
uvG := uv
uvB := uv + vec2(+strength, 0)
r := sample(uvR).r; g := sample(uvG).g; b := sample(uvB).b
```
Add scanline jitter: `sin(uv.y * 120 + time * 10) * 0.003`

### 2. Water Ripple (`02_water_ripple.kage`)
Displace UV radially from mouse:
```glsl
dir := uv - mouseUV
ripple := sin(dist*45 - time*8) * exp(-dist*6) * 0.025
warpedUV := uv + normalize(dir) * ripple
```
Add Fresnel glint on crests: `clamp(ripple*18, 0, 0.35)`

### 3. Normal-Mapped Spotlight (`03_normal_spotlight.kage`)
```glsl
// Unpack normal map [0,1] → [-1,1]
normal := normalize(normalSample*2.0 - 1.0)

// 3D lighting at mouse position
lightPos := vec3(mouse.x, mouse.y, 140.0)
lightDir := normalize(lightPos - fragPos)
diff := max(dot(normal, lightDir), 0.0)
halfDir := normalize(lightDir + viewDir)
spec := pow(max(dot(normal, halfDir), 0.0), 32.0)
```

### 4. Kuwahara Oil Paint (`04_kuwahara_paint.kage`)
**Edge-preserving blur** — divides neighborhood into 4 quadrants, picks smoothest:
```glsl
// For each of 4 quadrants (7×7 for Radius=6):
//   Accumulate sum(color) and sum(color²)
// variance = meanSq - mean²
// Pick mean of quadrant with LOWEST variance
```
- Preserves sharp edges (high variance quadrants rejected)
- Creates flat painterly regions + crisp boundaries
- Radius 4-12 controls brush size

### 5. Halftone & Bayer Dither (`05_halftone_bayer.kage`)
**Left: 1-bit Ordered Bayer** — threshold against 4×4 matrix:
```glsl
// Bayer value computed arithmetically (no arrays!)
bayer := (b0*4 + b1 + 0.5) / 16.0
bit := step(bayer, luminance)
```

**Right: CMYK Comic Halftone** — rotated dot grids:
```glsl
// Cyan (absorbs Red): 15° rotation
// Magenta (absorbs Green): 75°
// Yellow (absorbs Blue): 45°
// Dot radius = sqrt(ink) for perceptual area
```

### 6. CRT Bloom (`06_crt_bloom.kage`)
Complete retro monitor simulation:
1. **Barrel distortion**: `uv += uv * (uv*uv) * curvature`
2. **Convergence error**: R/B offset at edges
3. **Phosphor bloom**: 12-tap radial blur on highlights (`luma > 0.45`)
4. **Scanlines**: `0.58 + 0.42*cos(phase)` modulated by brightness
5. **Aperture grille**: RGB vertical stripe boost per column
6. **Vignette + hum bar**: Rounded corners + 60Hz flicker

## Exercises
All shaders in `04-images-and-atlases/` support `-i photo.png` for custom input!

## Pro Tips
1. **Always use `imageSrc0Origin()/Size()`** — never assume `(0,0)` start
2. **`imageSrc0At`** = safe (clamps), **`imageSrc0UnsafeAt`** = fast (no bounds check)
3. **Chain post-processors**: `gen.kage → kuwahara.kage → crt.kage`
4. **Normal maps need Y-flip** if from Photoshop/DirectX: `normal.y = -normal.y`

## Further Reading
- [Ebitengine Shader Docs](https://ebitengine.org/en/documents/shader.html)
- [Tinne26/kage-desk](https://github.com/tinne26/kage-desk)
- [Kageland](https://www.kageland.com/) — live Kage playground
# Kage Language Quick Reference

## Kage vs GLSL vs Go

| Feature | GLSL | Kage | Go |
|---------|------|------|-----|
| Types | `float`, `vec2`, `vec3`, `vec4`, `mat2`, `mat3`, `mat4` | Same | N/A |
| Variables | `float x = 1.0;` | `var x float = 1.0` or `x := 1.0` | `x := 1.0` |
| Functions | `float foo(float x) { return x; }` | `func foo(x float) float { return x }` | Same |
| Loops | `for (int i=0; i<10; i++)` | `for i := 0; i < 10; i++` | Same |
| Conditionals | `if (x > 0.0) { }` | `if x > 0.0 { }` | Same |
| Return | `return x;` | `return x` (optional at end) | `return x` |
| Comments | `// comment` | `// comment` | Same |
| Preprocessor | `#define`, `#version` | `//kage:unit pixels` | N/A |

## Kage-Specific Rules

### Mandatory Directive
```glsl
//kage:unit pixels
```
Must be first line. Sets coordinate system to **pixels** (not normalized).

### Package Declaration
```glsl
package main
```
Required. All shaders are `package main`.

### Uniforms (Inputs from Go)
```glsl
var Time float
var Mouse vec2
var BaseIOR float
```
- Declared at package level (top of file)
- Names must match Go `opts.Uniforms` map keys exactly
- Supported: `float`, `vec2`, `vec3`, `vec4`, `mat2`, `mat3`, `mat4`, arrays

### Entry Point
```glsl
func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
    // dstPos.xy = pixel coordinates in destination
    // srcPos.xy = pixel coordinates in source image (atlas space!)
    // color = interpolated vertex color (usually unused)
    return vec4(r, g, b, a)
}
```

### Coordinate Helpers
```glsl
res := imageDstSize()           // vec2(windowWidth, windowHeight)
origin := imageSrc0Origin()     // vec2(atlas top-left of Images[0])
size := imageSrc0Size()         // vec2(image width, image height)
uv := (srcPos - origin) / size  // Normalized [0,1] UV for Images[0]
```

### Texture Sampling
```glsl
// Safe (clamps to edge) - use for general sampling
color := imageSrc0At(atlasPos)

// Unsafe (no bounds check) - faster, use when UV guaranteed in [0,1]
color := imageSrc0UnsafeAt(atlasPos)

// Other image slots:
imageSrc1At(pos)  // Images[1]
imageSrc2At(pos)  // Images[2]
imageSrc3At(pos)  // Images[3]
```

### Built-in Math Functions
| Function | Description |
|----------|-------------|
| `sin, cos, tan` | Trigonometry (radians) |
| `asin, acos, atan, atan2` | Inverse trig |
| `sqrt, rsqrt` | Square root, reciprocal sqrt |
| `pow, exp, log, log2` | Power, exponential, log |
| `abs, sign, floor, ceil, fract` | Basic |
| `min, max, clamp` | Bounds |
| `mix(a, b, t)` | Linear interpolation `a*(1-t)+b*t` |
| `step(edge, x)` | 0 if x<edge else 1 |
| `smoothstep(e0, e1, x)` | Smooth 0→1 between edges |
| `length(v)` | Vector magnitude |
| `distance(a, b)` | `length(a-b)` |
| `dot(a, b)` | Dot product |
| `cross(a, b)` | Cross product (vec3 only) |
| `normalize(v)` | Unit vector |
| `reflect(i, n)` | Reflection vector |
| `refract(i, n, eta)` | Refraction (Snell's law) |
| `mod(x, y)` | Modulo (float) |
| `degrees(rad)`, `radians(deg)` | Angle conversion |

### Vector Swizzling
```glsl
v.xy    // vec2 from vec3/vec4
v.xyz   // vec3 from vec4
v.rgb   // same as .xyz (color semantic)
v.rgba  // same as .xyzw
v.yx    // swizzle/reorder
v.xxy   // repeat components
```

### Matrix Construction
```glsl
mat2(a, b, c, d)           // Column-major: [a c; b d]
mat2(vec2(a,b), vec2(c,d)) // From column vectors
mat3(...), mat4(...)       // Larger matrices
m * v                      // Matrix-vector multiply
v * m                      // Vector-matrix multiply
m1 * m2                    // Matrix-matrix multiply
```

### Loop Restrictions
- **Bounds must be compile-time constants**
```glsl
// OK
for i := 0; i < 64; i++ { }

// OK with early exit
for i := 0; i < 100; i++ {
    if float(i) >= dynamicLimit { break }
}

// NOT OK - dynamic bound
for i := 0; i < dynamicLimit; i++ { }
```

### Function Restrictions
- No recursion
- No function pointers
- All functions must be defined before use (top-down)
- Parameters passed by value

### Forbidden GLSL Features
| GLSL | Kage Alternative |
|------|------------------|
| `discard` | `return vec4(0)` with alpha=0 |
| `dFdx, dFdy, fwidth` | Finite differences manually |
| `texture(), textureLod()` | `imageSrc0At()` |
| `sampler2D` uniforms | `imageSrc0At()` + `Images[]` in Go |
| `#define` macros | `const` or helper functions |
| `layout(location=0)` | Not needed |
| `out` parameters | Return values |
| `in/out` qualifiers | Not used |
| Bitwise ops (`<<`, `>>`, `^`, `&`, `|`) | Use float math equivalents |

## Common Patterns

### Aspect-Corrected UV
```glsl
res := imageDstSize()
uv := (dstPos.xy*2.0 - res) / res.y  // Y maps to [-1,1], X scales proportionally
```

### Mouse in Aspect-Corrected Space
```glsl
mouse := (Mouse*2.0 - res) / res.y
```

### Time Uniform
```glsl
var Time float  // Seconds since start, from Go
```

### Flip Y for Shadertoy Compatibility
```glsl
// Shadertoy: (0,0) = bottom-left, Y up
// Kage: (0,0) = top-left, Y down
fragCoord := vec2(dstPos.x, res.y - dstPos.y)
uv := (fragCoord*2.0 - res) / res.y
```

### Rotate 2D
```glsl
func rot2D(a float) mat2 {
    c, s := cos(a), sin(a)
    return mat2(c, -s, s, c)
}
p.xy = rot2D(angle) * p.xy
```

### Hash Functions
```glsl
// 2D -> 1D
func hash21(p vec2) float {
    p = fract(p * vec2(127.1, 311.7))
    p += dot(p, p+34.23)
    return fract(p.x * p.y)
}

// 2D -> 2D
func hash22(p vec2) vec2 {
    p = vec2(dot(p, vec2(127.1, 311.7)), dot(p, vec2(269.5, 183.3)))
    return fract(sin(p) * 43758.5453)
}

// 3D -> 1D
func hash31(p vec3) float {
    p = fract(p * vec3(443.897, 441.423, 437.195))
    p += dot(p, p.yzx+19.19)
    return fract((p.x + p.y) * p.z)
}
```

### Value Noise (2D)
```glsl
func noise(p vec2) float {
    i := floor(p)
    f := fract(p)
    u := f*f*f*(f*(f*6.0-15.0)+10.0)  // Quintic
    a := hash21(i)
    b := hash21(i+vec2(1,0))
    c := hash21(i+vec2(0,1))
    d := hash21(i+vec2(1,1))
    return mix(mix(a,b,u.x), mix(c,d,u.x), u.y)
}
```

### fBm (2D)
```glsl
func fbm(p vec2) float {
    val, amp := 0.0, 0.5
    rot := mat2(0.80, -0.60, 0.60, 0.80)
    for i := 0; i < 5; i++ {
        val += amp * noise(p)
        p = rot*p*2.02 + vec2(1.7, 9.2)
        amp *= 0.5
    }
    return val
}
```

### SDF Helpers
```glsl
// Circle
func sdCircle(p vec2, r float) float { return length(p) - r }

// Rounded Box
func sdBox(p vec2, b vec2, r float) float {
    q := abs(p) - b + vec2(r)
    return length(max(q, vec2(0))) + min(max(q.x,q.y),0) - r
}

// Smooth Union
func smin(a, b, k float) float {
    h := clamp(0.5+0.5*(b-a)/k, 0, 1)
    return mix(b, a, h) - k*h*(1-h)
}
```

### Cosine Palette
```glsl
func palette(t float) vec3 {
    a := vec3(0.5, 0.5, 0.5)
    b := vec3(0.5, 0.5, 0.5)
    c := vec3(1.0, 1.0, 1.0)
    d := vec3(0.00, 0.33, 0.67)
    return a + b*cos(6.28318*(c*t+d))
}
```

## Debugging Tips

1. **Visualize values**: `return vec4(value, value, value, 1)`
2. **Check UVs**: `return vec4(uv.x, uv.y, 0, 1)`
3. **Distance field lines**: `return vec4(0.5+0.5*cos(d*60.0))`
4. **Normal visualization**: `return vec4(n*0.5+0.5, 1)`
5. **Print to console**: Not possible in shader; use color coding

## Performance Guidelines

1. **Minimize texture reads** — cache in variables
2. **Use `smoothstep` over `if`** — GPU-friendly
3. **Unroll small loops** — compiler does this automatically
4. **Avoid dependent texture reads** — compute UVs before sampling
5. **Constants over uniforms** — if value doesn't change per-frame
6. **Early exit** — `if (d > maxDist) break` in raymarching

## Porting from Shadertoy

| Shadertoy | Kage |
|-----------|------|
| `void mainImage(out vec4 fragColor, in vec2 fragCoord)` | `func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4` |
| `fragCoord` | `dstPos.xy` (flip Y: `res.y - dstPos.y`) |
| `iResolution` | `imageDstSize()` |
| `iTime` | `var Time float` |
| `iMouse` | `var Mouse vec2` (flip Y) |
| `iChannel0` | `Images[0]` + `imageSrc0At()` |
| `texture(tex, uv)` | `imageSrc0At(origin + uv*size)` |
| `mat2(a,b,c,d)` | `mat2(a,b,c,d)` (same!) |
| `mix, smoothstep, clamp` | Same! |
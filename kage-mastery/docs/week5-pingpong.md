# Week 5: Multi-Pass Ping-Pong Buffers & Reaction-Diffusion

## Learning Objectives
- Build stateful simulations using offscreen framebuffer ping-ponging
- Implement Gray-Scott reaction-diffusion (Turing patterns)
- Run multiple PDE sub-steps per frame for stable evolution
- Visualize chemical concentrations with fake 3D lighting

## Core Concepts

### Ping-Pong Rendering
GPUs can't read and write the same texture in one pass. Solution: **two buffers, swap each frame**.

```
Frame N:   Read Buffer A → Compute → Write Buffer B
Frame N+1: Read Buffer B → Compute → Write Buffer A
```

In Kage/Go:
```go
bufA, bufB := ebiten.NewImage(w, h), ebiten.NewImage(w, h)

for step := 0; step < 8; step++ {
    bufB.DrawRectShader(w, h, simShader, optsWith(bufA))
    bufA, bufB = bufB, bufA  // Swap!
}
screen.DrawRectShader(w, h, renderShader, optsWith(bufA))
```

### Gray-Scott Reaction-Diffusion
Two chemicals U (feed) and V (kill) on a 2D grid:
```
∂U/∂t = DU·∇²U - UV² + F(1-U)
∂V/∂t = DV·∇²V + UV² - (F+K)V
```
- **Diffusion** (∇²): 3×3 Laplacian kernel spreads chemicals
- **Reaction**: U + 2V → 3V (V consumes U, catalyzes itself)
- **Feed (F)**: Replenishes U from reservoir
- **Kill (K)**: Removes V (decay rate)

Classic parameter regimes:
| Name | Feed (F) | Kill (K) | Pattern |
|------|----------|----------|---------|
| Mitosis | 0.0367 | 0.0649 | Dividing cells |
| Coral | 0.0545 | 0.0620 | Branching coral |
| Fingerprint | 0.0290 | 0.0570 | Maze-like ridges |
| Solitons | 0.0250 | 0.0600 | Traveling pulses |

### Laplacian Convolution (3×3)
```glsl
// 9-tap weighted kernel
laplacian := center * -1.0
laplacian += N*0.20 + S*0.20 + E*0.20 + W*0.20
laplacian += NW*0.05 + NE*0.05 + SW*0.05 + SE*0.05
```

### 8 Sub-Steps Per Frame
Running the PDE solver **8 times per displayed frame**:
- Allows larger diffusion steps without instability
- Patterns grow visibly in real-time (not hours)
- Still 60 FPS at 1/2 resolution

### Visualization: Chemical → Color + Fake 3D
Store U in `.r`, V in `.g` of ping-pong texture.

Render pass computes **surface normals from V gradient**:
```glsl
vx := V(x+1) - V(x-1)
vy := V(y+1) - V(y-1)
normal := normalize(vec3(-vx*6, -vy*6, 1.0))
```
Then standard Lambertian + Blinn-Phong lighting gives **embossed 3D look**!

## Running the Simulation
```bash
# Dedicated host with 8 sub-steps/frame
go run ./05-multipass-pingpong

# Controls:
# [SPACE] = Cycle presets (Mitosis → Coral → Fingerprint → Solitons)
# [R] = Reset with center seed
# Click/Drag = Inject chemical V (grow patterns interactively)
```

## Exercises

### sim_reaction.kage
- 3×3 Laplacian for diffusion
- Gray-Scott PDE step with Feed/Kill uniforms
- Click injection at mouse position
- **Challenge**: Spatial Feed gradient top→bottom

### render_palette.kage
- V concentration → navy/coral/cream palette
- Finite-difference normals from V for lighting
- **Challenge**: Bioluminescent cyan palette, mouse flashlight

## Pro Tips
1. **Half-resolution** for simulation = 4× speed, still looks sharp
2. **Reset flag** as uniform avoids Go↔GPU texture clears
3. **Track step count** for free ambient occlusion (more steps = deeper crevice)
4. **Parameter morphing** (F/K varying across screen) = multiple regimes simultaneously

## Further Reading
- [Karl Sims - Reaction-Diffusion](http://www.karlsims.com/rd.html)
- [The Book of Shaders - Reaction Diffusion](https://thebookofshaders.com/14/)
- [Shadertoy - Gray-Scott](https://www.shadertoy.com/view/MsS3Wc)
- [Robert Bridson - Fluid Simulation](https://www.cs.ubc.ca/~rbridson/docs/bridson-siggraph2007-fluids.pdf)
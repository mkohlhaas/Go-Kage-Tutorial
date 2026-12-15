# Contributing to Kage Mastery

Thank you for considering a contribution! This project is a tutorial curriculum — improvements to shaders, documentation, and tooling are all welcome.

## Ways to Contribute

### 🎨 New Shader Effects
- Add `.kage` files to the appropriate week folder
- Follow the existing comment style with `TODO` challenges
- Ensure it runs at 60 FPS on integrated graphics (test at 900×650)
- Add a one-line description to the README gallery table

### 📚 Documentation
- Fix typos, clarify explanations
- Add missing `TODO` challenges
- Improve the [Kage Reference](docs/reference.md)
- Translate docs to other languages

### 🔧 Tooling
- Improve the runner (`cmd/runner/main.go`)
- Add new slider types (color picker, dropdown, etc.)
- Fix hot-reload edge cases
- Add screenshot export (`S` key)

### 🐛 Bug Reports
- Include Go version (`go version`)
- Include GPU / OS info
- Minimal reproduction steps
- Shader compile error output

## Shader Style Guide

### File Header
```glsl
//kage:unit pixels
package main

var Time float
var Mouse vec2
// Custom uniforms here...

// Helper functions first (alphabetical)
func helperName(...) ...
```

### Naming Conventions
- Functions: `camelCase` (`sdCircle`, `calcNormal`, `traceChannel`)
- Constants: `PascalCase` (`Radius`, `BlendK`)
- Uniforms: `PascalCase` (`BaseIOR`, `Dispersion`)
- Local variables: `camelCase` (`uv`, `mouseUV`, `warpStrength`)

### Comments
- **Concept explanations** above major blocks
- **`TODO` challenges** at end of `Fragment` for exercises
- **Physical formulas** in comments for math-heavy shaders

### Performance
- Target 60 FPS at 900×650 on Intel UHD / AMD Vega
- Use `smoothstep` over `if/else`
- Early exit in raymarch loops
- Cache texture reads in variables

## Pull Request Process

1. Fork the repo
2. Create a feature branch: `git checkout -b feat/my-effect`
3. Add your shader(s) and/or docs
4. Test: `go run ./cmd/runner path/to/your.shader.kage`
5. Test chaining: `go run ./cmd/runner week6/raymarch_3d.kage your_effect.kage`
6. Commit with conventional message: `feat: add chromatic aberration post-process`
7. Push and open PR

### PR Checklist
- [ ] Shader compiles without errors
- [ ] Runs at 60 FPS (or documents why not)
- [ ] Has `TODO` exercises for learners
- [ ] Follows naming/style conventions
- [ ] Added to README gallery (if visual effect)
- [ ] Documentation updated (if new concept)

## Adding a New Week

1. Create folder: `07-new-topic/`
2. Add 3-5 `.kage` files with progressive difficulty
3. Create `docs/week7-topic.md` following existing format
4. Update README curriculum table
5. Add quick-start command to README

## Code of Conduct

- Be respectful and inclusive
- Focus on learning and creativity
- Credit sources (Shadertoy, papers, tutorials) in shader comments
- No malicious code, no crypto miners, no tracking

## Questions?

Open a GitHub Discussion or Issue — happy to help!

---

**Remember**: The best shaders come from happy accidents. Break the math on purpose and see what happens! 🎨
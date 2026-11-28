# Copilot Instructions for STA

A retro 2D driving game built in Go with [Ebitengine](https://ebitengine.org/), featuring open-world simulation of cars, NPCs, physics, combat, and economy systems.

## Project Overview

**STA** (working title) is a free-roaming driving game inspired by Grand Theft Auto. The codebase separates simulation logic from rendering:

- **`internal/drive`**: Core simulation layer (physics, city dynamics, NPCs, economy)—zero dependencies on graphics/input libraries. Fully testable in isolation.
- **`internal/game`**: Ebitengine integration layer (rendering, shaders, input, audio, UI). Adapts `drive.Simulation` for display and player interaction.
- **`cmd/sta`**: Game entry point; maximizes window and runs the event loop.

The game runs at 60 FPS (ticks per second). All logic ticks at this frequency; rendering adapts to screen refresh rate via Ebitengine.

## Core Packages and Conventions

### `internal/drive` (Simulation Layer)

Stateless, deterministic simulation. Each subsystem handles one aspect:

- **City and traffic**: `city.go`, `traffic.go` — City geometry, traffic car routing, intersection physics (boxOwner tracking).
- **Player car**: `damage.go`, `repair.go`, `bullets.go` — Damage accumulation, repair mechanics, weapon/ammo systems.
- **NPCs and pedestrians**: `pedestrian.go`, `onfoot.go` — Ped routing, state machines (walk, talk, react to player).
- **Police**: `police.go` — Wanted level, cop chasing, arrest/bounty logic.
- **On-foot gameplay**: `onfoot.go`, `wallet.go` — Weapon selection, aiming, firing, pickup/drop mechanics.
- **World events**: `beach.go`, `sea.go`, `spill_sources.go` — Environmental features (beach spawns, drowning, drink spills).
- **Testing**: Each module has a matching `*_test.go` file. Tests use table-driven patterns and focused assertions; run with `task test`.

### `internal/game` (Rendering and Input)

Ebitengine-specific rendering and input binding:

- **Drawing**: `art.go`, `cars.go`, `hud.go`, `sky.go`, `trees.go`, `vehicles.go` — Asset management, sprite rendering, HUD layout.
- **Shaders**: `.kage` files (`car.kage`, `roof.kage`, `spill.kage`, `light.kage`, `water.kage`) — Custom Kage shaders for effects (lighting, roofs, water).
- **Camera and resolution**: `camera.go`, `resolution.go` — Viewport control and rendering resolution.
- **Events**: `perf.go`, `menu.go`, `repairshop.go`, `gunshop.go` — UI/event systems (menus, shops, performance HUD).
- **Game loop**: `game.go` — Implements Ebitengine's `Game` interface (`Update`, `Draw`, `Layout`).

### Key Types and Patterns

**Input binding**: `drive.Input` struct with throttle, steer, use (action), fire, weapon selection. The game adapter in `game.go` populates this from Ebitengine input state each frame.

**Vehicle model**: `drive.Vehicle` holds position, rotation, speed (signed for reverse). `drive.Impact` records collisions. `drive.Car` is the player's vehicle state.

**Coordinate system**: All positions are in pixels. Origin is top-left. The world wraps horizontally (city is a torus).

**Determinism**: The `drive` package uses `rand.Rand` seeded per simulation; tests can control randomness. `game.Simulation` has deterministic behavior given the same input sequence.

## Build, Test, and Run

Using [Task](https://taskfile.dev/) (Taskfile.yml):

```bash
# Launch the game
task run

# Build for desktop (current platform)
task build

# Build for Windows x64
task build:windows

# Run all tests
task test

# Format Go source
task fmt

# Lint with golangci-lint (requires Go 1.26+)
task lint

# Single test example
go test -mod=readonly ./internal/drive -run TestSimulationTick

# Run a specific package's tests
go test -mod=readonly ./internal/game -v
```

**Linting**: `.golangci.yml` uses `default: standard`. Run `task lint` to check; it enforces Go standard linters (vet, ineffassign, etc.). No pre-commit hooks are configured.

**Coverage**: Not actively tracked; focus on targeted tests for new functionality.

## Development Patterns

### Adding a new subsystem (e.g., shops)

1. **Logic in `internal/drive`**: Create `shops.go`. Add state to `Simulation` struct (e.g., `[]Shop`). Implement update logic in `Simulation.update()` or as a helper called from there.
2. **Tests in `drive`**: Add `shops_test.go` with table-driven tests for state transitions.
3. **Rendering in `internal/game`**: Create `shops.go`. Add draw calls in `game.Draw()`. Add UI state in `Game` struct if needed.
4. **Input binding**: Wire new controls in `game.go`'s input handler (e.g., detect key press → `inp.Use`).

### Physics and Collisions

- **Car-to-world**: Circle-based car (radius ≈ 9px). Collision checks use ray-casting and bounding box tests in `damage.go`. Impacts recorded per collision; multiple impacts per tick are possible.
- **Car-to-car**: Traffic cars use intersection tracking (`boxOwner`). Spatial queries in `traffic.go` resolve conflicts.
- **Pedestrians**: Ped collision uses same circle model. Knockback applied on impact (`pedestrian.go`).

### Rendering Order

In `game.Draw()`:

1. World background (sky, terrain)
2. Sorted sprites (depth-based y-sort for isometric illusion)
3. Particle effects (spills, sparks, light beams)
4. HUD overlay (wallet, wanted level, weapon HUD)

Shaders applied per layer. Light map built per-frame (expensive; avoid frequent changes).

### Shader Development

Kage shaders (HLSL subset) in `.kage` files. Compiled at startup. Changes require rebuild:

```bash
task run  # Will recompile
```

Common patterns:
- **roof.kage**: Multiply incoming light; write to output.
- **water.kage**: Animate with time offset.
- **light.kage**: Composite light map over scene.

## Common Tasks

### Add a new vehicle model/color

1. Add sprite to asset (manual art step; not in repo).
2. Update `drive.VehicleModels` or `drive.VehicleColors` const.
3. Add sprite asset to `game/vehicles.go` sprite map.
4. Test rendering with a new traffic car or player customization.

### Fix a collision bug

1. Check `internal/drive/damage_test.go` for existing impact test cases.
2. Add a table-driven test case reproducing the bug.
3. Debug in `damage.go` or the caller (e.g., `simulation.go` tick logic).
4. Verify with `task test`.

### Optimize rendering

Profile with `perf.go` (press debug key to toggle). Check if bottleneck is:
- Sprite blits (reduce draw calls via batching in `game.go`).
- Shader compute (benchmark with `perf_test.go`).
- Collision checks (profile `damage.go` tick cost).

## Dependencies and Module

- **Go 1.25.0**: Required; specified in `go.mod`.
- **Ebitengine v2.10.6**: Main graphics/input/audio library.
- **Transitive**: ebitengine sub-packages (gomobile, hideconsole, purego, oto) for platform abstraction.

No external simulation libraries; physics/AI are homegrown.

## Important Notes

- **Determinism**: `drive.Simulation` behavior is deterministic given same seed and input. `game.Game` can inject randomness; keep it in `game` layer, not `drive`.
- **No JSON/file persistence**: Simulation state is in-memory only; no save/load implemented yet.
- **Platform differences**: Windows/Linux/Mac builds use different CGO backends via `ebitengine/purego`. Test on target platform if adding system calls.
- **Coordinate wrapping**: City is a torus horizontally; x < 0 or x > width wraps around. Peds and traffic respect this; handle in collision checks.

## Troubleshooting

| Issue | Cause | Fix |
|-------|-------|-----|
| "CGO_ENABLED must be 0" on Windows build | Native lib linking enabled | Use `task build:windows` or set `CGO_ENABLED=0` |
| Shader compile error | Invalid Kage syntax | Review `.kage` file; Kage is strict HLSL subset |
| Test flakes (randomness) | Seed not controlled | Use deterministic seed in test; check `trafficRng` initialization |
| Rendering glitches (z-order) | Sprite sort order wrong | Verify y-coordinate sort in `game.go` draw loop |

## Editor Setup

Go LSP (gopls) is recommended. `.direnv` and `devenv.nix` provide dev environment if using Nix.

## AI Skill: Go Development

Before starting Go development, review the [golang-how-to](https://github.com/samber/cc-skills-golang@golang-how-to) skill guide for best practices and patterns used in this codebase.

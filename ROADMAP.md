# STA Development Roadmap

**Small Theft Auto** is a retro 2D driving game inspired by Grand Theft Auto I & II, built with Go and Ebitengine. This roadmap outlines the current state and planned features.

## Project Status: 🚧 Alpha (Early Playable Build)

**Last Updated:** November 2026

The game has a first playable build with core mechanics implemented. The architecture separates simulation (`internal/drive`) from rendering (`internal/game`), allowing deterministic testing of game logic.

**Interior System MVP:** ✅ **Mostly Complete** (Phases 1-11, 9.3)
- 100+ interior-system tests passing (FOV, doors, transitions, guards, layouts, robbery, rendering, simulation, minimap)
- Guard AI with 5-state machine and patrol routes
- 4 detailed interior layouts (Bank, Store, Bar, Office)
- Robbery mechanics with loot carrying and alarm escalation
- Interior rendering with camera, walls, floors, doors, loot, guards
- Guard simulation layer wired into main tick loop
- Interior minimap showing room layouts, guards, loot, and doors
- Next: Stealth/loud approach mechanics and escape sequences

---

## ✅ Completed Features

### Core Gameplay Loop
- [x] Open-world city generation with streets, buildings, water, and terrain
- [x] Player vehicle control (throttle, steering, reverse)
- [x] Dynamic camera following the player car
- [x] 60 FPS fixed tick rate for deterministic simulation

### Vehicles & Traffic
- [x] Player car with damage states and repair mechanics
- [x] Traffic simulation with AI-driven cars and routing
- [x] Car-to-car collision detection and damage
- [x] Car-to-world collision (buildings, terrain, water)
- [x] Multiple vehicle models and color variations
- [x] Parking system for abandoned vehicles

### On-Foot Gameplay
- [x] Player can exit vehicle and walk around
- [x] Pedestrian AI with routing and state machines
- [x] Weapon system (firearm pickup and drop)
- [x] Firing mechanics (bullets, reload, ammo)
- [x] Bullet physics (range, drop, collision)
- [x] Bullet damage to pedestrians and vehicles

### Police & Law Enforcement
- [x] Wanted level system (1-6 stars)
- [x] Police car spawning and pursuit
- [x] Police firing rounds at player
- [x] Arrest/bounty mechanics
- [x] Wanted level decay over time

### Environmental Features
- [x] Beach with sand physics (slow movement, car trapping)
- [x] Sea water (drowning player, sinking cars)
- [x] River integration with land topology
- [x] Spill effects (from accidents, running over pedestrians)
- [x] Day-night cycle with time progression

### Physics & Damage
- [x] Speed-based collision damage
- [x] Car condition tracking (intact → wrecked → burning → exploded)
- [x] Fire and explosion mechanics
- [x] Blast radius damage to nearby objects
- [x] Chain reactions from nearby explosions
- [x] Vehicle wreck states and player ejection

### Economy
- [x] Wallet/money system
- [x] Money pickups from activities (TODO: detail income sources)
- [x] Money penalties for illegal acts

### UI & HUD
- [x] Wallet display
- [x] Wanted level indicator
- [x] Weapon selection HUD
- [x] Vehicle condition indicator
- [x] Performance metrics (debug HUD)

### Rendering & Graphics
- [x] Sprite-based 2D rendering with isometric perspective
- [x] Kage shader support (custom lighting, roofs, water effects)
- [x] Depth-based sprite sorting for visual depth
- [x] Asset management (sprites, colors, models)
- [x] Multiple screen resolution support

### Testing & Code Quality
- [x] Comprehensive test suite (85+ test cases)
- [x] Table-driven test patterns
- [x] Deterministic simulation testing
- [x] Golangci-lint configuration
- [x] Cross-platform build support (Windows, Linux, macOS)

---

## 🚀 In Progress / Near-Term (Next 1-3 Months)

### Interior Spaces (MVP Priority)
**Design Inspiration:** Hotline Miami-style top-down action with stealth and tactical elements.

- [x] Field of View (FOV) system (Phase 1)
  - [x] Guard vision cones with range and angle
  - [x] FOV affected by obstacles and line-of-sight
  - [x] Detection mechanics (spotted = alarm triggers)
  - [x] Peripheral vision limits and investigation states
- [x] Door system (Phase 2)
  - [x] Door placement and state tracking (open/closed/locked/broken)
  - [x] Door interaction mechanics (open, kick down, shoot, repair)
  - [x] Line-of-sight blocking when closed
  - [x] Destructible doors for loud approach
- [x] Interior location types (Phase 3)
  - [x] Room layouts with fixtures and FOV-blocking walls
  - [x] Guard setup and FOV configuration
  - [x] Loot spawning and collection mechanics
  - [x] MakeBank() and MakeStore() factory functions
- [x] Interior state integration (Phase 4)
  - [x] Transition mechanics (enter/exit buildings via doors) (Phase 5)
  - [x] Guard detection and alarm system
  - [x] Player loot carrying and weight limits
  - [x] Interior rendering layer foundation
- [x] Guard AI (Phase 8)
  - [x] Guard patrol patterns with predictable routes
  - [x] Detection and response (investigate sounds, raise alarm)
  - [x] State machine (Idle→Patrolling→Investigating→Engaging)
  - [x] Firing mechanics and accuracy modeling
  - [x] Noise reaction and alert propagation
- [x] Detailed interior layouts (Phase 6-7)
  - [x] DetailedBank: vault room, security office, main hall with varied loot
  - [x] DetailedStore: backroom, counter, stockroom with retail loot
  - [x] BarInterior: backroom, main floor, vault area with bar loot
  - [x] OfficeInterior: reception, corridor, office with documents/cash
  - [x] Multiple guard positions with realistic FOV (80-200px range)
  - [x] Varied loot distribution by room
  - [x] Strategic entrance/exit door placement
- [x] Robbery mechanics (Phase 9 - Part 1-3)
  - [x] Carry capacity system with weight-based speed penalties
  - [x] LootType enum and loot value/weight calculations
  - [x] AlarmEscalation with guard detection and police response
  - [x] RobberyTrigger system (8 trigger types)
  - [x] EscapeVerification with guard-blocking detection
  - [x] RobberyIntegration tracker for in-progress heists
  - [x] Police arrival timing (200-300 ticks based on trigger type)
  - [x] Loot pickup/drop mechanics with capacity limits
  - [x] Guard AI simulation layer (Phase 9 Part 3)
    - [x] Guard state machine (Idle→Patrolling→Investigating→Alerted→Engaging/Calling)
    - [x] Guard patrol route following
    - [x] Player detection via FOV cone (distance + angle checks)
    - [x] Guard facing direction and accurate movement
    - [x] Alarm escalation on guard detection
    - [x] Integration with Simulation.Step() for active AI
  - [ ] Stealth vs. loud approach (non-lethal vs. combat)
  - [ ] Escape sequence (reach exit with loot)
- [x] Interior rendering (Phase 10)
  - [x] Camera adjustment for indoor spaces (fixed 1.0x zoom)
  - [x] Interior sprite rendering (walls, floors, doors, loot)
  - [x] Guard visualization in interiors
  - [x] Interior-specific HUD (location name, alarm level, guard count, room type)
  - [x] Color tinting based on day/night cycle
  - [x] Integration with Game.Draw() rendering pipeline
  - [ ] Lighting effects in interiors (enhanced depth)
- [ ] Minimap updates (Phase 11)
  - [x] Minimap shows interior layouts
  - [x] FOV cone visualization
  - [x] Guard position and state color-coding
  - [x] Loot item display
  - [x] Door visualization (locked vs open)

### Mission System
- [ ] Mission structure and scripting framework
  - Design mission callback hooks
  - Implement objective tracking
  - Design mission state persistence
- [ ] Story missions (campaign progression)
  - Design initial story arc (incorporate heists/robberies)
  - Create mission dialogue/briefing system
  - Implement mission success/failure conditions
- [ ] Side missions and activities
  - Robbery missions (utilizing interior system)
  - Taxi missions
  - Delivery missions
  - Street racing challenges
  - Stunt challenges

### Shops & Customization
- [ ] Weapons shop (buy/sell firearms, ammo)
  - Rendering in game world
  - Purchase mechanics
  - Inventory system
- [ ] Repair shop (vehicle maintenance)
  - Full repair service
  - Upgrade mechanics (future)
- [ ] Clothing/character customization
  - Character model variety
  - Outfit changes
  - Visual customization persistence
- [ ] Car dealership
  - Buy/sell vehicles
  - Garage system
  - Vehicle storage

### Audio System
- [ ] Background music (ambient/action tracks)
- [ ] Sound effects
  - Engine sounds (vehicle-specific)
  - Gunshots and explosions
  - Impact/collision sounds
  - Pedestrian sounds (voices, footsteps)
- [ ] Audio mixing and volume control
- [ ] Music transitions (calm → chase music)

---

## 🔮 Medium-Term (3-6 Months)

### Save/Load System
- [ ] Game state persistence
  - Save to disk (JSON or binary format)
  - Load game state
  - Multiple save slots
- [ ] Player progress tracking
  - Mission completion
  - Money history
  - Vehicle collection
  - Stats (kills, arrests, etc.)

### Enhanced AI
- [ ] Improved NPC behavior
  - Fleeing from danger
  - Calling police on player
  - Using cover in combat
  - Group dynamics
- [ ] Traffic intelligence
  - Avoid collisions more effectively
  - Respect traffic rules (optional)
  - Emergency vehicles priority routing
- [ ] Police AI improvements
  - Coordinated pursuit tactics
  - Roadblocks
  - Reinforcement waves

### Game Balance & Tuning
- [ ] Difficulty settings
- [ ] Wanted level progression tuning
- [ ] Damage model rebalancing
- [ ] AI difficulty scaling
- [ ] Economy balancing (income/expenses)

### UI/UX Improvements
- [ ] Main menu
  - New game / Load game options
  - Settings screen
  - Credits
- [ ] Pause menu
- [ ] Minimap
- [ ] Mission/objective log
- [ ] Stat tracking screen
- [ ] Settings (volume, resolution, etc.)

### Gameplay Features
- [ ] Stealing & carjacking mechanics
  - Carjacking animation
  - Owner reaction
  - Wanted level increase
- [ ] Interior spaces (stores, homes, hideouts)
  - Transition system (indoor/outdoor)
  - Interior rendering
- [ ] Fast travel (taxi, public transport)
- [ ] Gang system (allies/enemies)
- [ ] Reputation mechanics

### World Expansion
- [ ] Additional map areas
  - Suburbs
  - Industrial zones
  - Downtown districts
- [ ] Landmarks and points of interest
- [ ] Dynamic world events
  - Random accidents
  - Street crimes
  - Police chases

---

## 💡 Long-Term Vision (6+ Months)

### Campaign & Story
- [ ] Multi-chapter story campaign
- [ ] Character development arc
- [ ] Cinematic sequences/cutscenes
- [ ] Dialogue system with branching conversations
- [ ] Antagonists and rival characters

### Advanced Gameplay
- [ ] Heist missions (multi-stage planning)
- [ ] Gang warfare mechanics
- [ ] Territory control system
- [ ] Bounty hunting
- [ ] Undercover mechanics
- [ ] Vehicle upgrades (speed, armor, weapons)

### Multiplayer (Speculative)
- [ ] Local co-op (split-screen)
- [ ] Network multiplayer (if demand is high)
- [ ] Competitive modes
- [ ] Cooperative missions

### Polish & Performance
- [ ] Performance profiling and optimization
- [ ] Memory usage reduction
- [ ] Loading time optimization
- [ ] Graphics quality settings (scaling)
- [ ] Accessibility features
  - Colorblind modes
  - Difficulty options
  - Control remapping

### Distribution & Publishing
- [ ] Release on game platforms (itch.io)
- [ ] Platform-specific optimizations
- [ ] Release notes and version tracking
- [ ] Community feedback integration

---

## 📋 Ongoing Tasks & Maintenance

### Code Quality
- [ ] Maintain test coverage (target: core mechanics >85%)
- [ ] Regular linting and code reviews
- [ ] Refactor complex modules as needed
- [ ] Documentation updates

### Dependencies
- [ ] Monitor Ebitengine updates
- [ ] Keep Go version current (target: latest stable)
- [ ] Security vulnerability scanning

### Community
- [ ] GitHub issues triage
- [ ] Community contributions review
- [ ] Feedback integration

---

## 🎯 Key Milestones

| Milestone | Target | Criteria |
|-----------|--------|----------|
| **Alpha v0.1** | Now | First playable build ✅ |
| **Alpha v0.2** | Jan 2027 | Interior system + Robbery MVP + Shops |
| **Beta v0.5** | Mar 2027 | Story campaign + Mission system + Save/Load |
| **RC v0.9** | Jun 2027 | Performance optimized + content complete |
| **v1.0 Release** | Sep 2027 | Full game with 1-2 campaign hours |

---

## 🛠️ Technical Debt & Improvements

### Architecture
- [ ] Consider dependency injection framework (google/wire) for game initialization
- [ ] Decouple simulation logging from drive layer
- [ ] Consider event bus for simulation communication

### Performance
- [ ] Profile sprite rendering pipeline
- [ ] Optimize collision detection (spatial hashing if needed)
- [ ] Consider object pooling for bullets/particles
- [ ] Shader compilation caching

### Testing
- [ ] Add integration tests (game layer + drive layer)
- [ ] Property-based testing for physics
- [ ] Performance regression tests
- [ ] Add visual regression tests for rendering

---

## 🚫 Out of Scope (For Now)

- Mod support (may revisit)
- Procedural level generation (hand-crafted world preferred)
- VR support
- Console ports (focus on desktop initially)
- 3D graphics (staying 2D)

---

## Contributing

This roadmap is a living document. Contributions and feedback are welcome! Please:
1. Open an issue to discuss major features
2. Check the roadmap before starting work
3. Keep commits focused and well-tested
4. Update this roadmap when plans change

---

## References

- **Tech Stack**: Go 1.25.0, Ebitengine v2.10.6
- **Build System**: Task (Taskfile.yml)
- **Testing**: Go standard library testing
- **Code Quality**: golangci-lint v2.15.0
- **Architecture**: See CLAUDE.md for detailed design notes

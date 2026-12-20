# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **Base-color textures for materials** — `NewTexture(image.Image, ...TextureOption)` builds a CPU-side `Texture`, with `WithMagFilter`, `WithMinFilter` and `WithUVAddressMode` options; `WithBaseColorTexture` sets it on `BasicMaterial` and `StandardMaterial`, and `Material` gains `BaseColorTexture() *Texture`. Both built-in shaders sample the texture and multiply it by the material colour; a material without a texture samples an internal 1×1 white texture. Textures upload as `RGBA8UnormSrgb` and stay cached for the lifetime of the renderer (released in `Renderer.Release`). Contributed by @FDUTCH (#39).

### Changed
- **`Material` interface gains `BaseColorTexture() *Texture`** — a breaking addition for code implementing `Material` outside g3d: custom implementations must add the method (returning `nil` when there is no texture). Pre-v1.0 breaking change.
- **Examples moved to the v0.1.15 stack** — hello-cube, gopher, fullscreen-overlay and viewport3d now build with g3d v0.1.15; the rest of the chain is unchanged (gogpu v0.56.5, gg v0.52.14 for fullscreen-overlay and viewport3d, ui v0.1.59 for viewport3d, gpucontext v0.32.3, wgpu v0.35.14, gputypes v0.9.3, indirect goffi v0.6.10, webgpu v0.6.3, naga v0.22.11).

## [0.1.15] - 2026-12-20

### Changed
- **deps:** wgpu v0.35.12 → v0.35.14, indirect naga v0.22.9 → v0.22.11, webgpu v0.6.2 → v0.6.3 and golang.org/x/sys v0.47.0 → v0.51.0; goffi v0.6.10, gpucontext v0.32.3 and gputypes v0.9.3 unchanged. wgpu v0.35.13 and v0.35.14 are PATCHes with no public API change: v0.35.13 adds SPIR-V shader modules on Metal, GLES and DX12 (#523, by @samyfodil) and keeps queue order for writes into host-writable textures on Metal with fail-closed completion tracking (#522, by @samyfodil); v0.35.14 moves to naga v0.22.11 and webgpu v0.6.3. naga v0.22.10 fixes MSL: an entry point takes only the globals it names or refers to (#291), scalar `distance`/`length` are written as `metal::abs` (#290) and fixed-size array elements are padded to the array's stride (#292); it also reads `GLSL.std.450` S/U instructions with the instruction's signedness (#293) — all by @samyfodil. **Breaking WGSL input in naga v0.22.11 (Rust naga parity):** `f64` and the `lf` suffix now require `enable wgpu_f64;` — migration: add `enable wgpu_f64;` at the top of a shader that uses `f64` or `lf`; g3d's built-in shaders use neither. webgpu v0.6.3 raises `golang.org/x/sys` to v0.51.0 (whose `go.mod` requires Go 1.26.0, covered by g3d's Go 1.27 floor). g3d's rendering behaviour and public API are unchanged.
- **Examples moved to the v0.1.14 stack and the current dependencies** — hello-cube, gopher, fullscreen-overlay and viewport3d build with g3d v0.1.14, gogpu v0.56.5, gg v0.52.14 (fullscreen-overlay, viewport3d), ui v0.1.59 (viewport3d), gpucontext v0.32.3, wgpu v0.35.14 and gputypes v0.9.3, with indirect goffi v0.6.10, webgpu v0.6.3 and naga v0.22.11 (as each needs them). They move to this release in a follow-up update.

## [0.1.14] - 2026-12-16

### Changed
- **deps:** wgpu v0.35.9 → v0.35.12, indirect goffi v0.6.9 → v0.6.10 and webgpu v0.6.1 → v0.6.2; naga v0.22.9, gpucontext v0.32.3 and gputypes v0.9.3 stay at the versions wgpu v0.35.12 pins. wgpu v0.35.10, v0.35.11 and v0.35.12 are three PATCHes with no public API change: Metal uploads `_buffer_sizes` only for an entry point that reads a runtime-sized array (#484, by @cssbruno) and releases its present command buffer after commit, so one `MTLCommandBuffer` no longer leaks per presented frame (#460, reported by @Inmovilizame); the software backend runs the fragment shader of vertex-buffer draws that write no `@location` output and fills missing vertex components from `(0, 0, 0, 1)` (#517, by @samyfodil); GLES `CopyTextureToBuffer` writes the copied rows into the GL buffer as well as its CPU shadow (#518, by @samyfodil); Metal point-list pipelines draw points at one pixel (#521, by @samyfodil). goffi v0.6.10 (requires Go 1.27 or newer, already g3d's floor) aligns small composite and HFA arguments per target ABI on arm64, keeps Windows arm64 variadic calls out of the vector registers, pools by-reference struct copies on Windows amd64/arm64 and keeps System V amd64 argument-block refills in inline stack words (#158 by @cssbruno; #159, #161 by @samyfodil); webgpu v0.6.2 raises its goffi requirement to v0.6.10 (the `-tags rust` build only). g3d's rendering behaviour and public API are unchanged.
- **Examples moved to the v0.1.13 stack** — hello-cube, gopher and fullscreen-overlay build with g3d v0.1.13, gogpu v0.56.2, gg v0.52.10, gpucontext v0.32.3, wgpu v0.35.10 and gputypes v0.9.3 (as each needs them); fullscreen-overlay's key handler follows gpucontext v0.32.3's `EventSource.OnKeyPress(func(gpucontext.KeyEvent))`. viewport3d builds with g3d v0.1.13, gg v0.52.11, gogpu v0.56.4, ui v0.1.58, gpucontext v0.32.3 and wgpu v0.35.12 (gputypes v0.9.3; indirect goffi v0.6.10, webgpu v0.6.2, naga v0.22.9) — ui v0.1.58 is the release that adapts to gpucontext v0.32.3's key-event callbacks (v0.1.57 still used the old signature).

## [0.1.13] - 2026-12-15

### Changed
- Requires Go 1.27 or newer (was Go 1.25). **Go floor raised to 1.27** (`go.mod` `go 1.27.0`; the four nested example modules and `tools` too): the go line follows the support window N/N−1 — Go 1.25 has reached end of life and Go 1.26's support ends around February 2027, so one supported version keeps the test matrix honest. The root module moves on to wgpu v0.35.9, gpucontext v0.32.3 and gputypes v0.9.3 (indirect naga v0.22.9, goffi v0.6.9, webgpu v0.6.1; `golang.org/x/sys` stays v0.47.0); gpucontext v0.32.3 adds `KeyEvent.LayoutText` and reworks the key-event callbacks, not used by g3d. The four example modules keep their current released stack and move to this one in a follow-up PR after this release. CI reads the floor from `go.mod` with `GOTOOLCHAIN=local` everywhere, the test suite runs on the `stable` alias alongside a `test-minimum` job on the go line, and a `readme-parity` job keeps the README requirements line in sync with `go.mod`. **One note for modules combining g3d with wgpu v0.35+:** this is the first release whose tests build against wgpu v0.35 — the test doubles moved to `wgputest` (#61) after v0.1.12, so a module still pinning g3d v0.1.12 cannot `go mod tidy` together with wgpu v0.35+ (tidy resolves the tests of the packages it imports, and v0.1.12's tests import the removed `wgpu/hal/software` and `wgpu/hal/noop`). Upgrade to this release. PATCH-level: a go-line raise is not a version event of its own.
- **deps:** wgpu v0.34.9 → v0.35.9, gpucontext v0.31.3 → v0.32.3, gputypes v0.8.2 → v0.9.3; indirect naga v0.21.4 → v0.22.9, goffi v0.6.8 → v0.6.9, webgpu v0.5.5 → v0.6.1. wgpu v0.35.0 completes ADR-070: the implementation moves under `internal/` and only the thin `hal` package and `wgputest` stay public — g3d imports neither `wgpu/core` nor `wgpu/hal`, and its `wgputest` usage is unchanged. v0.35.1–v0.35.6 add device-lost/uncaptured-error callbacks and `PopErrorScope` on every build (zero call sites in g3d), `(*Adapter).Identity()`, public `Instance.EnumerateAdapters`, `ErrSurfaceZeroArea`, a software-backend 4-sample colour MSAA path and Metal fixes; v0.35.7 brings naga v0.22.8, v0.35.8 fixes a Metal completion-block registry leak (#475), and v0.35.9 fixes DX12 `WriteTexture` staging alignment when the staging offset is not a multiple of 512 (#510). wgpu v0.34.11 compiles for 32-bit again, so CI gains a `linux/386` build leg; it is build-only because goffi ships no 386 syscall files, which wgpu's software backend (reached by g3d's tests) needs. wgpu v0.34.14 registers the platform hardware backends by default and adds the `wgputest` test seam. g3d's rendering behaviour and public API are unchanged. **g3d on wgpu v0.35 requires gg v0.52.8 or newer**: gg v0.52.7 and older import `wgpu/core`, removed in wgpu v0.35, so a module combining this g3d with them does not resolve; gg v0.52.8 + gogpu v0.56.0 build together with this release (ecosystem-verified 2026-11-28)
- **Tests use the public `wgputest` seam** — the three test files that reached into `wgpu/hal` now use `wgputest.NewNoopDevice` with its recorder (buffer creations by label, buffer binds, draw arguments, submit counts) and `wgputest.NewSoftwareDevice` for the pixel-exact software tests; the CPU-adapter fallback check stays on the public instance API. g3d no longer imports `wgpu/hal`, which wgpu v0.35.0 requires when `hal` moves under `internal/`. The software tests also stop going through the default instance, which on v0.34.14 enumerates the platform adapters first: the root package's tests went from 68.7 s to 2.1 s locally
- **Examples build with the current releases again** — every example module moves to g3d v0.1.12, gogpu v0.54.1, gg v0.52.6 and ui v0.1.55 (as each needs them), so `go run` in `examples/*` works outside the workspace. This resolves the v0.1.12 known issue about the examples pinning previous releases.

## [0.1.12] - 2026-11-08

### Fixed
- **Build failure next to gogpu v0.54.0** — g3d v0.1.11 did not compile in a module that also uses gogpu v0.54.0: Go's version selection picks wgpu v0.34.x there, whose `Draw`/`DrawIndexed` take a struct argument (`too many arguments in call to rp.Draw`). This release builds against wgpu v0.34.9 and works with current gogpu
- **Alpha-masked materials on the software backend** — fragments of an `AlphaModeMask` material below the cutoff were not discarded on wgpu's software adapter: they wrote black and depth, hiding whatever was behind them. Fixed by the wgpu v0.34.7 update; a new test renders a masked box in front of an opaque one on the software backend and checks that the back box shows through

### Changed
- **deps:** wgpu v0.33.0 → v0.34.9, gpucontext v0.31.2 → v0.31.3, gputypes v0.7.0 → v0.8.2; indirect naga v0.19.0 → v0.21.4, goffi v0.6.3 → v0.6.8. naga v0.21.3 fixes [GHSA-887q-cf99-367r](https://github.com/gogpu/naga/security/advisories/GHSA-887q-cf99-367r) (stack overflow in the WGSL parser); g3d only compiles its own built-in shaders, so it was not reachable through g3d, and the update keeps vulnerability scanners clean
- **wgpu v0.34 struct-param draw API** — `Draw`/`DrawIndexed` calls now pass `gputypes.DrawArgs` / `gputypes.DrawIndexedArgs` (wgpu ADR-072); no change to g3d's public API
- **.gitignore** aligned with the ecosystem standard: private `.pm/`, `*.wasm`, `*.prof`, `coverage.*`, `.env.*`, and root-level example binaries

### Known issues
- **Examples still pin the previous releases.** The example modules under `examples/` keep g3d v0.1.11 and the gogpu, gg and ui versions they were built with, because the current gg and ui releases do not build on wgpu v0.34 yet. They move to this release once gg and ui ship versions that do. Your own module is not affected: depend on g3d v0.1.12 with gogpu v0.54.0 or later

## [0.1.11] - 2026-10-30

### Fixed
- **Sphere rendered inside-out** — `NewSphereGeometry` generated a mirrored sphere (missing negative x versus three.js `SphereGeometry`), so its triangles were clockwise seen from outside: back-face culling removed the outer surface and the inside of the far hemisphere showed through, with wrong lighting; `WithDoubleSided(true)` showed the artifacts reported in [#46](https://github.com/gogpu/g3d/issues/46). The sphere now matches three.js: counter-clockwise front faces and `u` running left to right on the outer surface (reported by [@maugre](https://github.com/maugre))
- **CPU adapters refused** — `NewRenderer` rejected any adapter of type CPU, which blocked Vulkan drivers that run on the CPU (lavapipe, llvmpipe) and wgpu's own software backend, g3d's intended fallback for CI and headless use. g3d now renders on whatever device it is given; requiring a hardware adapter is the application's choice when it creates the device, as in Rust wgpu and Bevy ([#47](https://github.com/gogpu/g3d/issues/47), reported by [@maugre](https://github.com/maugre)). This change was planned for the upcoming backend-registration update and ships early because it blocks users today. A new test renders a sphere on the software backend and checks the pixels
- **Plane texture coordinates flipped** — `NewPlaneGeometry` used a bottom-up `v`, unlike the box and sphere; it now uses the WebGPU/glTF convention (`v = 0` at the image's top row), so a texture seen from above is not mirrored. **Behaviour change:** code that flipped `v` to compensate for the old plane UVs must drop that flip

## [0.1.10] - 2026-08-30

### Fixed
- **Stencil operations for depth-only formats** — configure `StencilLoadOp`/`StencilStoreOp` based on depth format: `Undefined` + `StencilReadOnly: true` for `Depth24Plus` (no stencil aspect), normal stencil ops for `Depth24PlusStencil8` and `Depth32FloatStencil8`. Fixes WebGPU browser validation rejection ([#38](https://github.com/gogpu/g3d/pull/38), contributed by [@tarmo888](https://github.com/tarmo888))
- **Writable mapped-range API** — migrated `createVertexBuffer`/`createIndexBuffer` from `Bytes()` to `BytesMut()` + `Flush()` for cross-backend compatibility (browser backend requires explicit flush) ([#38](https://github.com/gogpu/g3d/pull/38), contributed by [@tarmo888](https://github.com/tarmo888))

### Changed
- **deps:** wgpu v0.31.4 → v0.33.0, gpucontext v0.28.0 → v0.31.2, gputypes v0.5.2 → v0.7.0, naga v0.18.0 → v0.19.0
- **deps:** removed stale `gogpu` direct dependency (g3d only depends down: wgpu, gpucontext, gputypes)

## [0.1.9] - 2026-08-14

### Added
- **gopher example** — 3D Go Gopher mascot assembled from basic primitives (spheres + boxes), demonstrating hierarchical scene graph with `Group`, multiple PBR materials, 3-light setup, and `dt`-based rotation animation

### Changed
- **deps:** wgpu v0.31.2 → v0.31.4, gpucontext v0.27.0 → v0.28.0

## [0.1.8] - 2026-08-11

### Fixed
- **Duplicate ambient lights** — `collectAmbientLights` redundantly scanned direct children after `TraverseVisible` already discovered them, causing double ambient contribution ([#26](https://github.com/gogpu/g3d/pull/26))
- **Non-indexed geometry rendering** — `recordDrawCall` unconditionally called `DrawIndexed`, now branches to `Draw` when `Indices()` returns nil/empty ([#31](https://github.com/gogpu/g3d/pull/31))
- **LookAt with parallel up vectors** — `Mat4LookAt` produced NaN/Inf when camera looked directly along the up vector (top-down/bottom-up views), now falls back to perpendicular axis ([#29](https://github.com/gogpu/g3d/pull/29))
- **Stale matrices after direct transform edits** — public field mutation (`node.Position.X = 10`) bypassed dirty flags, now detected via transform snapshots on every matrix read ([#27](https://github.com/gogpu/g3d/pull/27))
- **Directional light distorted by scale** — `Direction()` extracted quaternion from world matrix including scale, now composes quaternions directly via `worldRotation()` ([#28](https://github.com/gogpu/g3d/pull/28))

### Changed
- **deps:** wgpu v0.31.0 → v0.31.2, gputypes v0.5.1 → v0.5.2
- **deps (examples):** gogpu v0.52.1, gg v0.52.2, gpucontext v0.27.0, ui v0.1.53, wgpu v0.31.2

## [0.1.7] - 2026-08-10

### Changed
- **Damage source registration** (ADR-065) — migrated from `SetDamageRects` + `MarkExternalContent` to `RegisterDamageSource` + `MarkPreserveContent`. g3d registers as named damage source ("g3d"), reports full-viewport damage each frame. Compositor unions all sources at present time.
- **deps:** gpucontext v0.24.0 → v0.27.0 (SurfaceCompositor, DamageSource interfaces), wgpu v0.30.37 → v0.31.0 (core resource tracker, inline present barrier)

## [0.1.6] - 2026-08-07

### Changed
- **deps:** wgpu v0.30.36 → v0.30.37 (Vulkan present layout alignment — `COLOR_ATTACHMENT_OPTIMAL` instead of `PRESENT_SRC_KHR` for intermediate render passes, fixes TBDR glitch on Asahi Linux [#22](https://github.com/gogpu/g3d/issues/22))
- **deps:** examples updated to gogpu v0.50.2, gg v0.50.14, ui v0.1.51

## [0.1.5] - 2026-08-06

### Fixed
- **fullscreen-overlay Vulkan present race** — switched example from `Render()` (own encoder + submit) to `RenderTo()` + shared framework encoder, eliminating a dual-submit race on TBDR GPUs (Apple Silicon via Mesa Asahi). Screen capture showed correct buffer, but physical display showed stale frames due to present semaphore consumed by first submit only ([#22](https://github.com/gogpu/g3d/issues/22))

### Changed
- **deps:** wgpu v0.30.34 → v0.30.36 (Vulkan accumulated present semaphores — multi-submit sync fix)

## [0.1.4] - 2026-08-02

### Added
- **fullscreen-overlay example** — g3d + gg compositing: rotating PBR cube with 2D HUD overlay (title, FPS counter, crosshair, status bar). Demonstrates enterprise multi-pass rendering: g3d pass (LoadOp::Clear + depth) → MarkExternalContent → gg pass (LoadOp::Load + alpha blend)

### Fixed
- **GPU buffer lifecycle** — uniform buffers (frame, object, material) were released via `defer` before async `queue.Submit()` completed on GPU, causing "command buffer references released buffer" errors. Replaced per-frame MappedAtCreation+Release with persistent buffers + `queue.WriteBuffer()` following gg's enterprise pattern. Geometry buffers cached by identity. Bind groups deferred-released next frame

### Changed
- **viewport3d example:** `ui/core/viewport3d` → `ui/core/gpuview` (follow ui rename)
- **deps:** wgpu v0.30.29 → v0.30.34, gpucontext v0.23.0 → v0.24.0, naga v0.17.16 → v0.18.0, goffi v0.6.2 → v0.6.3

## [0.1.3] - 2026-07-28

### Added

- **`Renderer.RenderTo`** — record g3d render passes into a caller-owned `wgpu.CommandEncoder` without finishing or submitting, enabling one-submit composition with 2D overlays and other renderers ([#12](https://github.com/gogpu/g3d/pull/12))
- **viewport3d example** — g3d + ui integration: rotating PBR cube rendered by g3d inside a Viewport3D ui widget with Material 3 theme and UI controls ([#10](https://github.com/gogpu/g3d/pull/10))

### Fixed
- **hello-cube smooth animation** — added `WithContinuousRender(true)` for 60fps game-loop rendering instead of event-driven IDLE mode ([#11](https://github.com/gogpu/g3d/pull/11))

### Changed
- **deps:** wgpu v0.30.23 → v0.30.27, gpucontext v0.21.1 → v0.23.0

## [0.1.2] - 2026-07-26

### Fixed
- **Metal shader compilation** — naga v0.17.16 fixes `writeSwizzle` parenthesization for binary expressions (`(mat4 * vec4).xyz`). Fixes [#7](https://github.com/gogpu/g3d/issues/7).

### Changed
- **deps:** wgpu v0.30.2 → v0.30.23, naga v0.17.15 → v0.17.16, gpucontext v0.21.0 → v0.21.1, gputypes v0.5.0 → v0.5.1, goffi v0.5.5 → v0.6.2, webgpu v0.5.2 → v0.5.4

## [0.1.1] - 2026-06-14

### Fixed
- **gpucontext v0.21+ compatibility** — `Device`/`Adapter` changed from interface to opaque struct (ADR-018). Fixed nil checks (`IsNil()`) and type assertions (`wgpu.DeviceFromHandle()`/`wgpu.AdapterFromHandle()`). Fixes [#3](https://github.com/gogpu/g3d/issues/3).

### Changed
- **deps:** wgpu v0.29.15 → v0.30.2, gpucontext v0.19.0 → v0.21.0, goffi v0.5.3 → v0.5.5

## [0.1.0] - 2026-05-21

### Added

**Math Types**
- `Vec2`, `Vec3`, `Vec4` — 2D/3D/4D vectors with full arithmetic (Add, Sub, Scale, Dot, Cross, Normalize, Lerp)
- `Mat4` — 4x4 column-major matrix (Identity, Translate, Scale, Rotate, Perspective, Ortho, LookAt, Inverse, Mul)
- `Quat` — quaternion rotation (FromAxisAngle, FromEuler, Slerp, RotateVec3, ToMat4)
- `Euler` — human-readable rotation in radians
- `Frustum` — 6-plane frustum with AABB intersection test
- `AABB` — axis-aligned bounding box with Arvo transform
- `Color` — RGBA float32 with named constants (White, Black, Red, etc.)
- WebGPU clip space Z [0,1] in all projection matrices

**Scene Graph**
- `Node` — base scene graph type with Position/Rotation/Scale, dirty flag propagation
- `Scene` — root node with Traverse, TraverseVisible, UpdateWorldTransforms
- `Group` — empty transform container
- `Mesh` — renderable combining Geometry + Material
- Parent-child hierarchy with world matrix propagation

**Cameras**
- `Camera` interface with ViewMatrix, ProjectionMatrix, Frustum
- `PerspectiveCamera` — FOV (degrees API), aspect ratio, clip planes
- `OrthographicCamera` — bounds-based projection

**Lights**
- `Light` interface with LightKind enum
- `AmbientLight` — uniform color illumination
- `DirectionalLight` — parallel light with direction from scene graph rotation
- `LightUniform` — 32-byte GPU struct matching WGSL layout

**Materials**
- `Material` interface with ShaderID, RenderBucket, UniformData
- `BasicMaterial` — unlit solid color (16-byte uniform)
- `StandardMaterial` — PBR metallic-roughness with Blinn-Phong shading (32-byte uniform)
- `AlphaMode` — Opaque, Mask, Blend
- `RenderBucket` — Background, Opaque, Transmissive, Transparent (4-bucket Three.js pattern)
- Functional options: WithColor, WithMetallic, WithRoughness, WithEmissive, etc.

**Geometry**
- `Geometry` interface with Vertices, Indices, VertexCount, BoundingBox
- `BoxGeometry` — 24 vertices, 36 indices, outward normals, [0,1] UVs
- `SphereGeometry` — UV sphere with configurable segments, pole handling
- `PlaneGeometry` — XZ plane, +Y normal
- `BufferGeometry` — custom vertex data
- Standard vertex layout: position(vec3) + normal(vec3) + uv(vec2) = 32 bytes

**Forward Renderer**
- `Renderer` with DeviceProvider integration (gogpu) and standalone mode
- 4-bucket render list with 3-key opaque sort (PipelineKey → MaterialID → Distance)
- Pipeline cache with lazy creation
- Shader cache with embedded WGSL (basic + standard Blinn-Phong)
- Per-frame uniform upload via MappedAtCreation (WebGPU compliant)
- Depth24Plus depth buffer
- Frustum culling during scene traversal

**WGSL Shaders**
- `basic.wgsl` — unlit vertex + fragment shader
- `standard.wgsl` — Blinn-Phong lit shader with ambient + directional lights

**Infrastructure**
- GitHub Actions CI (build + test + lint + formatting + deps, 3 platforms)
- golangci-lint v2 configuration with enterprise linter set
- Codecov configuration with GPU code exclusions

**Example**
- `examples/hello-cube/` — rotating lit cube demonstrating full g3d API

[Unreleased]: https://github.com/gogpu/g3d/compare/v0.1.15...HEAD
[0.1.15]: https://github.com/gogpu/g3d/compare/v0.1.14...v0.1.15
[0.1.14]: https://github.com/gogpu/g3d/compare/v0.1.13...v0.1.14
[0.1.13]: https://github.com/gogpu/g3d/compare/v0.1.12...v0.1.13
[0.1.12]: https://github.com/gogpu/g3d/compare/v0.1.11...v0.1.12
[0.1.11]: https://github.com/gogpu/g3d/compare/v0.1.10...v0.1.11
[0.1.10]: https://github.com/gogpu/g3d/compare/v0.1.9...v0.1.10
[0.1.9]: https://github.com/gogpu/g3d/compare/v0.1.8...v0.1.9
[0.1.8]: https://github.com/gogpu/g3d/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/gogpu/g3d/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/gogpu/g3d/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/gogpu/g3d/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/gogpu/g3d/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/gogpu/g3d/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/gogpu/g3d/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/gogpu/g3d/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/gogpu/g3d/releases/tag/v0.1.0

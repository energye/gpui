//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

// Package gpu is the root of the GPU stack. It holds no code; the tree is:
//
//	gpu/hal      — the only abstraction layer (interfaces + noop backend)
//	gpu/types    — shared WebGPU-style types
//	gpu/context  — device bridge shared with the ecosystem
//	gpu/webgpu   — native backend facade (over gpu/rwgpu; Web via internal/browser)
//	gpu/rwgpu    — wgpu-native purego FFI bindings (package wgpu)
//	gpu/gwgpu    — self-maintained backend family (gles / metal / ffishim)
//	gpu/shader   — the WGSL→IR→GLSL/MSL translator
//
// Call direction is one-way: ui → render → gpu (hal/interfaces), never
// backwards; enforced by depcheck tests (P2.5 分层约束).

// # Conversion layer (single source of truth)
//
// Backends do not each invent their own enum mapping:
//
//   - gpu/types is the canonical enum/type source (WebGPU JS numbering).
//   - gpu/rwgpu/convert.go maps gpu/types enums onto wgpu-native v29 wire
//     values (BindingNotUsed=0 shift, VertexFormat gap, PrimitiveTopology /
//     FrontFace / CullMode offsets). rwgpu aliases shared enums in
//     gputypes_aliases.go instead of redefining them.
//   - gpu/webgpu/device_convert.go converts hal descriptors to rwgpu
//     descriptors; enum fields are type aliases so only struct layout is
//     converted. Browser (js/wasm) maps enums to WebGPU JS strings once in
//     gpu/webgpu/internal/browser/convert_enums.go.
//   - gpu/gwgpu/{gles,metal} map gpu/types enums to GL/Metal constants in
//     their backend conversion files (command_execute.go, sampler.go,
//     device_shared.go; metal/conv.go). Same enum is mapped in one place per
//     target API, never twice inside one backend.
//
// Cross-backend equivalence is pinned by gpu/conversion_equivalence_test.go.

package gpu

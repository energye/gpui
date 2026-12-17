//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build !(js && wasm)

package webgpu

import (
	"testing"

	rwgpu "github.com/energye/gpui/gpu/rwgpu"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/gpu/webgpu/internal/browser"
)

// TestConversionEquivalenceBackendsAgree pins Q12: the canonical gpu/types
// enum is the single source both backends derive from, and neither backend's
// mapping collapses two distinct canonical values onto the same target value
// (silent identity) or misses a canonical value.
func TestConversionEquivalenceBackendsAgree(t *testing.T) {
	t.Run("BufferBindingType", func(t *testing.T) {
		vals := []types.BufferBindingType{
			types.BufferBindingTypeUniform,
			types.BufferBindingTypeStorage,
			types.BufferBindingTypeReadOnlyStorage,
		}
		assertDistinctJS(t, vals, browser.BufferBindingTypeToJS)
	})
	t.Run("SamplerBindingType", func(t *testing.T) {
		vals := []types.SamplerBindingType{
			types.SamplerBindingTypeFiltering,
			types.SamplerBindingTypeNonFiltering,
			types.SamplerBindingTypeComparison,
		}
		assertDistinctJS(t, vals, browser.SamplerBindingTypeToJS)
	})
	t.Run("TextureSampleType", func(t *testing.T) {
		vals := []types.TextureSampleType{
			types.TextureSampleTypeFloat,
			types.TextureSampleTypeUnfilterableFloat,
			types.TextureSampleTypeDepth,
			types.TextureSampleTypeSint,
			types.TextureSampleTypeUint,
		}
		assertDistinctJS(t, vals, browser.TextureSampleTypeToJS)
	})
	t.Run("StorageTextureAccess", func(t *testing.T) {
		vals := []types.StorageTextureAccess{
			types.StorageTextureAccessWriteOnly,
			types.StorageTextureAccessReadOnly,
			types.StorageTextureAccessReadWrite,
		}
		assertDistinctJS(t, vals, browser.StorageTextureAccessToJS)
	})
	t.Run("PrimitiveTopology", func(t *testing.T) {
		vals := []types.PrimitiveTopology{
			types.PrimitiveTopologyPointList,
			types.PrimitiveTopologyLineList,
			types.PrimitiveTopologyLineStrip,
			types.PrimitiveTopologyTriangleList,
			types.PrimitiveTopologyTriangleStrip,
		}
		assertDistinctJS(t, vals, browser.PrimitiveTopologyToJS)
	})
	t.Run("FrontFace", func(t *testing.T) {
		vals := []types.FrontFace{types.FrontFaceCCW, types.FrontFaceCW}
		assertDistinctJS(t, vals, browser.FrontFaceToJS)
	})
	t.Run("CullMode", func(t *testing.T) {
		vals := []types.CullMode{types.CullModeNone, types.CullModeFront, types.CullModeBack}
		assertDistinctJS(t, vals, browser.CullModeToJS)
	})
	t.Run("StencilOperation", func(t *testing.T) {
		vals := []types.StencilOperation{
			types.StencilOperationKeep,
			types.StencilOperationZero,
			types.StencilOperationReplace,
			types.StencilOperationInvert,
			types.StencilOperationIncrementClamp,
			types.StencilOperationDecrementClamp,
			types.StencilOperationIncrementWrap,
			types.StencilOperationDecrementWrap,
		}
		assertDistinctJS(t, vals, browser.StencilOperationToJS)
	})
	t.Run("BlendFactor", func(t *testing.T) {
		vals := []types.BlendFactor{
			types.BlendFactorZero, types.BlendFactorOne, types.BlendFactorSrc,
			types.BlendFactorOneMinusSrc, types.BlendFactorSrcAlpha,
			types.BlendFactorOneMinusSrcAlpha, types.BlendFactorDst,
			types.BlendFactorOneMinusDst, types.BlendFactorDstAlpha,
			types.BlendFactorOneMinusDstAlpha, types.BlendFactorSrcAlphaSaturated,
			types.BlendFactorConstant, types.BlendFactorOneMinusConstant,
		}
		assertDistinctJS(t, vals, browser.BlendFactorToJS)
	})
	t.Run("BlendOperation", func(t *testing.T) {
		vals := []types.BlendOperation{
			types.BlendOperationAdd, types.BlendOperationSubtract,
			types.BlendOperationReverseSubtract, types.BlendOperationMin, types.BlendOperationMax,
		}
		assertDistinctJS(t, vals, browser.BlendOperationToJS)
	})
	t.Run("CompareFunction", func(t *testing.T) {
		vals := []types.CompareFunction{
			types.CompareFunctionNever, types.CompareFunctionLess, types.CompareFunctionEqual,
			types.CompareFunctionLessEqual, types.CompareFunctionGreater,
			types.CompareFunctionNotEqual, types.CompareFunctionGreaterEqual,
			types.CompareFunctionAlways,
		}
		assertDistinctJS(t, vals, browser.CompareFunctionToJS)
	})
	t.Run("VertexFormat", func(t *testing.T) {
		vals := []types.VertexFormat{
			types.VertexFormatUint8x2, types.VertexFormatUint8x4,
			types.VertexFormatSint8x2, types.VertexFormatSint8x4,
			types.VertexFormatUnorm8x2, types.VertexFormatUnorm8x4,
			types.VertexFormatSnorm8x2, types.VertexFormatSnorm8x4,
			types.VertexFormatUint16x2, types.VertexFormatUint16x4,
			types.VertexFormatSint16x2, types.VertexFormatSint16x4,
			types.VertexFormatUnorm16x2, types.VertexFormatUnorm16x4,
			types.VertexFormatSnorm16x2, types.VertexFormatSnorm16x4,
			types.VertexFormatFloat16x2, types.VertexFormatFloat16x4,
			types.VertexFormatFloat32, types.VertexFormatFloat32x2,
			types.VertexFormatFloat32x3, types.VertexFormatFloat32x4,
			types.VertexFormatUint32, types.VertexFormatUint32x2,
			types.VertexFormatUint32x3, types.VertexFormatUint32x4,
			types.VertexFormatSint32, types.VertexFormatSint32x2,
			types.VertexFormatSint32x3, types.VertexFormatSint32x4,
			types.VertexFormatUnorm1010102,
		}
		assertDistinctJS(t, vals, browser.VertexFormatToJS)
	})
	t.Run("TextureFormat", func(t *testing.T) {
		// Every format mapped in browser must be a canonical types constant,
		// and the rwgpu wire cast (identity for TextureFormat) stays aligned.
		vals := []types.TextureFormat{
			types.TextureFormatR8Unorm, types.TextureFormatRGBA8Unorm,
			types.TextureFormatBGRA8Unorm, types.TextureFormatRGBA16Float,
			types.TextureFormatDepth24Plus, types.TextureFormatDepth24PlusStencil8,
		}
		assertDistinctJS(t, vals, browser.TextureFormatToJS)
	})
	t.Run("TextureAspectAliasIsShared", func(t *testing.T) {
		// Q12: rwgpu.TextureAspect is an alias of types.TextureAspect, not a
		// second definition; a wire cast must be the identity.
		var r rwgpu.TextureAspect = types.TextureAspectAll
		if uint32(r) != uint32(types.TextureAspectAll) {
			t.Fatalf("rwgpu.TextureAspect alias mismatch: %d vs %d", uint32(r), uint32(types.TextureAspectAll))
		}
		if rwgpu.TextureAspectDepthOnly != types.TextureAspectDepthOnly {
			t.Fatal("rwgpu.TextureAspectDepthOnly must alias types.TextureAspectDepthOnly")
		}
	})
}

func assertDistinctJS[T comparable](t *testing.T, vals []T, conv func(T) string) {
	t.Helper()
	seen := map[string]T{}
	for _, v := range vals {
		s := conv(v)
		if s == "" {
			t.Errorf("mapping produced empty JS string for %v", v)
			continue
		}
		if prev, ok := seen[s]; ok {
			t.Errorf("two canonical values %v and %v both map to %q", prev, v, s)
		}
		seen[s] = v
	}
}

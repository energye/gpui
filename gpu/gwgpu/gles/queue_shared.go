//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build (windows || linux) && !(js && wasm)

package gles

import (
	"fmt"

	"github.com/energye/gpui/gpu/hal"
)

// Poll returns the highest submission index known to be completed.
// Polls pending GL sync objects via glGetSynciv (non-blocking, no flush).
// Safe because Submit() always flushes after inserting the fence — the fence
// is guaranteed to be in the GPU command queue by the time we poll it.
// Maintenance (cleanup of completed sync objects) happens in Submit(), not here
// Backend divergence: webgpu Queue.Poll always returns 0,
// gles returns Fence.GetLatest (or submissionIndex when queueless),
// metal returns the GPU-callback-driven completedIndex.
func (q *Queue) Poll() uint64 {
	if q.fence != nil {
		// Fence poll issues GL queries: bind first so they run on a
		// current context (see Fence contract in resource.go). On bind
		// failure fall back to the cached value — same as the
		// no-fence-sync path, no GL touched.
		if _, err := q.ctx.TryLock(); err != nil {
			return q.fence.lastCompleted.Load()
		}
		defer q.ctx.Unlock()
		return q.fence.GetLatest()
	}
	return q.submissionIndex
}

// LastSubmissionIndex returns the most recent submission index.
func (q *Queue) LastSubmissionIndex() uint64 {
	return q.submissionIndex
}

// WriteBuffer stages data for upload. No GL runs here (no MakeCurrent):
// the payload flushes with the next Submit/Present under that Lock.
func (q *Queue) WriteBuffer(buffer hal.Buffer, offset uint64, data []byte) error {
	buf, ok := buffer.(*Buffer)
	if !ok {
		return fmt.Errorf("gles: WriteBuffer: invalid buffer type")
	}
	if len(data) == 0 {
		return nil
	}
	if q.batch.stage(buf, offset, data) {
		// Flush now: the batch just crossed the size threshold. Bind
		// failure keeps the payload staged (no drain) for the next
		// Submit/Present instead of dropping it.
		glCtx, err := q.ctx.TryLock()
		if err != nil {
			return fmt.Errorf("gles: WriteBuffer flush bind failed: %w", err)
		}
		defer q.ctx.Unlock()
		flushWriteBatch(glCtx, newGLExecState(), q.batch.drain())
	}
	return nil
}

// GetTimestampPeriod returns the timestamp period in nanoseconds.
func (q *Queue) GetTimestampPeriod() float32 {
	// OpenGL doesn't have a standard way to query this
	// Return 1.0 to indicate nanoseconds
	return 1.0
}

// SupportsCrossThreadTextureWrites reports false: WriteTexture makes the
// context current on the calling thread, and Submit deliberately keeps that
// one context bound to the raster thread (UnlockKeepBinding). A foreign-thread
// MakeCurrent fails and the GL calls no-op, so GLES video uploads stay on the
// raster thread.
func (q *Queue) SupportsCrossThreadTextureWrites() bool { return false }

// SupportsCommandBufferCopies returns false for GLES: writes use direct GL
// calls (glBufferSubData, glTexSubImage2D), not command buffer copy operations.
func (q *Queue) SupportsCommandBufferCopies() bool {
	return false
}

// StagedWriteOverlaps reports how many staged uploads this process coalesced
// with an earlier staged upload of an overlapping range in the same drain (see
// write_batch.go). 0 on a healthy run; gate on that.
func (q *Queue) StagedWriteOverlaps() int64 { return stagedWriteOverlapCount() }

// SetSwapchainSuppressed is a no-op on GLES.
// GLES uses eglSwapBuffers for presentation, which is not affected by command
// submission ordering.
func (q *Queue) SetSwapchainSuppressed(_ bool) {}

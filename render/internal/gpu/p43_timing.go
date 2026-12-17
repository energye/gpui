//go:build !nogpu

package gpu

import (
	"os"
	"time"
)

// stage-1 cost attribution: env-gated per-segment timing inside
// runGPUFilterGraphEx. Off by default; removed after acceptance.
var filterGraphTimingOn = os.Getenv("GPUI_P43_TIMING") == "1"

type fgTiming struct {
	Setup, Upload, Encode, Submit, Map time.Duration
}

func fgNow() time.Time                  { return time.Now() }
func fgSince(t time.Time) time.Duration { return time.Since(t) }
func fgMs(d time.Duration) float64      { return d.Seconds() * 1000 }

func fgEmit(w, h int, wantPixels bool, tm *fgTiming, total time.Duration) {
	if !filterGraphTimingOn {
		return
	}
	slogger().Debug("P43TIMING graph",
		"w", w, "h", h, "wantPixels", wantPixels,
		"setupMs", fgMs(tm.Setup), "uploadMs", fgMs(tm.Upload), "encodeMs", fgMs(tm.Encode),
		"submitMs", fgMs(tm.Submit), "mapMs", fgMs(tm.Map), "totalMs", fgMs(total))
}

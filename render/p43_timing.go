package render

import (
	"fmt"
	"os"
	"time"
)

// stage-1 cost attribution. When GPUI_P43_TIMING=1 is set, one debug
// record per measured segment is emitted through the render logger.
// Off by default; captured data and attribution live in the evidence tree.
var p43TimingOn = os.Getenv("GPUI_P43_TIMING") == "1"

func p43Now() time.Time                  { return time.Now() }
func p43Since(t time.Time) time.Duration { return time.Since(t) }
func p43Ms(d time.Duration) float64      { return d.Seconds() * 1000 }

func p43Log(format string, args ...any) {
	if p43TimingOn {
		Logger().Debug("P43TIMING", "detail", fmt.Sprintf(format, args...))
	}
}

package rendering

import (
	"testing"

	"github.com/energye/gpui/render/recording"
)

// TestRichRunInlineChrome proves per-run inline chrome (code/mark/kbd chip)
// is carried into the display spans and adds background paint behind the run
// (the engine primitive Typography inline children need).
func TestRichRunInlineChrome(t *testing.T) {
	face, _, err := TryLoadDefaultFace(16)
	if err != nil || face == nil {
		t.Skipf("no system face: %v", err)
	}
	mk := func(chrome bool) *RenderText {
		txt := NewRenderText("")
		txt.SetFace(face)
		txt.SetFontSize(16)
		txt.SetColor(0, 0, 0, 1)
		txt.MaxWidth = 400
		pb := NewParagraphBuilder()
		pb.AddRun(TextRun{Text: "plain ", Face: face, FontSize: 16, A: 1})
		r := TextRun{Text: "code", Face: face, FontSize: 16, A: 1}
		if chrome {
			r.BgR, r.BgG, r.BgB, r.BgA = 0.5, 0.5, 0.5, 0.12
			r.PadInline, r.PadTop, r.PadBottom, r.Radius = 4, 2, 2, 3
		}
		pb.AddRun(r)
		txt.SetRuns(pb.Runs())
		return txt
	}

	// data path: chrome rides onto the laid-out display spans.
	carried := false
	for _, ln := range mk(true).layoutRunLines() {
		for _, sp := range ln.Spans {
			if sp.BgA > 0 && sp.PadInline > 0 {
				carried = true
			}
		}
	}
	if !carried {
		t.Fatalf("inline chrome not carried into display spans")
	}

	paintOps := func(txt *RenderText) int {
		rec := recording.NewRecorder(400, 80)
		pc := NewPaintContext(rec, 1)
		txt.Paint(pc)
		return rec.FinishRecording().PaintOpCount()
	}
	with, without := paintOps(mk(true)), paintOps(mk(false))
	if without == 0 {
		t.Skipf("no paint ops recorded (face/record unavailable)")
	}
	if with <= without {
		t.Fatalf("chrome paint ops=%d not greater than plain=%d (background not painted)", with, without)
	}
}

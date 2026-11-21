package fingerprint

import (
	"testing"

	"github.com/energye/gpui/ui/rendering"
)

func TestFlexLayoutProbe(t *testing.T) {
	box := rendering.NewRenderBox()
	box.FixedWidth, box.FixedHeight = 22, 22
	row := rendering.NewRenderFlex(true, 4, rendering.FlexAlignCenter, false,
		[]rendering.FlexItem{{Child: box}})
	row.Layout(rendering.Constraints{MaxWidth: 1000, MaxHeight: rendering.Unbounded})
	t.Logf("row size=%v box off=%v size=%v", row.Size(), box.Offset(), box.Size())

	// 复现钮场景：Row=[main(flex1), opRow[region(box22)]]，点右缘钮中心
	region := rendering.NewRenderBox() // 代替 InteractiveRegion（类型探针用 Box）
	region.FixedWidth, region.FixedHeight = 22, 22
	opRow := rendering.NewRenderFlex(true, 4, rendering.FlexAlignCenter, false,
		[]rendering.FlexItem{{Child: region}})
	label := rendering.NewRenderText("copyable text")
	label.SetFontSize(14)
	main := label
	full := rendering.NewRenderFlex(true, 4, rendering.FlexAlignCenter, false,
		[]rendering.FlexItem{{Child: main, Flex: 1}, {Child: opRow}})
	full.Layout(rendering.Constraints{MaxWidth: 1152, MaxHeight: rendering.Unbounded})
	t.Logf("opRow off=%v size=%v region off=%v size=%v",
		opRow.Offset(), opRow.Size(), region.Offset(), region.Size())
	hit := full.HitTest(rendering.Point{X: 1140.48, Y: 11})
	t.Logf("hit=%T", hit)
}

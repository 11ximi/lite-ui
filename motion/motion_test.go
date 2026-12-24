package motion

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTransitionsAndReduceMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		tt := ui.NewTesterWith(func() {
			btn := ui.ButtonBase().Label("Action").Style(HoverOutTransition(), ColorOutTransition())
			ApplyPressScale(btn)
			btn.Children(func() { ui.Text("Action") })
			ui.Box().Style(ModalTransition(), BackdropTransition(), ErrorBannerTransition())
		}, 320, 200, ui.TesterOptions{ReduceMotion: reduced})
		tt.Frame()
		if !tt.HasText("Action") {
			t.Fatalf("button not rendered with ReduceMotion=%v", reduced)
		}
		tt.Close()
	}
}

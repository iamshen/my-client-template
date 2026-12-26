package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)
import "time"

var (
	AnimFast                = ui.Animation{Duration: 130 * time.Millisecond, Ease: ui.EaseOut}
	AnimFade                = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	AnimSpring              = ui.Animation{Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0}}
	AnimPanel               = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0}}
	HoverTransition         = ui.Animate(&ui.Transition{Animation: AnimFast, Colors: true, Pose: true})
	ModalBackdropTransition = s.Of(s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)), ui.Animate(&ui.Transition{Animation: AnimFade, Opacity: true}))
	ModalPanelTransition    = s.Of(s.Enter(s.Y(8), s.Opacity(0)), s.Exit(s.Opacity(0)), ui.Animate(&ui.Transition{Animation: AnimPanel, Pose: true, Opacity: true}))
)

func PressScale(scale float32) s.Attr { return s.Pressed(s.Scale(scale)) }

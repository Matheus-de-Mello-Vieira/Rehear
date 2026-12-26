package rehear

import "testing"

func TestToggleRepeatAndHoldOwnership(t *testing.T) {
	i := NewInput(Toggle)
	if i.Press(Space, false) != StartAction || i.Press(Space, true) != NoAction {
		t.Fatal("repeat toggled")
	}
	if i.Release(Space) != NoAction || i.Press(Space, true) != StopAction {
		t.Fatal("toggle")
	}
	i.Release(Space)
	i.SetMode(Hold, false)
	if i.Press(Mouse, false) != StartAction || i.Press(Space, true) != NoAction || i.Release(Space) != NoAction {
		t.Fatal("foreign source")
	}
	if i.Release(Mouse) != StopAction {
		t.Fatal("owner release")
	}
}

func TestHoldFocusAndCap(t *testing.T) {
	i := NewInput(Hold)
	i.Press(Space, false)
	if i.FocusLost() != InterruptedStopAction {
		t.Fatal("focus loss")
	}
	i.Press(Space, false)
	i.LimitReached()
	if i.Press(Mouse, false) != NoAction || i.Release(Space) != NoAction || i.Release(Mouse) != NoAction {
		t.Fatal("limit reactivated")
	}
	if i.Press(Space, false) != StartAction {
		t.Fatal("new gesture blocked")
	}
}

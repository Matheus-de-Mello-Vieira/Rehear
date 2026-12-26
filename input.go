package rehear

type Mode uint8

const (
	Toggle Mode = iota
	Hold
)

type Source uint8

const (
	Mouse Source = iota + 1
	Space
)

type InputAction uint8

const (
	NoAction InputAction = iota
	StartAction
	StopAction
	InterruptedStopAction
)

// Input tracks physical key/button ownership independently from audio state.
// The caller applies actions only when the controller permits them.
type Input struct {
	Mode              Mode
	down              map[Source]bool
	owner             Source
	limitNeedsRelease bool
}

func NewInput(mode Mode) *Input { return &Input{Mode: mode, down: make(map[Source]bool)} }

func (i *Input) Press(source Source, recording bool) InputAction {
	if i.down[source] {
		return NoAction
	}
	i.down[source] = true
	if i.limitNeedsRelease || i.owner != 0 {
		return NoAction
	}
	if i.Mode == Hold {
		if recording {
			return NoAction
		}
		i.owner = source
		return StartAction
	}
	if recording {
		return StopAction
	}
	return StartAction
}

func (i *Input) Release(source Source) InputAction {
	if !i.down[source] {
		return NoAction
	}
	delete(i.down, source)
	if i.limitNeedsRelease && len(i.down) == 0 {
		i.limitNeedsRelease = false
	}
	if i.Mode == Hold && i.owner == source {
		i.owner = 0
		return StopAction
	}
	return NoAction
}

func (i *Input) FocusLost() InputAction {
	i.down = make(map[Source]bool)
	i.limitNeedsRelease = false
	if i.Mode == Hold && i.owner != 0 {
		i.owner = 0
		return InterruptedStopAction
	}
	return NoAction
}

func (i *Input) LimitReached() {
	if i.Mode == Hold && i.owner != 0 {
		i.limitNeedsRelease = true
		i.owner = 0
	}
}

func (i *Input) SetMode(mode Mode, recording bool) bool {
	if recording || i.owner != 0 {
		return false
	}
	i.Mode = mode
	i.down = make(map[Source]bool)
	return true
}

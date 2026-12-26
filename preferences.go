package rehear

// Settings is the validated, audio-free part of persistent preferences.
// The UI adapter will supply and store the raw values through Fyne.
type Settings struct {
	Mode        Mode
	AutoPlay    bool
	AlwaysOnTop bool
}

func DefaultSettings() Settings { return Settings{Mode: Toggle, AutoPlay: true} }

func ParseSettings(raw map[string]string) Settings {
	s := DefaultSettings()
	if raw["mode"] == "hold" {
		s.Mode = Hold
	}
	if raw["autoplay"] == "false" {
		s.AutoPlay = false
	}
	if raw["topmost"] == "true" {
		s.AlwaysOnTop = true
	}
	return s
}

func (s Settings) Values() map[string]string {
	mode := "toggle"
	if s.Mode == Hold {
		mode = "hold"
	}
	auto := "false"
	if s.AutoPlay {
		auto = "true"
	}
	top := "false"
	if s.AlwaysOnTop {
		top = "true"
	}
	return map[string]string{"mode": mode, "autoplay": auto, "topmost": top}
}

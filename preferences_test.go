package rehear

import "testing"

func TestSettingsDefaultsAndRoundTrip(t *testing.T) {
	if got := ParseSettings(nil); got != DefaultSettings() {
		t.Fatal("missing settings", got)
	}
	want := Settings{Mode: Hold, AutoPlay: false, AlwaysOnTop: true}
	if got := ParseSettings(want.Values()); got != want {
		t.Fatal("round trip", got)
	}
	if got := ParseSettings(map[string]string{"mode": "unknown", "autoplay": "off", "topmost": "yes"}); got != DefaultSettings() {
		t.Fatal("invalid fallback", got)
	}
}

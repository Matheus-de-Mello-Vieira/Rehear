package rehear

import (
	"errors"
	"strings"
	"testing"

	"github.com/gen2brain/malgo"
)

func TestCaptureErrorGuidance(t *testing.T) {
	for _, tc := range []struct {
		in   error
		want string
	}{
		{ErrMicrophoneDenied, "Privacy & Security > Microphone"},
		{malgo.ErrAccessDenied, "Privacy & Security > Microphone"},
		{malgo.ErrNoDevice, "default microphone"},
		{errors.New("backend failed"), "Check its connection"},
	} {
		got := ExplainCaptureError(tc.in)
		if !errors.Is(got, tc.in) || !strings.Contains(got.Error(), tc.want) {
			t.Fatal(got)
		}
	}
}

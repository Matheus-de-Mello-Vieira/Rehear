//go:build darwin

package rehear

/*
#cgo CFLAGS: -fblocks
#cgo LDFLAGS: -framework AVFoundation -framework Foundation
int rehear_microphone_permission(void);
*/
import "C"

import "errors"

var ErrMicrophoneDenied = errors.New("microphone access denied")

func requestMicrophonePermission() error {
	if C.rehear_microphone_permission() != 1 {
		return ErrMicrophoneDenied
	}
	return nil
}

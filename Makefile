APP := dist/Echo.app
BIN := $(APP)/Contents/MacOS/Echo

.PHONY: test check package

test:
	go test ./...

check:
	go test -race ./...
	go vet ./...

package:
	mkdir -p $(APP)/Contents/MacOS
	go build -o $(BIN) ./cmd/echo
	cp cmd/echo/Info.plist $(APP)/Contents/Info.plist
	mkdir -p $(APP)/Contents/Resources
	cp assets/Echo.icns $(APP)/Contents/Resources/Echo.icns
	codesign --force --sign - $(APP)
	codesign --verify --verbose=2 $(APP)
	plutil -lint $(APP)/Contents/Info.plist
	file $(BIN)

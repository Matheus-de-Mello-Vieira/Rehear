APP := dist/Rehear.app
BIN := $(APP)/Contents/MacOS/Rehear

.PHONY: test check package

test:
	go test ./...

check:
	go test -race ./...
	go vet ./...

package:
	mkdir -p $(APP)/Contents/MacOS
	go build -o $(BIN) ./cmd/rehear
	cp cmd/rehear/Info.plist $(APP)/Contents/Info.plist
	mkdir -p $(APP)/Contents/Resources
	cp assets/Rehear.icns $(APP)/Contents/Resources/Rehear.icns
	codesign --force --sign - $(APP)
	codesign --verify --verbose=2 $(APP)
	plutil -lint $(APP)/Contents/Info.plist
	file $(BIN)

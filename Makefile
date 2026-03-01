# Mac Dev Toolkit – one command to build CLI + app
# Prerequisites: Go, Xcode (for the app)

.PHONY: cli app all

# Build CLI only (just needs Go)
cli:
	go build -o macdevkit ./cli

# Build SwiftUI app (Xcode runs the CLI build automatically)
app:
	xcodebuild -project app/MacDevKit.xcodeproj -scheme MacDevKit -configuration Debug build

all: cli
	@echo "CLI ready. For the app: open app/MacDevKit.xcodeproj → Cmd+B → Cmd+R"

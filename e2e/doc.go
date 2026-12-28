// Package e2e wires MyGo's end-to-end debugging hooks into a Lite app when
// the build tags ask for them, and links nothing on an ordinary build.
//
// An app imports the package once, for every build:
//
//	import _ "github.com/11ximi/lite-ui/e2e"
//
// Building with -tags e2e links github.com/egoist/mygo/plugins/automation, so
// MYGO_AUTOMATION or `mygo-automation list` can drive the running app from
// outside. Adding e2e_headless calls apptest.Install, running the app on
// MyGo's fake desktop for a display-less CI machine:
//
//	go build -tags "e2e,e2e_headless,mygo_nowebview" -o dist/e2e/app-e2e .
//	MYGO_AUTOMATION=/tmp/app.sock ./dist/e2e/app-e2e
//
// The hooks live in files guarded by build tags, so a release build compiles
// this package to nothing and links neither the plugin nor the fake desktop.
package e2e

//go:build e2e && e2e_headless

package e2e

import "github.com/egoist/mygo/apptest"

func init() {
	apptest.Install()
}

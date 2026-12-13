//go:build e2e

package ui

import (
	"os"

	_ "github.com/egoist/mygo/plugins/automation"
)

func init() {
	e2eOpenDialogPath = func() string { return os.Getenv("SYNCMAID_E2E_OPEN_PATH") }
}

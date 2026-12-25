//go:build !darwin || !arm64 || ios

package projectinit

import "errors"

func generate(_ Plan) (Plan, error) {
	return Plan{}, errors.New("project generation is not supported on this platform; use --dry-run or generate on macOS ARM64")
}

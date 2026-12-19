//go:build !windows

package hostfs

import "testing"

const nameCases = "names_unix.txt"

func TestNameAndAbs(t *testing.T) {
	checkNames(t, nameCases)
}

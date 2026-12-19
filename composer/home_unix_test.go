//go:build !windows

package composer_test

import "testing"

const homeCases = "home_unix.txt"

func TestHome(t *testing.T) {
	checkLocations(t, globalLocations(t, homeCases))
}

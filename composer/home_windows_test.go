package composer_test

import "testing"

const homeCases = "home_windows.txt"

func TestHome(t *testing.T) {
	checkLocations(t, globalLocations(t, homeCases))
}

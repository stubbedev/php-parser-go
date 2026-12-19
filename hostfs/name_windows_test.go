package hostfs

import "testing"

const (
	nameCases       = "names_windows.txt"
	forwardSlashes  = `C:/a/b.php`
	errForwardSlash = "forward slashes: %q"
)

func TestNameAndAbs(t *testing.T) {
	checkNames(t, nameCases)
	if got := Name(forwardSlashes); got != forwardSlashes {
		t.Errorf(errForwardSlash, got)
	}
}

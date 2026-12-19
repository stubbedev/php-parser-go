package yii

const (
	msgNotYii = "neither " + packageYii2 + " nor " + packageDI + " is installed"

	errReading  = "reading %s: %w"
	errNoMethod = "%s: %s has no method %s"
	errNoClass  = "finding %s: %w"
	errPlan     = "%s: %w"
	errGlob     = "matching %s: %w"
	msgBadPlan  = "not a merge plan of group, package and file lists"
)

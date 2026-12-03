package main

import (
	"fmt"
	"regexp"
)

// Parameters come straight from Slack, so each is checked against what it can
// legitimately be before it's used in a label selector or a pod command.
var (
	validUri          = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)
	validNamespace    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	validDrupalUid    = regexp.MustCompile(`^[0-9]+$`)
	validReservesUser = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	validReservesRef  = regexp.MustCompile(`^/[A-Za-z0-9/._~%?&=+-]*$`)
	validCampus       = regexp.MustCompile(`^(unb|stu)$`)
)

func checkParam(name string, value string, pattern *regexp.Regexp) string {
	if !pattern.MatchString(value) {
		return fmt.Sprintf("Error! Invalid %s: %s", name, formatSlackCode(value))
	}
	return ""
}

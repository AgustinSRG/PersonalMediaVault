// Utils to report errors for tests

package test_utils

import "errors"

// Reports a mismatch error
// propName - Name of the mismatched property
// val - Actual value
// expectedVal - Expected value
// Returns the error containing the information
func ErrorMismatch(propName string, val string, expectedVal string) error {
	return errors.New("Value mismatch. Expected '" + expectedVal + "' but found '" + val + "' for " + propName)
}

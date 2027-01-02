// String utils

package utils

// Limits string size
// str - Original string
// size - Max size
// Returns the final string. If str is longer than size, str is limited to size
func LimitStringSize(str string, size int) string {
	if len(str) <= size {
		return str
	} else if size > 0 {
		return str[:size]
	} else {
		return ""
	}
}

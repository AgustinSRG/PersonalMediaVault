// Math utils

package utils

// Computes the minimum between 2 int64 numbers
func MinInt64(a int64, b int64) int64 {
	if a < b {
		return a
	} else {
		return b
	}
}

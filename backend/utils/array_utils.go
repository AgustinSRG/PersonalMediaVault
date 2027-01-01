// Array utils

package utils

// Checks if an identifiers list has repeated elements, and removes them
// list - The identifiers list
// Returns the list without repeated elements
func IdListPruneRepeatedElements(list []uint64) []uint64 {
	m := make(map[uint64]struct{})
	res := make([]uint64, 0)

	for i := 0; i < len(list); i++ {
		e := list[i]
		_, repeated := m[e]

		if repeated {
			continue
		}

		res = append(res, e)
		m[e] = struct{}{}
	}

	return res
}

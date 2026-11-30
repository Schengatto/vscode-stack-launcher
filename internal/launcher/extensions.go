package launcher

import (
	"slices"
	"strings"
)

func withoutCaseInsensitiveDuplicates(values []string) []string {
	seen := map[string]bool{}
	var unique []string
	for _, value := range values {
		key := strings.ToLower(value)
		if seen[key] {
			continue
		}
		seen[key] = true
		unique = append(unique, value)
	}
	return unique
}

func extensionSignature(extensions []string) string {
	sorted := slices.Clone(extensions)
	slices.Sort(sorted)
	return strings.ToLower(strings.Join(sorted, ","))
}

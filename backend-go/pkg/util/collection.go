package util

// Unique 按首次出现顺序去重。
func Unique[T comparable](values []T) []T {
	seen := make(map[T]struct{}, len(values))
	res := make([]T, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		res = append(res, value)
	}
	return res
}

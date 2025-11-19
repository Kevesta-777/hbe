package utils

// Coalesce[T] - Return first non-nil object
func Coalesce[T any](args ...*T) (*T, int) {
	for idx, arg := range args {
		if arg != nil {
			return arg, idx
		}
	}
	return nil, -1
}

package ptr

import "errors"

// From returns a pointer to the given value.
func From[T any](t T) *T {
	return &t
}

// To returns the value pointed to by the given pointer.
func To[T any](t *T) T {
	if t == nil {
		var zero T
		return zero
	}
	return *t
}

// ToWithError returns the value pointed to by the given pointer, or an error if the pointer is nil.
func ToWithError[T any](t *T) (T, error) {
	if t == nil {
		var zero T
		return zero, errors.New("nil pointer provided")
	}
	return *t, nil
}

// FromSlice iterates over the given slice and returns a slice of pointers to
// each element.
func FromSlice[T any](t []T) []*T {
	s := make([]*T, len(t))
	for i, v := range t {
		s[i] = &v
	}
	return s
}

// ToSlice iterates over the given slice of pointers and returns a slice of the
// values they point to.
func ToSlice[T any](t []*T) []T {
	s := make([]T, len(t))
	for i, v := range t {
		if v == nil {
			var zero T
			s[i] = zero
			continue
		}
		s[i] = *v
	}
	return s
}

// ToSliceSkipNil iterates over the given slice of pointers and returns a slice of the
// values they point to, skipping any nil pointers.
func ToSliceSkipNil[T any](t []*T) []T {
	s := make([]T, 0, len(t))
	for _, v := range t {
		if v != nil {
			s = append(s, *v)
		}
	}
	return s
}

// ToSliceWithError iterates over the given slice of pointers and returns a slice of the
// values they point to, or an error if any pointer is nil.
func ToSliceWithError[T any](t []*T) ([]T, error) {
	s := make([]T, len(t))
	for i, v := range t {
		if v == nil {
			return nil, errors.New("nil pointer provided in slice")
		}
		s[i] = *v
	}
	return s, nil
}

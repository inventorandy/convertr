package ptr

import (
	"reflect"
	"testing"
)

func equal(t *testing.T, expected, actual interface{}) {
	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("Expected %#v, actual %#v", expected, actual)
	}
}

// TestFrom is a test function for From.
func TestFrom(t *testing.T) {
	equal(t, 42, *From(42))
}

// TestTo is a test function for To.
func TestTo(t *testing.T) {
	equal(t, 42, To(From(42)))
}

// TestToNil is a test function for To with a nil pointer.
func TestToNil(t *testing.T) {
	var p *int
	equal(t, 0, To(p))
}

// TestFromSlice is a test function for FromSlice.
func TestFromSlice(t *testing.T) {
	equal(t, []*int{From(1), From(2), From(3)}, FromSlice([]int{1, 2, 3}))
}

// TestToSlice is a test function for ToSlice.
func TestToSlice(t *testing.T) {
	equal(t, []int{1, 2, 3}, ToSlice([]*int{From(1), From(2), From(3)}))
}

// TestToSliceWithNil is a test function for ToSlice with a nil pointer in the slice.
func TestToSliceWithNil(t *testing.T) {
	equal(t, []int{1, 0, 3}, ToSlice([]*int{From(1), nil, From(3)}))
}

// TestToWithError is a test function for ToWithError.
func TestToWithError(t *testing.T) {
	value, err := ToWithError(From(42))
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	equal(t, 42, value)
}

// TestToWithErrorNil is a test function for ToWithError with a nil pointer.
func TestToWithErrorNil(t *testing.T) {
	var p *int
	value, err := ToWithError(p)
	if err == nil {
		t.Errorf("Expected error, got nil")
	}
	equal(t, 0, value)
}

// TestToSliceWithError is a test function for ToSliceWithError.
func TestToSliceWithError(t *testing.T) {
	values, err := ToSliceWithError([]*int{From(1), From(2), From(3)})
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	equal(t, []int{1, 2, 3}, values)
}

// TestToSliceWithErrorNil is a test function for ToSliceWithError with a nil pointer in the slice.
func TestToSliceWithErrorNil(t *testing.T) {
	values, err := ToSliceWithError([]*int{From(1), nil, From(3)})
	if err == nil {
		t.Errorf("Expected error, got nil")
	}
	equal(t, []int(nil), values)
}

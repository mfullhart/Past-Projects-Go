package min

import (
	"testing"
)

func Test_SingleValue(t *testing.T) {

	msg := "Should find the minimum of an array with just one value"

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("panic occured: %v, "+msg, r)
		}
	}()

	values := []int{10}

	m := FindMin(values)

	if m != 10 {
		t.Errorf("FindMin returned %v,"+msg, m)
	}
}


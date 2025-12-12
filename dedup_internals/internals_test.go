package dedupinternals

import (
	"fmt"
	"testing"
)

func TestTest(t *testing.T) {
	t.Log("sanity test")
}

func TestRunThrough(t *testing.T) {
	source1 := `To
be,
or
not
to
be:
that
is
out of
the
question`

	source2 := `To
be,
or maybe
not
to
be:
someone
said
that
is
the
question`

	result := Get_comparison_matrix(source1, source2)

	Print_matrix(source1, source2, result)

	fmt.Println(result)
}

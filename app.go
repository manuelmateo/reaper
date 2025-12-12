package main

import (
	"context"
	"fmt"
	dedupinternals "reaper/dedup_internals"
	"strings"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

type ResultThing struct {
	Grid [][]dedupinternals.ComparisonResult
	S1   string
	S2   string
}

func (a *App) CustomizedTest(source1 string, source2 string) ResultThing {
	result := dedupinternals.Get_comparison_matrix(source1, source2)

	// dedupinternals.Print_matrix(source1, source2, result)
	//

	_lines1 := strings.Split(source1, "\n")
	_lines2 := strings.Split(source2, "\n")

	if len(_lines1) >= len(_lines2) {
		return ResultThing{Grid: result, S1: source1, S2: source2}

	} else {
		fmt.Println("here")
		return ResultThing{Grid: result, S1: source2, S2: source1}

	}

}

func (a *App) DoInternalsTest() ResultThing {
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

	result := dedupinternals.Get_comparison_matrix(source1, source2)

	// dedupinternals.Print_matrix(source1, source2, result)
	//

	_lines1 := strings.Split(source1, "\n")
	_lines2 := strings.Split(source2, "\n")

	if len(_lines1) >= len(_lines2) {
		return ResultThing{Grid: result, S1: source1, S2: source2}

	} else {
		fmt.Println("here")
		return ResultThing{Grid: result, S1: source2, S2: source1}

	}

}

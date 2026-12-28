package layout_test

import (
	"fmt"

	"larana.tech/go/gorana/layout"
)

func ExampleNode_Layout() {
	// Keep the label fixed and give the rest of the row to the input.
	row := layout.New().Row().Width(layout.Fix(320)).Height(layout.Fix(72)).
		Padding(12).Gap(8).Children(
		layout.New().Id("label").Width(layout.Fix(88)).Height(layout.Grow(1)),
		layout.New().Id("input").Width(layout.Grow(1)).Height(layout.Grow(1)),
	)

	row.Layout()
	for _, child := range row.Export().Children {
		fmt.Printf("%s: (%g, %g) %gx%g\n", child.Id, child.X, child.Y, child.W, child.H)
	}
	// Output:
	// label: (12, 12) 88x48
	// input: (108, 12) 200x48
}

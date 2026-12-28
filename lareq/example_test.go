package lareq_test

import (
	"fmt"

	"larana.tech/go/gorana/lareq"
	"larana.tech/go/gorana/lareq/style"
)

func ExampleRenderQueue_DedupeCtx() {
	q := lareq.New()
	for _, x := range []float64{0, 24} {
		q.SetCtx(style.FillStyle("#168"))
		q.BeginPath()
		q.Rect(lareq.Box{X: x, W: 20, H: 20})
		q.Fill()
	}

	// Both squares use the same style. Only one SetCtx is needed.
	compact := q.DedupeCtx()
	fmt.Println("queued:", len(*q.GetCommands()))
	fmt.Println("after deduplication:", len(*compact))
	// Output:
	// queued: 8
	// after deduplication: 7
}

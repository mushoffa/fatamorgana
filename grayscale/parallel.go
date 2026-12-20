package grayscale

import (
	"runtime"
	"sync"
)

// parallelRows splits 0..h into chunks and runs fn on each in its own goroutine.
// If fn panics in a worker, the first panic value is re-raised in the calling
// goroutine once all workers have finished, so callers can recover it as they
// would from an ordinary function call (an unrecovered panic in a worker
// goroutine would otherwise crash the whole program).
func parallelRows(h int, fn func(y0, y1 int)) {
	workers := min(runtime.GOMAXPROCS(0), h)
	if workers < 1 {
		fn(0, h)
		return
	}
	chunk := (h + workers - 1) / workers

	var (
		wg       sync.WaitGroup
		once     sync.Once
		panicVal any
	)
	for y0 := 0; y0 < h; y0 += chunk {
		y1 := min(y0+chunk, h)
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					once.Do(func() { panicVal = r })
				}
			}()
			fn(y0, y1)
		}()
	}
	wg.Wait()
	if panicVal != nil {
		panic(panicVal)
	}
}

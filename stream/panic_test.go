package stream_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/stream"
)

// A panic crashes the process, so each case runs in a copy of the test binary. The consumer
// says "resumed" if it gets to run again after the panic.
func TestPanicsCrashAtOnce(t *testing.T) {
	// slow takes an hour for item 0; the others panic after a second.
	slow := func(_ context.Context, item, _ int) (int, error) {
		if item > 0 {
			time.Sleep(time.Second)
			panic("boom")
		}
		time.Sleep(time.Hour)
		return 0, nil
	}
	busy := func(context.Context, int, int) (int, error) { time.Sleep(time.Hour); return 0, nil }
	panicking := stream.Values(func(yield func(int) bool) {
		yield(0)
		time.Sleep(time.Second)
		panic("boom")
	})
	// consume reads a sequence, taking two hours over each value.
	consume := func(seq func(func(int, error) bool)) {
		for _, err := range seq {
			if err != nil {
				fmt.Println("resumed:", err)
				return
			}
			time.Sleep(2 * time.Hour)
			fmt.Println("resumed")
		}
	}
	cases := map[string]func(context.Context){
		"a call of Map": func(ctx context.Context) {
			quick := func(ctx context.Context, item, i int) (int, error) {
				if item == 0 {
					return 0, nil
				}
				return slow(ctx, item, i)
			}
			seq, _ := stream.Map(ctx, source(nil, 0, 1), 2, quick)
			consume(seq)
		},
		"the source of Map": func(ctx context.Context) {
			seq, _ := stream.Map(ctx, panicking, 2, busy)
			consume(seq)
		},
		"the source of Map while a call waits for its context": func(ctx context.Context) {
			waiting := func(ctx context.Context, _, _ int) (int, error) { <-ctx.Done(); return 0, nil }
			seq, _ := stream.Map(ctx, panicking, 2, waiting)
			consume(seq)
		},
		"the source of Batch": func(ctx context.Context) {
			seq, _ := stream.Batch(ctx, panicking, 1)
			for _, err := range seq {
				if err != nil {
					fmt.Println("resumed:", err)
					return
				}
			}
		},
	}
	if name := os.Getenv("PANIC_CASE"); name != "" {
		synctest.Test(t, func(t *testing.T) {
			go func() { // every case panics after one second
				time.Sleep(time.Second + time.Millisecond)
				fmt.Println("late")
			}()
			cases[name](t.Context())
		})
		return
	}
	for name := range cases {
		t.Run("given "+name+" that panics, then the process ends with that panic", func(t *testing.T) {
			child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestPanicsCrashAtOnce$")
			child.Env = append(os.Environ(), "PANIC_CASE="+name)
			out, err := child.CombinedOutput()
			if err == nil || !strings.Contains(string(out), "panic: boom") || strings.Contains(string(out), "resumed") || strings.Contains(string(out), "late\n") {
				// Renamed so that the red-green replay does not take it for a panic of this test.
				t.Errorf("err = %v, output:\n%.600s", err, strings.ReplaceAll(string(out), "panic:", "child panicked:"))
			}
		})
	}
}

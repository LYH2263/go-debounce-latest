
package debounce

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestLatestArg(t *testing.T) {
	var got atomic.Value
	d := New(50*time.Millisecond, func(s string) { got.Store(s) })
	d.Call("first")
	d.Call("second")
	d.Call("third")
	time.Sleep(120 * time.Millisecond)
	if got.Load().(string) != "third" {
		t.Fatalf("got %v", got.Load())
	}
}

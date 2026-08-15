
package debounce

import (
	"sync"
	"time"
)

type Debouncer struct {
	mu    sync.Mutex
	timer *time.Timer
	wait  time.Duration
	fn    func(string)
	arg   string
}

func New(wait time.Duration, fn func(string)) *Debouncer {
	return &Debouncer{wait: wait, fn: fn}
}

func (d *Debouncer) Call(arg string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.arg = arg
	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.wait, func() {
		d.mu.Lock()
		a := d.arg
		d.mu.Unlock()
		d.fn(a)
	})
}

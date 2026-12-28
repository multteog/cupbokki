// Package parallel shares one bounded set of workers across every stage of the compiler.
package parallel

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// Pool limits how many goroutines work at the same time.
// A nil Pool is valid and runs everything on the calling goroutine.
type Pool struct {
	jobs    int
	helpers chan struct{}
	lock    sync.Mutex
	failure *failure
}

type failure struct {
	value any
}

// NewPool creates a pool. jobs <= 0 means one worker per processor.
func NewPool(jobs int) *Pool {
	if jobs <= 0 {
		jobs = runtime.NumCPU()
	}
	return &Pool{jobs: jobs, helpers: make(chan struct{}, jobs-1)}
}

// Jobs reports how many goroutines may work at once.
func (pool *Pool) Jobs() int {
	if pool == nil {
		return 1
	}
	return pool.jobs
}

func (pool *Pool) borrow() bool {
	select {
	case pool.helpers <- struct{}{}:
		return true
	default:
		return false
	}
}

func (pool *Pool) giveBack() {
	<-pool.helpers
}

func (pool *Pool) remember(value any) {
	pool.lock.Lock()
	if pool.failure == nil {
		pool.failure = &failure{value: value}
	}
	pool.lock.Unlock()
}

func (pool *Pool) raise() {
	pool.lock.Lock()
	pending := pool.failure
	pool.failure = nil
	pool.lock.Unlock()
	if pending != nil {
		panic(pending.value)
	}
}

// Each calls task for every index from 0 to count-1 and returns when all calls have finished.
// The calling goroutine works too, so nested calls never wait for a free worker.
// A panic inside task is raised again on the calling goroutine.
func (pool *Pool) Each(count int, task func(index int)) {
	if count <= 0 {
		return
	}
	sequential := pool == nil || pool.jobs == 1 || count == 1
	if sequential {
		for index := 0; index < count; index++ {
			task(index)
		}
		return
	}
	var next atomic.Int64
	var stopped atomic.Bool
	work := func() {
		defer func() {
			if value := recover(); value != nil {
				stopped.Store(true)
				pool.remember(value)
			}
		}()
		for !stopped.Load() {
			index := int(next.Add(1)) - 1
			if index >= count {
				return
			}
			task(index)
		}
	}
	var group sync.WaitGroup
	for helper := 0; helper < count-1; helper++ {
		if !pool.borrow() {
			break
		}
		group.Add(1)
		go func() {
			defer group.Done()
			defer pool.giveBack()
			work()
		}()
	}
	work()
	group.Wait()
	pool.raise()
}

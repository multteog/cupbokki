package parallel

import (
	"sync/atomic"
	"testing"
)

func TestEachVisitsEveryIndexOnce(test *testing.T) {
	for _, jobs := range []int{1, 2, 8} {
		pool := NewPool(jobs)
		counts := make([]int32, 1000)
		pool.Each(len(counts), func(index int) {
			atomic.AddInt32(&counts[index], 1)
		})
		for index, count := range counts {
			if count != 1 {
				test.Fatalf("jobs %d: index %d visited %d times", jobs, index, count)
			}
		}
	}
}

func TestNestedEachDoesNotBlock(test *testing.T) {
	pool := NewPool(4)
	var total atomic.Int64
	pool.Each(16, func(outer int) {
		pool.Each(16, func(inner int) {
			total.Add(1)
		})
	})
	if total.Load() != 256 {
		test.Fatalf("got %d", total.Load())
	}
}

func TestNilPoolRunsSequentially(test *testing.T) {
	var pool *Pool
	sum := 0
	pool.Each(10, func(index int) { sum += index })
	if sum != 45 {
		test.Fatalf("got %d", sum)
	}
}

func TestPanicReachesCaller(test *testing.T) {
	pool := NewPool(4)
	defer func() {
		if recover() == nil {
			test.Fatal("expected a panic")
		}
	}()
	pool.Each(100, func(index int) {
		if index == 50 {
			panic("boom")
		}
	})
}

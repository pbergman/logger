package logger

import (
	"bytes"
	"sync"
)

const bufferMaxSize = 64 << 10 // 64KB

func newBufferPool() *bufferPool {
	var pool = new(bufferPool)

	pool.New = func() any {
		return &buffer{
			closer: pool.Put,
		}
	}

	return pool
}

type bufferPool struct {
	sync.Pool
}

func (b *bufferPool) Get() *buffer {
	return b.Pool.Get().(*buffer)
}

// Put resets the buffer and returns it to the pool if its capacity does not
// exceed 64KB. Larger buffers are discarded so the garbage collector can reclaim
// the memory instead of retaining oversized allocations in the pool.
func (b *bufferPool) Put(x *buffer) {
	if x == nil || x.Cap() > bufferMaxSize {
		return
	}

	x.Reset()
	b.Pool.Put(x)
}

type buffer struct {
	bytes.Buffer
	closer func(x *buffer)
}

func (b *buffer) Close() error {

	if nil != b.closer {
		b.closer(b)
	}

	return nil
}

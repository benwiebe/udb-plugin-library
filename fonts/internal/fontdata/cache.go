package fontdata

import "sync"

// Cache parses an embedded font on first use and retains its result.
type Cache[T any] struct {
	once sync.Once
	font *T
	err  error
}

func (c *Cache[T]) Load(data []byte, parse func([]byte) (*T, error)) *T {
	c.once.Do(func() {
		c.font, c.err = parse(data)
	})
	if c.err != nil {
		panic(c.err)
	}
	return c.font
}

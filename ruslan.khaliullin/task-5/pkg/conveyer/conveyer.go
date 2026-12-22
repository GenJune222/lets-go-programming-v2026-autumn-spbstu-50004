package conveyer

import (
	"context"
	"errors"
	"sync"
)

const (
	undefinedValue = "undefined"
	minChanSize    = 0
)

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type handlerTask func(ctx context.Context) error

type Conveyer struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	tasks     []handlerTask
	closed    bool
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	if size < minChanSize {
		size = minChanSize
	}

	return &Conveyer{
		size:      size,
		mu:        sync.RWMutex{},
		channels:  make(map[string]chan string),
		tasks:     make([]handlerTask, 0),
		closed:    false,
		closeOnce: sync.Once{},
	}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) getChan(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, exists := c.channels[name]

	return channel, exists
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		c.closed = true

		for _, channel := range c.channels {
			close(channel)
		}
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	if c.closed {
		c.mu.RUnlock()

		return ErrConveyerClosed
	}

	channel, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.getChan(output)
	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-channel
	if !ok {
		return undefinedValue, nil
	}

	return val, nil
}

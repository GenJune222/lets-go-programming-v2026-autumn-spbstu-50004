package conveyer

import (
	"context"
	"fmt"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)

	defer c.closeAllChannels()
	defer cancel()

	c.mu.RLock()
	tasks := make([]handlerTask, len(c.tasks))
	copy(tasks, c.tasks)
	c.mu.RUnlock()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	for _, task := range tasks {
		waitGroup.Add(1)

		go func(taskFn handlerTask) {
			defer waitGroup.Done()

			if err := taskFn(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = fmt.Errorf("handler execution failed: %w", err)

					cancel()
				})
			}
		}(task)
	}

	waitGroup.Wait()

	return firstErr
}

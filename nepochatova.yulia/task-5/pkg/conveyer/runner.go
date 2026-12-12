package conveyer

import (
	"context"
	"sync"
)

func (c *Conveyer) Run(parentCtx context.Context) error {
	c.stateMu.Lock()
	if c.isRunning {
		c.stateMu.Unlock()
		return ErrAlreadyRunning
	}
	c.isRunning = true
	stepsToRun := make([]pipelineStep, len(c.steps))
	copy(stepsToRun, c.steps)
	c.stateMu.Unlock()

	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	var wg sync.WaitGroup
	var firstErr error
	var errMu sync.Mutex

	for _, step := range stepsToRun {
		wg.Add(1)
		go func(s pipelineStep) {
			defer wg.Done()
			if err := s(ctx); err != nil {
				errMu.Lock()
				if firstErr == nil {
					firstErr = err
					cancel()
				}
				errMu.Unlock()
			}
		}(step)
	}

	wg.Wait()

	c.shutdownOnce.Do(func() {
		close(c.shutdownCh)
		c.stateMu.Lock()
		defer c.stateMu.Unlock()
		for _, ch := range c.registry {
			close(ch)
		}
	})

	return firstErr
}

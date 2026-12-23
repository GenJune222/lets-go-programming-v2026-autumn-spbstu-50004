package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	handlerFn func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	c.rwMu.Lock()
	defer c.rwMu.Unlock()

	srcCh := c.ensureChan(input)
	dstCh := c.ensureChan(output)

	c.jobs = append(c.jobs, func(ctx context.Context) error {
		return handlerFn(ctx, srcCh, dstCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFn func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	c.rwMu.Lock()
	defer c.rwMu.Unlock()

	srcChans := make([]chan string, len(inputs))
	for i, id := range inputs {
		srcChans[i] = c.ensureChan(id)
	}

	dstCh := c.ensureChan(output)

	c.jobs = append(c.jobs, func(ctx context.Context) error {
		return handlerFn(ctx, srcChans, dstCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFn func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	c.rwMu.Lock()
	defer c.rwMu.Unlock()

	srcCh := c.ensureChan(input)

	dstChans := make([]chan string, len(outputs))
	for i, id := range outputs {
		dstChans[i] = c.ensureChan(id)
	}

	c.jobs = append(c.jobs, func(ctx context.Context) error {
		return handlerFn(ctx, srcCh, dstChans)
	})
}

package conveyer

import "errors"

func (c *Conveyer) Send(channelName string, payload string) error {
	c.stateMu.RLock()
	ch, ok := c.registry[channelName]
	c.stateMu.RUnlock()

	if !ok {
		return ErrChannelNotFound
	}

	select {
	case <-c.shutdownCh:
		return errors.New("conveyer is stopped")
	default:
	}

	select {
	case <-c.shutdownCh:
		return errors.New("conveyer is stopped")
	case ch <- payload:
		return nil
	}
}

func (c *Conveyer) Recv(channelName string) (string, error) {
	c.stateMu.RLock()
	ch, ok := c.registry[channelName]
	c.stateMu.RUnlock()

	if !ok {
		return "", ErrChannelNotFound
	}

	val, open := <-ch
	if !open {
		return UndefinedOutput, nil
	}
	return val, nil
}

package health

import "context"

type Check func(ctx context.Context) error

type Checker struct {
	checks map[string]Check
}

func New() *Checker {
	return &Checker{checks: make(map[string]Check)}
}

func (c *Checker) Register(name string, check Check) {
	c.checks[name] = check
}

func (c *Checker) Run(ctx context.Context) (ready bool, statuses map[string]string) {
	ready = true
	statuses = make(map[string]string, len(c.checks))
	for name, check := range c.checks {
		if err := check(ctx); err != nil {
			ready = false
			statuses[name] = err.Error()
			continue
		}
		statuses[name] = "ok"
	}
	return ready, statuses
}

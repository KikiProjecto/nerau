package main

import (
	"context"
	"errors"
	"fmt"
)

type applicationTask struct {
	name string
	run  func(context.Context) error
}

type applicationResult struct {
	index int
	err   error
}

// runApplication owns the long-lived application tasks. Once one task returns
// or the parent is canceled, it cancels and joins every task before returning.
func runApplication(ctx context.Context, tasks ...applicationTask) error {
	if ctx == nil {
		return errors.New("application has no context")
	}
	if len(tasks) == 0 {
		return errors.New("application has no runtime tasks")
	}
	for _, task := range tasks {
		if task.name == "" {
			return errors.New("application task has no name")
		}
		if task.run == nil {
			return fmt.Errorf("application task %q has no runner", task.name)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan applicationResult, len(tasks))
	for i, task := range tasks {
		go func(index int, task applicationTask) {
			if err := runCtx.Err(); err != nil {
				results <- applicationResult{index: index, err: err}
				return
			}
			results <- applicationResult{index: index, err: task.run(runCtx)}
		}(i, task)
	}

	first := <-results
	parentErr := ctx.Err()
	cancel()

	observed := make([]applicationResult, 0, len(tasks))
	observed = append(observed, first)
	for i := 1; i < len(tasks); i++ {
		result := <-results
		observed = append(observed, result)
	}

	for _, result := range observed {
		if result.err != nil && !errors.Is(result.err, context.Canceled) {
			return fmt.Errorf("application task %q: %w", tasks[result.index].name, result.err)
		}
	}

	if parentErr != nil {
		return parentErr
	}
	if first.err == nil {
		return fmt.Errorf("application task %q stopped unexpectedly", tasks[first.index].name)
	}
	return fmt.Errorf("application task %q stopped with context canceled", tasks[first.index].name)
}

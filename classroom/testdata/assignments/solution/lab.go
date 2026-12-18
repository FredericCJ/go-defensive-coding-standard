// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package assignments plans concurrent marking work.
package assignments

import (
	"context"
	"errors"
	"sync"
)

// schedule returns the number of 15-minute slots for each marking task.
func schedule(ctx context.Context, durations []int) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(durations) > 32 {
		return nil, errors.New("too many assignments")
	}
	jobs := make([]func() int, 0, len(durations))
	for _, minutes := range durations {
		if minutes < 1 || minutes > 1440 {
			return nil, errors.New("bad duration")
		}
		jobs = append(jobs, func() int { return (minutes + 14) / 15 })
	}
	result := execute(jobs)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// Each worker owns one output slot. The parent waits before publication.
func execute(jobs []func() int) []int {
	result := make([]int, len(jobs))
	var done sync.WaitGroup
	for i, job := range jobs {
		done.Go(func() { result[i] = job() })
	}
	done.Wait()
	return result
}

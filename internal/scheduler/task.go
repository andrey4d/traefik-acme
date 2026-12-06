/*
 *   Copyright (c) 2026 Andrey andrey4d.dev@gmail.com
 *   All rights reserved.
 */
package scheduler

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"
	"traefik-acme/internal/logger"
)

type Schedule struct {
	interval time.Duration
	filename string
	// handler - функция, которая будет вызываться при срабатывании таймера.
	handler func(logger.Logger, string) error
	log     logger.Logger
}

func New(log logger.Logger, handler func(logger.Logger, string) error, filename string, interval time.Duration) *Schedule {
	return &Schedule{
		log:      log,
		filename: filename,
		interval: interval,
		handler:  handler,
	}
}

func (s *Schedule) Start() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	// Выполнить сразу при запуске (опционально)

	if err := s.handler(s.log, s.filename); err != nil {
		s.log.Error("first handler", "error", err)
	}

	// Ticker создаёт один таймер в runtime; горутина блокируется до срабатывания.
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			s.log.Info("остановка по сигналу")
			return nil
		case <-ticker.C:
			if err := s.handler(s.log, s.filename); err != nil {
				s.log.Error("handler", "error", err)
			}
		}
	}
}

func (s *Schedule) Filename(filename string) {
	s.filename = filename
}

func (s *Schedule) Interval(interval string) error {
	ti, err := time.ParseDuration(interval)
	if err != nil {
		return fmt.Errorf("не удалось распознать интервал: %w", err)
	}
	s.interval = ti
	return nil
}

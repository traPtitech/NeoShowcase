package fakes

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/traPtitech/neoshowcase/pkg/domain"
)

var (
	_ domain.ContainerLogger = (*Logger)(nil)
	_ domain.MetricsService  = (*Metrics)(nil)
)

// Logger plays the log storage (Loki, VictoriaLogs).
type Logger struct {
	lock  sync.Mutex
	lines map[string][]*domain.ContainerLog
	// wake is closed, and replaced, when a line is added.
	wake chan struct{}
}

func NewLogger() *Logger {
	return &Logger{
		lines: make(map[string][]*domain.ContainerLog),
		wake:  make(chan struct{}),
	}
}

// Write adds a line to the log of an app. Times have to go forward.
func (l *Logger) Write(appID string, line domain.ContainerLog) {
	l.lock.Lock()
	defer l.lock.Unlock()
	l.lines[appID] = append(l.lines[appID], &line)
	close(l.wake)
	l.wake = make(chan struct{})
}

func (l *Logger) LogLimit() int { return 5000 }

func (l *Logger) Get(_ context.Context, app *domain.Application, before time.Time, limit int) ([]*domain.ContainerLog, error) {
	l.lock.Lock()
	defer l.lock.Unlock()
	var lines []*domain.ContainerLog
	for _, line := range l.lines[app.ID] {
		if line.Time.Before(before) {
			lines = append(lines, line)
		}
	}
	return lines[max(0, len(lines)-limit):], nil
}

func (l *Logger) Stream(ctx context.Context, app *domain.Application, begin time.Time) (<-chan *domain.ContainerLog, error) {
	ch := make(chan *domain.ContainerLog)
	go func() {
		defer close(ch)
		for next := 0; ; {
			l.lock.Lock()
			lines := l.lines[app.ID][next:]
			wake := l.wake
			l.lock.Unlock()

			next += len(lines)
			for _, line := range lines {
				if line.Time.Before(begin) {
					continue
				}
				select {
				case ch <- line:
				case <-ctx.Done():
					return
				}
			}
			select {
			case <-wake:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch, nil
}

// Metrics plays the metrics storage (Prometheus): every app is moderately busy.
type Metrics struct{}

func (Metrics) AvailableNames() []string { return []string{"CPU", "Memory"} }

func (Metrics) Get(_ context.Context, name string, _ *domain.Application, before time.Time, limit time.Duration) ([]*domain.AppMetric, error) {
	scale := 0.5
	if name == "Memory" {
		scale = 200 * 1000 * 1000
	}
	const step = time.Minute
	var metrics []*domain.AppMetric
	for t := before.Add(-limit); !t.After(before); t = t.Add(step) {
		wave := 0.5 + 0.25*math.Sin(float64(t.Unix())/600)
		metrics = append(metrics, &domain.AppMetric{Time: t, Value: scale * wave})
	}
	return metrics, nil
}

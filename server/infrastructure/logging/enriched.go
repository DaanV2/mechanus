package logging

import (
	"context"

	"github.com/charmbracelet/log"
)

type Enriched struct {
	prefix string
	values []any
}

func (p Enriched) Default() *log.Logger {
	return p.enrich(Default())
}

func (p Enriched) With(keyvalues ...any) Enriched {
	p.values = append(p.values, keyvalues...)

	return p
}

func (p Enriched) From(ctx context.Context) *log.Logger {
	l := From(ctx)

	return p.enrich(l)
}

func (p Enriched) enrich(l *log.Logger) *log.Logger {
	if p.prefix != "" {
		l = l.WithPrefix(p.prefix)
	}

	if len(p.values) > 0 {
		l = l.With(p.values...)
	}

	return l
}

func (p Enriched) FromUpdate(ctx context.Context) (*log.Logger, context.Context) {
	l := p.From(ctx)

	return l, Context(ctx, l)
}

// Debug prints a debug message.
func (p Enriched) Debug(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Debug(msg, keyvals...)
}

// Info prints an info message.
func (p Enriched) Info(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Info(msg, keyvals...)
}

// Warn prints a warning message.
func (p Enriched) Warn(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Warn(msg, keyvals...)
}

// Error prints an error message.
func (p Enriched) Error(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Error(msg, keyvals...)
}

// Fatal prints a fatal message and exits.
func (p Enriched) Fatal(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Fatal(msg, keyvals...)
}

// Print prints a message with no level.
func (p Enriched) Print(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Print(msg, keyvals...)
}

// Debugf prints a debug message with formatting.
func (p Enriched) Debugf(ctx context.Context, format string, args ...any) {
	p.From(ctx).Debugf(format, args...)
}

// Infof prints an info message with formatting.
func (p Enriched) Infof(ctx context.Context, format string, args ...any) {
	p.From(ctx).Infof(format, args...)
}

// Warnf prints a warning message with formatting.
func (p Enriched) Warnf(ctx context.Context, format string, args ...any) {
	p.From(ctx).Warnf(format, args...)
}

// Errorf prints an error message with formatting.
func (p Enriched) Errorf(ctx context.Context, format string, args ...any) {
	p.From(ctx).Errorf(format, args...)
}

// Fatalf prints a fatal message with formatting and exits.
func (p Enriched) Fatalf(ctx context.Context, format string, args ...any) {
	p.From(ctx).Fatalf(format, args...)
}

// Printf prints a message with no level and formatting.
func (p Enriched) Printf(ctx context.Context, format string, args ...any) {
	p.From(ctx).Printf(format, args...)
}

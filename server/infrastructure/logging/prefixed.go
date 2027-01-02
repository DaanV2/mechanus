package logging

import (
	"context"

	"github.com/charmbracelet/log"
)

type Prefixed string

func (p Prefixed) With(keyvalues ...any) Enriched {
	return Enriched{
		prefix: string(p),
		values: keyvalues,
	}
}

func (p Prefixed) Default() *log.Logger {
	return Enriched{
		prefix: string(p),
	}.Default()
}

// Example:
//
//	logger := p.From(ctx, "campaignId", campaign.ID, "campaignName", name)
func (p Prefixed) From(ctx context.Context, keyvalues ...any) *log.Logger {
	l := From(ctx).WithPrefix(string(p))
	if len(keyvalues) > 0 {
		l = l.With(keyvalues...)
	}

	return l
}

func (p Prefixed) FromUpdate(ctx context.Context) (*log.Logger, context.Context) {
	l := p.From(ctx)

	return l, Context(ctx, l)
}

// Debug prints a debug message.
func (p Prefixed) Debug(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Debug(msg, keyvals...)
}

// Info prints an info message.
func (p Prefixed) Info(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Info(msg, keyvals...)
}

// Warn prints a warning message.
func (p Prefixed) Warn(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Warn(msg, keyvals...)
}

// Error prints an error message.
func (p Prefixed) Error(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Error(msg, keyvals...)
}

// Fatal prints a fatal message and exits.
func (p Prefixed) Fatal(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Fatal(msg, keyvals...)
}

// Print prints a message with no level.
func (p Prefixed) Print(ctx context.Context, msg any, keyvals ...any) {
	p.From(ctx).Print(msg, keyvals...)
}

// Debugf prints a debug message with formatting.
func (p Prefixed) Debugf(ctx context.Context, format string, args ...any) {
	p.From(ctx).Debugf(format, args...)
}

// Infof prints an info message with formatting.
func (p Prefixed) Infof(ctx context.Context, format string, args ...any) {
	p.From(ctx).Infof(format, args...)
}

// Warnf prints a warning message with formatting.
func (p Prefixed) Warnf(ctx context.Context, format string, args ...any) {
	p.From(ctx).Warnf(format, args...)
}

// Errorf prints an error message with formatting.
func (p Prefixed) Errorf(ctx context.Context, format string, args ...any) {
	p.From(ctx).Errorf(format, args...)
}

// Fatalf prints a fatal message with formatting and exits.
func (p Prefixed) Fatalf(ctx context.Context, format string, args ...any) {
	p.From(ctx).Fatalf(format, args...)
}

// Printf prints a message with no level and formatting.
func (p Prefixed) Printf(ctx context.Context, format string, args ...any) {
	p.From(ctx).Printf(format, args...)
}

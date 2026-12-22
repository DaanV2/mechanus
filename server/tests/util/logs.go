package util_test

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/charmbracelet/log"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

// Logs is what was logged through a context of [CaptureLogs], at info and up.
type Logs struct {
	out bytes.Buffer
}

// CaptureLogs returns a context whose logger keeps its lines, to assert on them.
func CaptureLogs(ctx context.Context) (context.Context, *Logs) {
	logs := &Logs{}
	logger := log.NewWithOptions(&logs.out, log.Options{Formatter: log.JSONFormatter})

	return logging.Context(ctx, logger), logs
}

// String returns the lines as they were written, to find keys that are in a line twice.
func (l *Logs) String() string {
	return l.out.String()
}

// Lines returns the logged lines with their fields.
func (l *Logs) Lines() []map[string]any {
	ginkgo.GinkgoHelper()

	var lines []map[string]any
	for raw := range strings.Lines(l.out.String()) {
		line := map[string]any{}
		gomega.Expect(json.Unmarshal([]byte(raw), &line)).To(gomega.Succeed())
		lines = append(lines, line)
	}

	return lines
}

// Call runs a unary handler behind the interceptors, the first one outermost, as the server would.
func Call[Req, Res any](
	ctx context.Context,
	handler func(context.Context, *connect.Request[Req]) (*connect.Response[Res], error),
	req *connect.Request[Req],
	interceptors ...connect.Interceptor,
) error {
	next := connect.UnaryFunc(func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		resp, err := handler(ctx, req)
		if err != nil {
			return nil, err
		}

		return resp, nil
	})
	for _, interceptor := range slices.Backward(interceptors) {
		next = interceptor.WrapUnary(next)
	}

	_, err := next(ctx, req)

	return err
}

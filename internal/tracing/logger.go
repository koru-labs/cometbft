package tracing

import "github.com/cometbft/cometbft/libs/log"

// Logger wraps next so that a line logged while c has a current step span gets
// "trace_id" and "span_id" (lower-case hex, as Tempo shows them). Loki's derived
// field links such a JSON line to its trace. With a nil c it returns next.
func Logger(next log.Logger, c *Consensus) log.Logger {
	if c == nil {
		return next
	}
	return &traceLogger{next: next, c: c}
}

type traceLogger struct {
	next log.Logger
	c    *Consensus
}

var _ log.Logger = (*traceLogger)(nil)

func (l *traceLogger) withIDs(keyvals []any) []any {
	ids := l.c.currentIDs()
	if ids == nil {
		return keyvals
	}
	out := make([]any, 0, len(keyvals)+4)
	out = append(out, keyvals...)
	return append(out, "trace_id", ids.traceID, "span_id", ids.spanID)
}

func (l *traceLogger) Debug(msg string, keyvals ...any) {
	l.next.Debug(msg, l.withIDs(keyvals)...)
}

func (l *traceLogger) Info(msg string, keyvals ...any) {
	l.next.Info(msg, l.withIDs(keyvals)...)
}

func (l *traceLogger) Error(msg string, keyvals ...any) {
	l.next.Error(msg, l.withIDs(keyvals)...)
}

func (l *traceLogger) With(keyvals ...any) log.Logger {
	return &traceLogger{next: l.next.With(keyvals...), c: l.c}
}

func (l *traceLogger) Warn(msg string, keyvals ...any) {
	l.next.Warn(msg, l.withIDs(keyvals)...)
}

package tracing

import (
	"context"
	"sync"
	"sync/atomic"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Step names of the round step spans.
const (
	StepPropose   = "propose"
	StepPrevote   = "prevote"
	StepPrecommit = "precommit"
	StepCommit    = "commit"
)

// Consensus tracks the spans of the height a node is deciding: a `height` root
// span, the current round step span under it, and the ABCI call spans under the
// step. A nil *Consensus traces nothing: every method is a no-op on it.
//
// The consensus goroutine starts and ends the height and step spans; ABCI spans
// may be started from any goroutine, and only parent to the height being decided.
type Consensus struct {
	tracer  trace.Tracer
	chainID string
	network []byte

	mtx    sync.Mutex
	height int64
	hSpan  trace.Span
	hCtx   context.Context
	sSpan  trace.Span
	sCtx   context.Context

	// ids of the current span, read by the logger without the lock.
	ids atomic.Pointer[spanIDs]
}

type spanIDs struct {
	traceID string
	spanID  string
}

// NewConsensus returns a tracker exporting to tp, or nil when tp is nil. Its
// trace ids are derived from network (NetworkKey), or random when network is
// nil; chainID is an attribute.
func NewConsensus(tp trace.TracerProvider, chainID string, network []byte) *Consensus {
	if tp == nil {
		return nil
	}
	return &Consensus{tracer: tp.Tracer(TracerName), chainID: chainID, network: network}
}

// StartStep ends the current step span and starts a step span for (height, round),
// starting the height span first if this is a new height.
func (c *Consensus) StartStep(height int64, round int32, step string) {
	if c == nil {
		return
	}
	c.mtx.Lock()
	defer c.mtx.Unlock()
	if c.hSpan != nil && c.height != height {
		c.endHeightLocked()
	}
	if c.hSpan == nil {
		ctx := context.Background()
		if c.network != nil {
			ctx = withTraceID(ctx, HeightTraceID(c.network, height))
		}
		c.hCtx, c.hSpan = c.tracer.Start(ctx, "height",
			trace.WithNewRoot(),
			trace.WithAttributes(
				attribute.Int64("height", height),
				attribute.String("chain_id", c.chainID),
			),
		)
		c.height = height
	}
	if c.sSpan != nil {
		c.sSpan.End()
	}
	c.sCtx, c.sSpan = c.tracer.Start(c.hCtx, step, trace.WithAttributes(
		attribute.Int64("height", height),
		attribute.Int64("round", int64(round)),
	))
	c.setIDsLocked(c.sSpan)
}

// EndHeight ends the step and height spans of height, adding attrs to the height span.
func (c *Consensus) EndHeight(height int64, attrs ...attribute.KeyValue) {
	if c == nil {
		return
	}
	c.mtx.Lock()
	defer c.mtx.Unlock()
	if c.hSpan == nil || c.height != height {
		return
	}
	c.hSpan.SetAttributes(attrs...)
	c.endHeightLocked()
}

func (c *Consensus) endHeightLocked() {
	if c.sSpan != nil {
		c.sSpan.End()
	}
	c.hSpan.End()
	c.hSpan, c.hCtx, c.sSpan, c.sCtx = nil, nil, nil, nil
	c.ids.Store(nil)
}

// ABCI starts the span of an ABCI call for height under the current step and
// returns ctx carrying it, and the function that ends it with the call's error.
// A call for any other height than the one being decided (block sync, replay)
// gets no span.
func (c *Consensus) ABCI(ctx context.Context, height int64, method string) (context.Context, func(error)) {
	if c == nil {
		return ctx, func(error) {}
	}
	c.mtx.Lock()
	parent := c.sCtx
	if c.hSpan == nil || c.height != height {
		parent = nil
	}
	c.mtx.Unlock()
	if parent == nil {
		return ctx, func(error) {}
	}
	_, span := c.tracer.Start(parent, "abci."+method,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			attribute.String("method", method),
			attribute.Int64("height", height),
		),
	)
	return trace.ContextWithSpan(ctx, span), func(err error) {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		span.End()
	}
}

func (c *Consensus) setIDsLocked(span trace.Span) {
	sc := span.SpanContext()
	if !sc.IsValid() || !sc.IsSampled() {
		c.ids.Store(nil)
		return
	}
	c.ids.Store(&spanIDs{traceID: sc.TraceID().String(), spanID: sc.SpanID().String()})
}

// currentIDs returns the trace and span id of the current step span, if any.
func (c *Consensus) currentIDs() *spanIDs {
	if c == nil {
		return nil
	}
	return c.ids.Load()
}

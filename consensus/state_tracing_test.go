package consensus

import (
	"testing"

	"github.com/stretchr/testify/assert"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/cometbft/cometbft/internal/tracing"
	"github.com/cometbft/cometbft/types"
)

// A validator deciding a height alone exports a `height` span with its steps
// and the ABCI calls under them, all in the height's derived trace.
func TestStateTracesAHeight(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSpanProcessor(sr),
		sdktrace.WithIDGenerator(tracing.HeightIDGenerator()),
	)
	network := []byte("test network")
	testTracing = tracing.NewConsensus(tp, "test-chain", network)
	t.Cleanup(func() { testTracing = nil })
	cs, _ := randState(1)
	height, round := cs.Height, cs.Round

	newRoundCh := subscribe(cs.eventBus, types.EventQueryNewRound)
	startTestRound(cs, height, round)
	ensureNewRound(newRoundCh, height, round)
	ensureNewRound(newRoundCh, height+1, 0)

	byID := map[string]sdktrace.ReadOnlySpan{}
	var names []string
	traceID := tracing.HeightTraceID(network, height)
	for _, s := range sr.Ended() {
		if s.SpanContext().TraceID() != traceID {
			continue
		}
		names = append(names, s.Name())
		byID[s.SpanContext().SpanID().String()] = s
	}
	assert.Equal(t, []string{
		"abci.PrepareProposal", "propose",
		"abci.ProcessProposal", "prevote",
		"abci.ExtendVote", "precommit", // the test params enable vote extensions
		"abci.FinalizeBlock", "abci.Commit", "commit",
		"height",
	}, names)

	parentName := func(s sdktrace.ReadOnlySpan) string {
		if p, ok := byID[s.Parent().SpanID().String()]; ok {
			return p.Name()
		}
		return ""
	}
	for _, s := range sr.Ended() {
		if s.SpanContext().TraceID() != traceID {
			continue
		}
		switch s.Name() {
		case "height":
			assert.False(t, s.Parent().IsValid())
			got := map[string]any{}
			for _, kv := range s.Attributes() {
				got[string(kv.Key)] = kv.Value.AsInterface()
			}
			assert.Equal(t, height, got["height"])
			assert.Equal(t, int64(1), got["rounds"])
			assert.Equal(t, true, got["proposer"])
		case "propose", "prevote", "precommit", "commit":
			assert.Equal(t, "height", parentName(s), s.Name())
		case "abci.PrepareProposal":
			assert.Equal(t, "propose", parentName(s))
		case "abci.ProcessProposal":
			assert.Equal(t, "prevote", parentName(s))
		case "abci.ExtendVote":
			assert.Equal(t, "precommit", parentName(s))
		case "abci.FinalizeBlock", "abci.Commit":
			assert.Equal(t, "commit", parentName(s))
		}
	}
}

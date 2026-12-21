package tracing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/cometbft/cometbft/libs/log"
)

// The application derives the same ids (pitau's crates/pitau-abci): these
// vectors pin the derivation on both sides.
func TestHeightTraceIDVectors(t *testing.T) {
	genesis := bytes.Repeat([]byte{0x11}, 32)
	for _, tc := range []struct {
		network []byte
		height  int64
		want    string
	}{
		{genesis, 1, "1cb5cab47720d7754cd14db7e4675ebe"},
		{genesis, 2, "621b25bedd092961b2f6a9f6c0b52028"},
		{[]byte("chain"), 1234567, "17084b10f28c90b0aa9058bbb6ffcb02"},
	} {
		assert.Equal(t, tc.want, HeightTraceID(tc.network, tc.height).String(), "%x/%d", tc.network, tc.height)
	}
}

func TestNetworkKey(t *testing.T) {
	hash := "0x" + strings.Repeat("11", 32)
	appState := json.RawMessage(`{"evm_genesis_hash":"` + hash + `","evm_chain_id":7}`)
	assert.Equal(t, bytes.Repeat([]byte{0x11}, 32), NetworkKey("pitau-1", appState))
	// Without pitau's binding, the chain id.
	assert.Equal(t, []byte("pitau-1"), NetworkKey("pitau-1", nil))
	assert.Equal(t, []byte("pitau-1"), NetworkKey("pitau-1", json.RawMessage(`{"evm_genesis_hash":"0x12"}`)))
	assert.Equal(t, []byte("pitau-1"), NetworkKey("pitau-1", json.RawMessage(`[1,2]`)))
}

func TestConfigFromEnv(t *testing.T) {
	env := func(kv ...string) func(string) string {
		m := map[string]string{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return func(k string) string { return m[k] }
	}

	cfg, err := ConfigFromEnv(env())
	require.NoError(t, err)
	assert.Equal(t, Config{Protocol: "http/protobuf"}, cfg, "no endpoint: no export")

	cfg, err = ConfigFromEnv(env("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:4318"))
	require.NoError(t, err)
	assert.Equal(t, Config{Endpoint: "http://127.0.0.1:4318", Protocol: "http/protobuf"}, cfg)

	cfg, err = ConfigFromEnv(env(
		"OTEL_EXPORTER_OTLP_ENDPOINT", "http://a:4318",
		"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "http://b:4317",
		"OTEL_EXPORTER_OTLP_PROTOCOL", "http/protobuf",
		"OTEL_EXPORTER_OTLP_TRACES_PROTOCOL", "grpc",
	))
	require.NoError(t, err)
	assert.Equal(t, Config{Endpoint: "http://b:4317", Protocol: "grpc"}, cfg, "the per-signal variables win")

	_, err = ConfigFromEnv(env("OTEL_EXPORTER_OTLP_PROTOCOL", "http/json"))
	require.Error(t, err)
}

func TestSetupWithoutEndpointExportsNothing(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")
	tp, shutdown, err := Setup(context.Background(), log.NewNopLogger(), "node0")
	require.NoError(t, err)
	assert.Nil(t, tp)
	assert.Nil(t, NewConsensus(tp, "c", []byte("c")))
	require.NoError(t, shutdown(context.Background()))
}

// Export must never hold consensus up: with a collector that does not answer,
// starting and ending spans stays fast, as the batch processor drops what its
// queue cannot take.
func TestExportToAnUnreachableCollectorDoesNotBlock(t *testing.T) {
	for _, protocol := range []string{"http/protobuf", "grpc"} {
		t.Run(protocol, func(t *testing.T) {
			// A port nothing listens on.
			t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:9")
			t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", protocol)
			t.Setenv("OTEL_BSP_SCHEDULE_DELAY", "10")
			tp, shutdown, err := Setup(context.Background(), log.NewNopLogger(), "node0")
			require.NoError(t, err)
			require.NotNil(t, tp)

			c := NewConsensus(tp, "chain", []byte("chain"))
			start := time.Now()
			for h := int64(1); h <= 5000; h++ {
				c.StartStep(h, 0, StepPropose)
				_, end := c.ABCI(context.Background(), h, "PrepareProposal")
				end(nil)
				c.StartStep(h, 0, StepCommit)
				c.EndHeight(h)
			}
			assert.Less(t, time.Since(start), 2*time.Second, "20,000 spans took too long")

			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			_ = shutdown(ctx) // times out: the collector never answers
		})
	}
}

func newRecorder() (*tracetest.SpanRecorder, *sdktrace.TracerProvider) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSpanProcessor(sr),
		sdktrace.WithIDGenerator(HeightIDGenerator()),
	)
	return sr, tp
}

func attrs(s sdktrace.ReadOnlySpan) map[attribute.Key]attribute.Value {
	m := map[attribute.Key]attribute.Value{}
	for _, kv := range s.Attributes() {
		m[kv.Key] = kv.Value
	}
	return m
}

func TestConsensusSpans(t *testing.T) {
	sr, tp := newRecorder()
	c := NewConsensus(tp, "pitau-1", net)

	c.StartStep(1, 0, StepPropose)
	_, end := c.ABCI(context.Background(), 1, "PrepareProposal")
	end(nil)
	c.StartStep(1, 0, StepPrevote)
	_, end = c.ABCI(context.Background(), 1, "ProcessProposal")
	end(errors.New("app gone"))
	// A round change opens new step spans under the same height span.
	c.StartStep(1, 1, StepPropose)
	c.StartStep(1, 1, StepPrevote)
	c.StartStep(1, 1, StepPrecommit)
	c.StartStep(1, 1, StepCommit)
	// An ABCI call for another height (block sync) gets no span.
	_, end = c.ABCI(context.Background(), 7, "FinalizeBlock")
	end(nil)
	_, end = c.ABCI(context.Background(), 1, "FinalizeBlock")
	end(nil)
	c.EndHeight(1, attribute.Int64("rounds", 2))
	// Nothing open: no span.
	_, end = c.ABCI(context.Background(), 1, "Commit")
	end(nil)

	spans := sr.Ended()
	names := make([]string, 0, len(spans))
	byName := map[string]sdktrace.ReadOnlySpan{}
	for _, s := range spans {
		names = append(names, s.Name())
		byName[s.Name()] = s
	}
	assert.Equal(t, []string{
		"abci.PrepareProposal", "propose", "abci.ProcessProposal", "prevote",
		"propose", "prevote", "precommit", "abci.FinalizeBlock", "commit", "height",
	}, names)

	want := HeightTraceID(net, 1)
	for _, s := range spans {
		assert.Equal(t, want, s.SpanContext().TraceID(), s.Name())
	}
	height := byName["height"]
	assert.False(t, height.Parent().IsValid(), "the height span is a root")
	assert.Equal(t, int64(1), attrs(height)["height"].AsInt64())
	assert.Equal(t, "pitau-1", attrs(height)["chain_id"].AsString())
	assert.Equal(t, int64(2), attrs(height)["rounds"].AsInt64())

	commit := byName["commit"]
	assert.Equal(t, height.SpanContext().SpanID(), commit.Parent().SpanID())
	assert.Equal(t, int64(1), attrs(commit)["round"].AsInt64())

	fin := byName["abci.FinalizeBlock"]
	assert.Equal(t, commit.SpanContext().SpanID(), fin.Parent().SpanID(), "ABCI spans sit under the current step")
	assert.Equal(t, trace.SpanKindClient, fin.SpanKind())
	assert.Equal(t, "FinalizeBlock", attrs(fin)["method"].AsString())

	assert.Equal(t, codes.Error, byName["abci.ProcessProposal"].Status().Code)

	// A new height starts a new trace, and ends a height span left open.
	c.StartStep(2, 0, StepPropose)
	c.StartStep(3, 0, StepPropose)
	c.EndHeight(3)
	var h2, h3 int
	for _, s := range sr.Ended()[len(spans):] {
		switch s.SpanContext().TraceID() {
		case HeightTraceID(net, 2):
			h2++
		case HeightTraceID(net, 3):
			h3++
		}
	}
	assert.Equal(t, 2, h2)
	assert.Equal(t, 2, h3)
}

func TestNilConsensusIsANoop(t *testing.T) {
	var c *Consensus
	c.StartStep(1, 0, StepPropose)
	ctx := context.Background()
	got, end := c.ABCI(ctx, 1, "Commit")
	end(nil)
	assert.Equal(t, ctx, got)
	c.EndHeight(1)
	l := log.NewNopLogger()
	assert.Equal(t, l, Logger(l, nil))
}

var net = bytes.Repeat([]byte{0x11}, 32)

// Grafana's Loki data source links a JSON line to its trace with this regex.
var lokiTraceID = regexp.MustCompile(`"trace_id"\s*:\s*"([A-Fa-f0-9]+)"`)

func TestJSONLinesInAStepCarryItsIDs(t *testing.T) {
	_, tp := newRecorder()
	c := NewConsensus(tp, "pitau-1", net)
	var buf bytes.Buffer
	logger := Logger(log.NewTMJSONLoggerNoTS(&buf), c).With("module", "consensus")

	logger.Info("before")
	c.StartStep(5, 0, StepPrevote)
	logger.With("height", 5).Info("inside", "k", "v")
	c.EndHeight(5)
	logger.Info("after")

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	require.Len(t, lines, 3)
	assert.NotContains(t, lines[0], "trace_id")
	assert.NotContains(t, lines[2], "trace_id")

	var inside map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[1]), &inside), lines[1])
	m := lokiTraceID.FindStringSubmatch(lines[1])
	require.NotNil(t, m, lines[1])
	assert.Equal(t, HeightTraceID(net, 5).String(), m[1])
	assert.Equal(t, m[1], inside["trace_id"])
	assert.Len(t, inside["span_id"], 16)
	assert.Equal(t, "v", inside["k"])
	assert.Equal(t, "consensus", inside["module"])
}

func TestRateLimitedHandler(t *testing.T) {
	var buf bytes.Buffer
	h := newRateLimitedHandler(log.NewTMJSONLoggerNoTS(&buf), time.Hour)
	for i := 0; i < 10; i++ {
		h.Handle(errors.New("collector down"))
	}
	assert.Equal(t, 1, strings.Count(buf.String(), "collector down"))
}

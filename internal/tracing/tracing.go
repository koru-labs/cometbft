// Package tracing exports OpenTelemetry spans of CometBFT's consensus work: one
// `height` span per height, a span per round step, and a span per ABCI call the
// consensus makes. Export is configured with the standard OTEL_* environment
// variables and is off when no OTLP endpoint is set.
//
// A height's trace id is derived from the EVM genesis hash and the height
// (HeightTraceID), so every node's spans for one height, and pitau's, which
// derives the same id, land in one trace. They share no parent span.
package tracing

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/cometbft/cometbft/libs/log"
)

// DefaultServiceName is the OTLP service.name when OTEL_SERVICE_NAME is not set.
const DefaultServiceName = "cometbft"

// TracerName is the instrumentation scope of CometBFT's spans.
const TracerName = "github.com/cometbft/cometbft/consensus"

// traceIDDomain separates the derived trace ids from any other use of the hash.
// The application derives the same ids: change it only together with pitau.
const traceIDDomain = "pitau-trace/v1"

// HeightTraceID returns the trace id of a height: the first 16 bytes of
// SHA-256("pitau-trace/v1" || network || height as 8 bytes, big-endian), where
// network is NetworkKey: the 32 raw bytes of the EVM genesis hash. Only trace
// ids are derived; span ids stay random.
func HeightTraceID(network []byte, height int64) trace.TraceID {
	h := sha256.New()
	h.Write([]byte(traceIDDomain))
	h.Write(network)
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(height))
	h.Write(b[:])
	var id trace.TraceID
	copy(id[:], h.Sum(nil))
	return id
}

// NetworkKey returns what a network's trace ids are derived from: the 32 raw
// bytes of the genesis app_state's "evm_genesis_hash", pitau's genesis binding,
// which pitau checks equals its own EVM genesis hash and derives the same ids
// from. It accepts the hex with or without "0x" and in either case. Without a
// parsable 32-byte hash it returns nil: CometBFT then uses random trace ids, which
// do not link to pitau's spans.
func NetworkKey(appState json.RawMessage) []byte {
	var binding struct {
		EVMGenesisHash string `json:"evm_genesis_hash"`
	}
	if len(appState) == 0 || json.Unmarshal(appState, &binding) != nil {
		return nil
	}
	raw := strings.TrimPrefix(strings.TrimPrefix(binding.EVMGenesisHash, "0x"), "0X")
	b, err := hex.DecodeString(raw)
	if err != nil || len(b) != 32 {
		return nil
	}
	return b
}

// The OTLP transports.
const (
	ProtocolHTTP = "http/protobuf"
	ProtocolGRPC = "grpc"
)

// Config is the export configuration read from the environment.
type Config struct {
	// Endpoint is OTEL_EXPORTER_OTLP_TRACES_ENDPOINT or OTEL_EXPORTER_OTLP_ENDPOINT;
	// empty means no export.
	Endpoint string
	// Protocol is "http/protobuf" (the default) or "grpc".
	Protocol string
}

// ConfigFromEnv reads the endpoint and protocol the way the OpenTelemetry
// specification does: the per-signal variable first, then the general one.
func ConfigFromEnv(getenv func(string) string) (Config, error) {
	first := func(names ...string) string {
		for _, n := range names {
			if v := strings.TrimSpace(getenv(n)); v != "" {
				return v
			}
		}
		return ""
	}
	cfg := Config{
		Endpoint: first("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "OTEL_EXPORTER_OTLP_ENDPOINT"),
		Protocol: first("OTEL_EXPORTER_OTLP_TRACES_PROTOCOL", "OTEL_EXPORTER_OTLP_PROTOCOL"),
	}
	switch cfg.Protocol {
	case "", "http", ProtocolHTTP:
		cfg.Protocol = ProtocolHTTP
	case ProtocolGRPC:
	default:
		return Config{}, fmt.Errorf("OTEL_EXPORTER_OTLP_PROTOCOL=%q: expected http/protobuf or grpc", cfg.Protocol)
	}
	return cfg, nil
}

// Setup installs a global tracer provider exporting over OTLP when an endpoint
// is configured, and returns the function that flushes and stops it. Without an
// endpoint it installs nothing, and returns a nil provider and a no-op. Spans are exported by a
// batch processor that drops spans when its queue is full: export never blocks
// consensus. Export errors are logged, at most once a minute.
func Setup(
	ctx context.Context,
	logger log.Logger,
	instanceID string,
) (trace.TracerProvider, func(context.Context) error, error) {
	cfg, err := ConfigFromEnv(os.Getenv)
	if err != nil {
		return nil, nil, err
	}
	if cfg.Endpoint == "" {
		return nil, func(context.Context) error { return nil }, nil
	}

	var exp sdktrace.SpanExporter
	switch cfg.Protocol {
	case ProtocolGRPC:
		exp, err = otlptracegrpc.New(ctx)
	default:
		exp, err = otlptracehttp.New(ctx)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("creating the OTLP %s exporter: %w", cfg.Protocol, err)
	}

	res, err := newResource(ctx, instanceID)
	if err != nil {
		return nil, nil, err
	}

	tp := sdktrace.NewTracerProvider(
		// The default BlockOnQueueFull is false: a full queue drops spans.
		// OTEL_BSP_* variables tune the queue, batch size and delay.
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
		sdktrace.WithIDGenerator(HeightIDGenerator()),
	)
	otel.SetTracerProvider(tp)
	otel.SetErrorHandler(newRateLimitedHandler(logger, time.Minute))
	logger.Info("exporting traces over OTLP", "endpoint", cfg.Endpoint, "protocol", cfg.Protocol)
	return tp, tp.Shutdown, nil
}

// newResource: service.name cometbft and service.instance.id the node's moniker,
// both overridable by OTEL_SERVICE_NAME and OTEL_RESOURCE_ATTRIBUTES, plus the host.
func newResource(ctx context.Context, instanceID string) (*resource.Resource, error) {
	attrs := []attribute.KeyValue{attribute.String("service.name", DefaultServiceName)}
	if instanceID != "" {
		attrs = append(attrs, attribute.String("service.instance.id", instanceID))
	}
	res, err := resource.New(ctx,
		resource.WithAttributes(attrs...),
		resource.WithHost(),
		resource.WithFromEnv(),
	)
	if err != nil && !errors.Is(err, resource.ErrPartialResource) {
		return nil, fmt.Errorf("building the OTLP resource: %w", err)
	}
	return res, nil
}

type traceIDKey struct{}

// withTraceID makes the root span started with the returned context take id as its trace id.
func withTraceID(ctx context.Context, id trace.TraceID) context.Context {
	return context.WithValue(ctx, traceIDKey{}, id)
}

// HeightIDGenerator returns the id generator of CometBFT's tracer provider: a
// `height` span gets its height's HeightTraceID. Tests building their own
// provider need it for the derived ids.
func HeightIDGenerator() sdktrace.IDGenerator {
	return heightIDGenerator{}
}

// heightIDGenerator gives a root span the trace id withTraceID put in its
// context, and random ids otherwise.
type heightIDGenerator struct{}

func (heightIDGenerator) NewIDs(ctx context.Context) (trace.TraceID, trace.SpanID) {
	tid, ok := ctx.Value(traceIDKey{}).(trace.TraceID)
	if !ok || !tid.IsValid() {
		tid = randomTraceID()
	}
	return tid, randomSpanID()
}

func (heightIDGenerator) NewSpanID(context.Context, trace.TraceID) trace.SpanID {
	return randomSpanID()
}

func randomTraceID() trace.TraceID {
	var id trace.TraceID
	for !id.IsValid() {
		_, _ = rand.Read(id[:])
	}
	return id
}

func randomSpanID() trace.SpanID {
	var id trace.SpanID
	for !id.IsValid() {
		_, _ = rand.Read(id[:])
	}
	return id
}

// rateLimitedHandler logs OpenTelemetry errors (an unreachable collector, a
// dropped batch) at most once per interval, so a missing collector does not flood
// the log.
type rateLimitedHandler struct {
	logger   log.Logger
	interval time.Duration

	mtx     sync.Mutex
	last    time.Time
	dropped int
}

func newRateLimitedHandler(logger log.Logger, interval time.Duration) *rateLimitedHandler {
	return &rateLimitedHandler{logger: logger, interval: interval}
}

func (h *rateLimitedHandler) Handle(err error) {
	h.mtx.Lock()
	now := time.Now()
	if !h.last.IsZero() && now.Sub(h.last) < h.interval {
		h.dropped++
		h.mtx.Unlock()
		return
	}
	suppressed := h.dropped
	h.last, h.dropped = now, 0
	h.mtx.Unlock()
	h.logger.Error("OpenTelemetry export error", "err", err, "suppressed", suppressed)
}

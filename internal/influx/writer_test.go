package influx

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/voska/toktap/internal/proxy"
	"github.com/voska/toktap/internal/sse"
)

type mockWriteAPI struct {
	points []string
}

func (m *mockWriteAPI) WriteRecord(line string) {
	m.points = append(m.points, line)
}

func (m *mockWriteAPI) Flush() {}

func (m *mockWriteAPI) Errors() <-chan error {
	return make(chan error)
}

func TestWriteUsageTagKeys(t *testing.T) {
	mock := &mockWriteAPI{}
	w := &Writer{api: mock}
	meta := proxy.Metadata{Provider: "anthropic", Device: "raptor", Harness: "claude-code", AuthType: "oauth"}
	for _, id := range []string{"", uuid.NewString()} {
		w.WriteUsage(sse.UsageData{Model: "claude-opus-4-6"}, meta, 0, 100, 200, time.Now(), id)
	}

	if len(mock.points) != 2 {
		t.Fatalf("got %d points, want 2", len(mock.points))
	}
	for _, line := range mock.points {
		series, _, _ := strings.Cut(line, " ")
		_, tags, _ := strings.Cut(series, ",")
		for tag := range strings.SplitSeq(tags, ",") {
			key, _, _ := strings.Cut(tag, "=")
			switch key {
			case "provider", "model", "device", "harness", "auth_type":
			default:
				t.Errorf("unexpected tag %q in %s", key, line)
			}
		}
	}
}

func TestWriteUsage(t *testing.T) {
	mock := &mockWriteAPI{}
	w := &Writer{api: mock}

	w.WriteUsage(sse.UsageData{
		Model:               "claude-opus-4-6",
		InputTokens:         100,
		OutputTokens:        50,
		CacheReadTokens:     200,
		CacheCreationTokens: 10,
	}, proxy.Metadata{
		Provider: "anthropic",
		Device:   "raptor",
		Harness:  "claude-code",
		AuthType: "oauth",
	}, 0.058, 1500, 200, time.Now(), "test-request-id")

	if len(mock.points) != 1 {
		t.Fatalf("got %d points, want 1", len(mock.points))
	}
	line := mock.points[0]
	if line == "" {
		t.Error("empty line protocol")
	}
	for _, want := range []string{
		"llm_usage",
		"provider=anthropic",
		"model=claude-opus-4-6",
		"device=raptor",
		"harness=claude-code",
		`request_id="test-request-id"`,
		"input_tokens=100i",
		"output_tokens=50i",
		"cost_usd=0.058",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("line protocol missing %q:\n  %s", want, line)
		}
	}
}

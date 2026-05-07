package admission

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	fwkdl "sigs.k8s.io/gateway-api-inference-extension/pkg/epp/framework/interface/datalayer"
	"sigs.k8s.io/gateway-api-inference-extension/pkg/epp/framework/interface/plugin"
	schedulingtypes "sigs.k8s.io/gateway-api-inference-extension/pkg/epp/framework/interface/scheduling"
	"k8s.io/apimachinery/pkg/types"
)

func makeEndpoint(name string, queueDepth int, kvUtil float64) schedulingtypes.Endpoint {
	return schedulingtypes.NewEndpoint(
		&fwkdl.EndpointMetadata{
			NamespacedName: types.NamespacedName{Namespace: "default", Name: name},
			PodName:        name,
		},
		&fwkdl.Metrics{
			WaitingQueueSize:    queueDepth,
			KVCacheUsagePercent: kvUtil,
		},
		nil,
	)
}

func makeNilMetricsEndpoint(name string) schedulingtypes.Endpoint {
	return schedulingtypes.NewEndpoint(
		&fwkdl.EndpointMetadata{
			NamespacedName: types.NamespacedName{Namespace: "default", Name: name},
			PodName:        name,
		},
		nil,
		nil,
	)
}

func newTestAdmitter() *QuinticShedAdmitter {
	return &QuinticShedAdmitter{
		typedName: plugin.TypedName{Type: QuinticShedAdmitterType, Name: "test"},
		params: quinticShedAdmitterParameters{
			QueueDepthThreshold:  5.0,
			KVCacheUtilThreshold: 0.8,
			Power:                5.0,
			K:                    300.0,
		},
	}
}

func TestFactory(t *testing.T) {
	t.Run("default parameters", func(t *testing.T) {
		p, err := QuinticShedAdmitterFactory("test", nil, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		admitter := p.(*QuinticShedAdmitter)
		if admitter.params.QueueDepthThreshold != 5.0 {
			t.Errorf("QueueDepthThreshold = %v, want 5.0", admitter.params.QueueDepthThreshold)
		}
		if admitter.params.KVCacheUtilThreshold != 0.8 {
			t.Errorf("KVCacheUtilThreshold = %v, want 0.8", admitter.params.KVCacheUtilThreshold)
		}
		if admitter.params.Power != 5.0 {
			t.Errorf("Power = %v, want 5.0", admitter.params.Power)
		}
		if admitter.params.K != 300.0 {
			t.Errorf("K = %v, want 300.0", admitter.params.K)
		}
		if admitter.TypedName().Type != QuinticShedAdmitterType {
			t.Errorf("type = %v, want %v", admitter.TypedName().Type, QuinticShedAdmitterType)
		}
		if admitter.TypedName().Name != "test" {
			t.Errorf("name = %v, want test", admitter.TypedName().Name)
		}
	})

	t.Run("custom parameters", func(t *testing.T) {
		params := `{"queueDepthThreshold":10,"kvCacheUtilThreshold":0.9,"power":3,"k":100}`
		p, err := QuinticShedAdmitterFactory("custom", json.RawMessage(params), nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		admitter := p.(*QuinticShedAdmitter)
		if admitter.params.Power != 3.0 {
			t.Errorf("Power = %v, want 3.0", admitter.params.Power)
		}
		if admitter.params.K != 100.0 {
			t.Errorf("K = %v, want 100.0", admitter.params.K)
		}
	})

	t.Run("invalid parameters", func(t *testing.T) {
		_, err := QuinticShedAdmitterFactory("bad", json.RawMessage(`{invalid`), nil)
		if err == nil {
			t.Fatal("expected error for invalid JSON")
		}
	})
}

func TestAdmitRequest_ProtectedPriority(t *testing.T) {
	admitter := newTestAdmitter()
	// High saturation — should still admit protected requests
	pods := []schedulingtypes.Endpoint{
		makeEndpoint("pod-0", 5, 0.8), // saturation = 1.0
	}

	tests := []struct {
		name     string
		priority int
	}{
		{"critical", 100},
		{"standard", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &schedulingtypes.LLMRequest{
				RequestId:  "req-1",
				Objectives: schedulingtypes.RequestObjectives{Priority: tt.priority},
			}
			err := admitter.AdmitRequest(context.Background(), req, pods)
			if err != nil {
				t.Errorf("expected admit for priority %d, got reject: %v", tt.priority, err)
			}
		})
	}
}

func TestAdmitRequest_NilRequest(t *testing.T) {
	admitter := newTestAdmitter()
	err := admitter.AdmitRequest(context.Background(), nil, nil)
	if err != nil {
		t.Errorf("expected admit for nil request, got: %v", err)
	}
}

func TestAdmitRequest_NoPods(t *testing.T) {
	admitter := newTestAdmitter()
	req := &schedulingtypes.LLMRequest{
		RequestId:  "req-1",
		Objectives: schedulingtypes.RequestObjectives{Priority: -50},
	}
	err := admitter.AdmitRequest(context.Background(), req, nil)
	if err != nil {
		t.Errorf("expected admit for no pods, got: %v", err)
	}
}

func TestAdmitRequest_LowSaturationAdmits(t *testing.T) {
	admitter := newTestAdmitter()
	// saturation = max(0/5.0, 0/0.8) = 0 → p = 0^5 * 300 = 0
	pods := []schedulingtypes.Endpoint{makeEndpoint("pod-0", 0, 0.0)}

	for i := 0; i < 100; i++ {
		req := &schedulingtypes.LLMRequest{
			RequestId:  "req-low",
			Objectives: schedulingtypes.RequestObjectives{Priority: -10},
		}
		err := admitter.AdmitRequest(context.Background(), req, pods)
		if err != nil {
			t.Fatalf("expected admit at zero saturation, got: %v", err)
		}
	}
}

func TestAdmitRequest_FullSaturationRejects(t *testing.T) {
	admitter := newTestAdmitter()
	// saturation = max(5/5.0, 0.8/0.8) = 1.0 → p = 1.0^5 * 300 = 300 → clamped to 1.0
	pods := []schedulingtypes.Endpoint{makeEndpoint("pod-0", 5, 0.8)}

	rejected := 0
	trials := 100
	for i := 0; i < trials; i++ {
		req := &schedulingtypes.LLMRequest{
			RequestId:  "req-sat",
			Objectives: schedulingtypes.RequestObjectives{Priority: -50},
		}
		if err := admitter.AdmitRequest(context.Background(), req, pods); err != nil {
			rejected++
		}
	}
	if rejected != trials {
		t.Errorf("expected all %d requests rejected at full saturation, got %d rejected", trials, rejected)
	}
}

func TestAdmitRequest_NilMetricsTreatedAsFullyLoaded(t *testing.T) {
	admitter := newTestAdmitter()
	// nil metrics → saturation = 1.0 → p = 1.0^5 * 300 = 300 → 1.0
	pods := []schedulingtypes.Endpoint{
		makeNilMetricsEndpoint("pod-0"),
		makeNilMetricsEndpoint("pod-1"),
	}

	rejected := 0
	trials := 100
	for i := 0; i < trials; i++ {
		req := &schedulingtypes.LLMRequest{
			RequestId:  "req-nil",
			Objectives: schedulingtypes.RequestObjectives{Priority: -10},
		}
		if err := admitter.AdmitRequest(context.Background(), req, pods); err != nil {
			rejected++
		}
	}
	if rejected != trials {
		t.Errorf("expected all rejected with nil metrics (sat=1.0), got %d/%d rejected", rejected, trials)
	}
}

func TestAdmitRequest_AllNegativePrioritiesDroppingPossible(t *testing.T) {
	admitter := newTestAdmitter()
	// saturation ~ 0.5 → p = 0.5^5 * 300 = 0.03125 * 300 = 9.375 → 1.0
	// At sat=0.5, p is capped at 1.0, so all droppable should be rejected
	pods := []schedulingtypes.Endpoint{makeEndpoint("pod-0", 0, 0.4)} // kvRatio = 0.4/0.8 = 0.5

	priorities := []int{-10, -50, -1, -100}
	for _, pri := range priorities {
		rejected := 0
		trials := 50
		for i := 0; i < trials; i++ {
			req := &schedulingtypes.LLMRequest{
				RequestId:  "req-droppable",
				Objectives: schedulingtypes.RequestObjectives{Priority: pri},
			}
			if err := admitter.AdmitRequest(context.Background(), req, pods); err != nil {
				rejected++
			}
		}
		if rejected != trials {
			t.Errorf("priority=%d: expected all %d rejected at sat=0.5 (p=1.0), got %d rejected", pri, trials, rejected)
		}
	}
}

func TestComputeSaturation(t *testing.T) {
	admitter := newTestAdmitter()

	t.Run("empty pods", func(t *testing.T) {
		sat := admitter.computeSaturation(nil)
		if sat != 0.0 {
			t.Errorf("expected 0.0 for empty pods, got %v", sat)
		}
	})

	t.Run("queue dominated", func(t *testing.T) {
		// qRatio = 3/5.0 = 0.6, kvRatio = 0.1/0.8 = 0.125 → max = 0.6
		pods := []schedulingtypes.Endpoint{makeEndpoint("pod-0", 3, 0.1)}
		sat := admitter.computeSaturation(pods)
		expected := 0.6
		if math.Abs(sat-expected) > 0.001 {
			t.Errorf("saturation = %v, want ~%v", sat, expected)
		}
	})

	t.Run("kv dominated", func(t *testing.T) {
		// qRatio = 1/5.0 = 0.2, kvRatio = 0.72/0.8 = 0.9 → max = 0.9
		pods := []schedulingtypes.Endpoint{makeEndpoint("pod-0", 1, 0.72)}
		sat := admitter.computeSaturation(pods)
		expected := 0.9
		if math.Abs(sat-expected) > 0.001 {
			t.Errorf("saturation = %v, want ~%v", sat, expected)
		}
	})

	t.Run("multiple pods averaged", func(t *testing.T) {
		// pod0: max(2/5, 0.2/0.8) = max(0.4, 0.25) = 0.4
		// pod1: max(4/5, 0.6/0.8) = max(0.8, 0.75) = 0.8
		// avg = (0.4+0.8)/2 = 0.6
		pods := []schedulingtypes.Endpoint{
			makeEndpoint("pod-0", 2, 0.2),
			makeEndpoint("pod-1", 4, 0.6),
		}
		sat := admitter.computeSaturation(pods)
		expected := 0.6
		if math.Abs(sat-expected) > 0.001 {
			t.Errorf("saturation = %v, want ~%v", sat, expected)
		}
	})

	t.Run("nil metrics adds 1.0", func(t *testing.T) {
		// pod0: nil → 1.0, pod1: max(0/5, 0/0.8) = 0 → avg = 0.5
		pods := []schedulingtypes.Endpoint{
			makeNilMetricsEndpoint("pod-0"),
			makeEndpoint("pod-1", 0, 0.0),
		}
		sat := admitter.computeSaturation(pods)
		expected := 0.5
		if math.Abs(sat-expected) > 0.001 {
			t.Errorf("saturation = %v, want ~%v", sat, expected)
		}
	})
}

func TestWithName(t *testing.T) {
	admitter := newTestAdmitter()
	admitter.WithName("my-instance")
	if admitter.TypedName().Name != "my-instance" {
		t.Errorf("name = %v, want my-instance", admitter.TypedName().Name)
	}
}

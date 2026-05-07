// Package admission provides admission control plugins for the llm-d inference scheduler.
package admission

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"

	"sigs.k8s.io/controller-runtime/pkg/log"
	logutil "sigs.k8s.io/gateway-api-inference-extension/pkg/common/observability/logging"
	"sigs.k8s.io/gateway-api-inference-extension/pkg/epp/framework/interface/plugin"
	"sigs.k8s.io/gateway-api-inference-extension/pkg/epp/framework/interface/requestcontrol"
	schedulingtypes "sigs.k8s.io/gateway-api-inference-extension/pkg/epp/framework/interface/scheduling"
)

const QuinticShedAdmitterType = "quintic-shed-admitter"

var _ requestcontrol.AdmissionPlugin = &QuinticShedAdmitter{}

type quinticShedAdmitterParameters struct {
	QueueDepthThreshold  float64 `json:"queueDepthThreshold"`
	KVCacheUtilThreshold float64 `json:"kvCacheUtilThreshold"`
	Power                float64 `json:"power"`
	K                    float64 `json:"k"`
}

// QuinticShedAdmitter implements binary-tier probabilistic admission control
// using a quintic power-law probability curve. Protected requests (priority >= 0)
// are always admitted; droppable requests (priority < 0) are rejected with
// probability min(sat^power * k, 1.0).
type QuinticShedAdmitter struct {
	typedName plugin.TypedName
	params    quinticShedAdmitterParameters
}

// QuinticShedAdmitterFactory creates a new QuinticShedAdmitter from config parameters.
func QuinticShedAdmitterFactory(name string, rawParameters json.RawMessage, handle plugin.Handle) (plugin.Plugin, error) {
	params := quinticShedAdmitterParameters{
		QueueDepthThreshold:  5.0,
		KVCacheUtilThreshold: 0.8,
		Power:                5.0,
		K:                    300.0,
	}
	if rawParameters != nil {
		if err := json.Unmarshal(rawParameters, &params); err != nil {
			return nil, fmt.Errorf("failed to parse parameters for '%s' plugin: %w", QuinticShedAdmitterType, err)
		}
	}

	logger := log.Log.WithName(QuinticShedAdmitterType)
	logger.V(logutil.TRACE).Info("Creating QuinticShedAdmitter",
		"name", name,
		"queueDepthThreshold", params.QueueDepthThreshold,
		"kvCacheUtilThreshold", params.KVCacheUtilThreshold,
		"power", params.Power,
		"k", params.K,
	)

	return &QuinticShedAdmitter{
		typedName: plugin.TypedName{Type: QuinticShedAdmitterType, Name: name},
		params:    params,
	}, nil
}

// TypedName returns the plugin's type and instance name.
func (q *QuinticShedAdmitter) TypedName() plugin.TypedName {
	return q.typedName
}

// WithName sets the instance name and returns the receiver for chaining.
func (q *QuinticShedAdmitter) WithName(name string) *QuinticShedAdmitter {
	q.typedName.Name = name
	return q
}

// AdmitRequest implements requestcontrol.AdmissionPlugin.
//
// Decision logic:
//   - priority >= 0 (critical, standard): always admit
//   - priority < 0  (sheddable, batch, background): p = min(sat^power * k, 1.0)
func (q *QuinticShedAdmitter) AdmitRequest(ctx context.Context, request *schedulingtypes.LLMRequest, pods []schedulingtypes.Endpoint) error {
	logger := log.FromContext(ctx).WithName(q.typedName.String())
	traceLogger := logger.V(logutil.TRACE)

	if request == nil {
		traceLogger.Info("request is nil, admitting")
		return nil
	}

	priority := request.Objectives.Priority
	requestID := request.RequestId

	if priority >= 0 {
		traceLogger.Info("protected priority, admitting", "requestID", requestID, "priority", priority)
		return nil
	}

	if len(pods) == 0 {
		traceLogger.Info("no pods available, admitting", "requestID", requestID)
		return nil
	}

	sat := q.computeSaturation(pods)

	satPow := math.Pow(sat, q.params.Power)
	p := satPow * q.params.K
	if p > 1.0 {
		p = 1.0
	}

	if p > 0 && rand.Float64() < p {
		logger.V(logutil.DEBUG).Info("rejecting request",
			"requestID", requestID, "priority", priority, "saturation", sat, "probability", p)
		return fmt.Errorf("quintic-shed: rejecting priority=%d sat=%.3f p=%.2f", priority, sat, p)
	}

	traceLogger.Info("admitting after probability check",
		"requestID", requestID, "saturation", sat, "probability", p)
	return nil
}

// computeSaturation computes pool-average saturation:
// avg across pods of max(WaitingQueueSize/queueDepthThreshold, KVCacheUsagePercent/kvCacheUtilThreshold).
// Nil metrics (cold-start pods) contribute 1.0 to the total.
func (q *QuinticShedAdmitter) computeSaturation(pods []schedulingtypes.Endpoint) float64 {
	n := len(pods)
	if n == 0 {
		return 0.0
	}
	var total float64
	for _, pod := range pods {
		m := pod.GetMetrics()
		if m == nil {
			total += 1.0
			continue
		}
		qRatio := float64(m.WaitingQueueSize) / q.params.QueueDepthThreshold
		kvRatio := m.KVCacheUsagePercent / q.params.KVCacheUtilThreshold
		if qRatio > kvRatio {
			total += qRatio
		} else {
			total += kvRatio
		}
	}
	return total / float64(n)
}

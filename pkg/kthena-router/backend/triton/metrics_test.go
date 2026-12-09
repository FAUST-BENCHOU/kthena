/*
Copyright The Volcano Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package triton

import (
	"testing"

	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"

	"github.com/volcano-sh/kthena/pkg/kthena-router/utils"
)

func gaugeMetricFamily(values ...float64) *dto.MetricFamily {
	family := &dto.MetricFamily{}
	for _, value := range values {
		v := value
		family.Metric = append(family.Metric, &dto.Metric{Gauge: &dto.Gauge{Value: &v}})
	}
	return family
}

func TestGetCountMetricsInfoPrefersVLLMWaiting(t *testing.T) {
	engine := NewTritonEngine()
	got := engine.GetCountMetricsInfo(map[string]*dto.MetricFamily{
		VLLMRequestWaitingNum: gaugeMetricFamily(2),
		PendingRequestCount:   gaugeMetricFamily(99),
	})
	assert.Equal(t, map[string]float64{
		utils.RequestWaitingNum: 2,
	}, got)
}

func TestGetCountMetricsInfoSumsLabeledSeries(t *testing.T) {
	engine := NewTritonEngine()
	got := engine.GetCountMetricsInfo(map[string]*dto.MetricFamily{
		PendingRequestCount: gaugeMetricFamily(3, 4),
	})
	assert.Equal(t, map[string]float64{
		utils.RequestWaitingNum: 7,
	}, got)
}

func TestGetCountMetricsInfoTritonNativeFallback(t *testing.T) {
	engine := NewTritonEngine()
	got := engine.GetCountMetricsInfo(map[string]*dto.MetricFamily{
		PendingRequestCount: gaugeMetricFamily(7),
	})
	assert.Equal(t, map[string]float64{
		utils.RequestWaitingNum: 7,
	}, got)
}

func TestGetCountMetricsInfoEmpty(t *testing.T) {
	engine := NewTritonEngine()
	got := engine.GetCountMetricsInfo(map[string]*dto.MetricFamily{})
	assert.Empty(t, got)
}

func TestGetHistogramPodMetricsUsesTPOTName(t *testing.T) {
	engine := NewTritonEngine()
	sum := 10.0
	count := uint64(2)
	family := &dto.MetricFamily{
		Metric: []*dto.Metric{
			{Histogram: &dto.Histogram{SampleSum: &sum, SampleCount: &count}},
		},
	}
	got, hist := engine.GetHistogramPodMetrics(map[string]*dto.MetricFamily{
		VLLMTPOT: family,
		VLLMTTFT: family,
	}, nil)
	assert.Equal(t, 0.0, got[utils.TPOT])
	assert.Equal(t, 0.0, got[utils.TTFT])
	assert.Contains(t, hist, utils.TPOT)
	assert.Contains(t, hist, utils.TTFT)
}

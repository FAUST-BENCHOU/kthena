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
	dto "github.com/prometheus/client_model/go"
	corev1 "k8s.io/api/core/v1"

	"github.com/volcano-sh/kthena/pkg/kthena-router/backend/metrics"
	"github.com/volcano-sh/kthena/pkg/kthena-router/backend/vllm"
	"github.com/volcano-sh/kthena/pkg/kthena-router/utils"
)

// Default OpenAI-compatible frontend port used by Triton's python/openai server.
const DefaultOpenAIPort uint32 = 9000

// Metrics scraped from Triton's OpenAI frontend /metrics.
//
// With Triton's vLLM backend and REPORT_CUSTOM_METRICS enabled, selected
// vllm:* series appear (token counters + latency histograms). Gauge-style load
// signals such as kv_cache_usage / num_requests_running are typically absent;
// waiting falls back to Triton's native nv_inference_pending_request_count.
var (
	PendingRequestCount = "nv_inference_pending_request_count"

	VLLMRequestWaitingNum = "vllm:num_requests_waiting"
	VLLMTTFT              = "vllm:time_to_first_token_seconds"
	VLLMTPOT              = "vllm:time_per_output_token_seconds"
)

type tritonEngine struct{}

func NewTritonEngine() *tritonEngine {
	return &tritonEngine{}
}

func (engine *tritonEngine) GetPodMetrics(pod *corev1.Pod, port uint32) (map[string]*dto.MetricFamily, error) {
	if port == 0 {
		port = DefaultOpenAIPort
	}
	url := metrics.PodEndpointURL(pod.Status.PodIP, port, "/metrics")
	return metrics.ParseMetricsURL(url)
}

func (engine *tritonEngine) GetCountMetricsInfo(allMetrics map[string]*dto.MetricFamily) map[string]float64 {
	wantMetrics := make(map[string]float64)

	if sum, ok := sumGauges(allMetrics, VLLMRequestWaitingNum); ok {
		wantMetrics[utils.RequestWaitingNum] = sum
	} else if sum, ok := sumGauges(allMetrics, PendingRequestCount); ok {
		// Native Triton queue depth before the backend instance; useful when
		// the vLLM backend does not export num_requests_waiting.
		wantMetrics[utils.RequestWaitingNum] = sum
	}

	return wantMetrics
}

func (engine *tritonEngine) GetHistogramPodMetrics(allMetrics map[string]*dto.MetricFamily, previousHistogram map[string]*dto.Histogram) (map[string]float64, map[string]*dto.Histogram) {
	wantMetrics := make(map[string]float64)
	histogramMetrics := make(map[string]*dto.Histogram)

	for metricName, canonical := range map[string]string{
		VLLMTPOT: utils.TPOT,
		VLLMTTFT: utils.TTFT,
	} {
		metricInfo, exist := allMetrics[metricName]
		if !exist || len(metricInfo.Metric) == 0 {
			continue
		}
		histogramMetrics[canonical] = metrics.MergeHistograms(metricInfo.Metric)
		for _, metric := range metricInfo.Metric {
			histogramMetrics[metrics.SeriesKey(canonical, metric)] = metric.GetHistogram()
		}
		if previousHistogram[canonical] == nil {
			wantMetrics[canonical] = float64(0.0)
		} else {
			wantMetrics[canonical] = metrics.SeriesPeriodAvg(canonical, metricInfo.Metric, previousHistogram)
		}
	}

	return wantMetrics, histogramMetrics
}

func (engine *tritonEngine) GetPodModels(pod *corev1.Pod, port uint32) ([]string, error) {
	if port == 0 {
		port = DefaultOpenAIPort
	}
	return vllm.FetchPodModels(pod.Status.PodIP, port)
}

func sumGauges(all map[string]*dto.MetricFamily, srcName string) (float64, bool) {
	metricInfo, exist := all[srcName]
	if !exist || len(metricInfo.Metric) == 0 {
		return 0, false
	}
	var total float64
	for _, metric := range metricInfo.Metric {
		total += metric.GetGauge().GetValue()
	}
	return total, true
}

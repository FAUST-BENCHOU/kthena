# Triton OpenAI Frontend

Use [Triton Inference Server](https://github.com/triton-inference-server/server) with its **OpenAI frontend** (`/v1/*`) and the **vLLM backend**. Kthena treats this as `InferenceEngine: Triton`. The router does **not** call Triton's native `/v2` inference API.

## What is supported

| Path | How it works |
| --- | --- |
| Aggregated serve | OpenAI `/v1/chat/completions` via `ModelServer` / `ModelRoute` |
| Metrics | Triton `/metrics`; enable `REPORT_CUSTOM_METRICS` in `config.pbtxt` for vLLM latency / token series |
| kvcache-aware | Runtime `--engine triton` reuses the vLLM ZMQ KV subscriber; tokenizer must use [`tokenizerService`](./tokenizer-service.md) (frontend has no `/tokenize`) |
| Prefill / Decode | Not covered yet for a real KV handoff through Triton; do not deploy a PD-only example until an engine-side connector is validated |

## Examples

All manifests live under [`examples/triton`](https://github.com/volcano-sh/kthena/blob/main/examples/triton):

- `triton-openai-tinyllama.yaml` — ModelServing for TinyLlama
- `ModelServer-triton.yaml` — aggregated ModelServer / ModelRoute
- `gpu-kvcache-aware-triton.yaml` — ModelServing + runtime sidecar + ModelServer / ModelRoute
- `triton-repo/` / `triton-repo-kv/` — checked-in model repositories (`REPORT_CUSTOM_METRICS=true`; KV repo enables `kv_events_config`)

## Quick start

```bash
kubectl apply --server-side -f examples/triton/triton-openai-tinyllama.yaml
kubectl apply --server-side -f examples/triton/ModelServer-triton.yaml
```

For kvcache-aware, enable the tokenizer service and apply the KV example:

```bash
helm upgrade --install kthena charts/kthena -n kthena-system \
  --set networking.kthenaRouter.tokenizerService.enabled=true \
  --set networking.kthenaRouter.tokenizerService.mode=sidecar \
  --set networking.kthenaRouter.tokenizerService.models.tinyllama=TinyLlama/TinyLlama-1.1B-Chat-v1.0

kubectl apply --server-side -f examples/triton/gpu-kvcache-aware-triton.yaml
```

Router `kvcache-aware` args:

```yaml
pluginConfig:
  - name: kvcache-aware
    args:
      blockSizeToHash: 16
      tokenizerService:
        enabled: true
        endpoint: http://127.0.0.1:8100
        fallbackToEngine: false
```

## Runtime

```text
python -m kthena.runtime.app \
  --engine triton \
  --engine-base-url http://127.0.0.1:9000 \
  --pod <pod>.<ns> \
  --model tinyllama
```

Set `VLLM_ZMQ_ENDPOINT` (default `tcp://127.0.0.1:5557`) to match `kv_events_config.endpoint` in the model repository.

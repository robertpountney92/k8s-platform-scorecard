# k8s-platform-scorecard

![Go Version](https://img.shields.io/badge/go-1.21-blue)
![License](https://img.shields.io/badge/license-MIT-green)
![CI](https://github.com/robertpountney92/k8s-platform-scorecard/actions/workflows/ci.yml/badge.svg)

A CLI tool that connects to a Kubernetes cluster and audits workloads against platform engineering best practices. Each check produces a 0–100 score, and a weighted overall score is printed at the end.

## Install

```bash
go install github.com/robertpountney92/k8s-platform-scorecard@latest
```

## Usage

```
k8s-platform-scorecard audit [flags]
```

| Flag | Default | Description |
|---|---|---|
| `--namespace`, `-n` | `default` | Namespace to audit |
| `--all-namespaces`, `-A` | `false` | Audit all namespaces |
| `--context` | current context | Kubernetes context to use |
| `--kubeconfig` | `~/.kube/config` | Path to kubeconfig file |
| `--fail-below` | `0` | Exit with an error when the overall score is below this threshold (0–100) |

### Example

```
k8s-platform-scorecard audit --namespace production
```


```
Cluster Audit: my-cluster | Namespace: production
+-----------------------------+-------+---------------------------------------------+
| Check                       | Score | Details                                     |
+-----------------------------+-------+---------------------------------------------+
| Resource Requests/Limits    |  85%  | 17/20 containers have requests+limits       |
| PodDisruptionBudgets        |  60%  | 3/5 qualifying Deployments have a PDB       |
| Security Context            |  40%  | 8/20 pods run as non-root                   |
| Image Tag Hygiene           |  95%  | 19/20 containers use pinned tags            |
| Liveness/Readiness Probes   |  70%  | 14/20 containers have both probes           |
| HPA Coverage                |  80%  | 4/5 Deployments have an HPA                 |
+-----------------------------+-------+---------------------------------------------+
| OVERALL SCORE               |  72%  |                                             |
+-----------------------------+-------+---------------------------------------------+
```

Scores are color-coded: green (≥80), yellow (50–79), red (<50).

Use `--fail-below` to enforce a minimum score in CI:

```bash
k8s-platform-scorecard audit --all-namespaces --fail-below 80
```

After the checks run, the audit report is printed before the threshold is evaluated. If the overall score is below the threshold,
the command exits with a non-zero status. A score equal to the threshold passes;
the default of 0 disables score-based failure.

## Checks

| Check | Weight | Description |
|---|---|---|
| Resource Requests/Limits | 20% | % of containers with both CPU and memory requests AND limits set |
| PodDisruptionBudgets | 15% | % of Deployments with >1 replica that have a matching PDB |
| Security Context | 15% | % of pods configured with `runAsNonRoot: true` (pod-level or all containers) |
| Image Tag Hygiene | 15% | % of containers NOT using `:latest` or a missing tag (digest pins pass) |
| Liveness/Readiness Probes | 20% | % of containers with both a liveness probe and a readiness probe |
| HPA Coverage | 15% | % of Deployments that have a matching HorizontalPodAutoscaler |

## License

MIT

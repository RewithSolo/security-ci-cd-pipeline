# DevSecOps Pipeline & K8s Security Hardening
Automated CI/CD pipeline for a Go microservice using GitHub Actions. Implements static security analysis, secret scanning, Infrastructure-as-Code (IaC) verification, container vulnerability scanning, artifact publishing, and offline manifest validation.
[![Security Pipeline](https://github.com/RewithSolo/security-ci-cd-pipeline/actions/workflows/security-pipeline.yml/badge.svg)](https://github.com/RewithSolo/security-ci-cd-pipeline/actions)
![Go Version](https://img.shields.io/badge/Go-1.24-00ADD8?style=flat&logo=go)
![Kubernetes](https://img.shields.io/badge/Kubernetes-1.30%2B-326CE5?style=flat&logo=kubernetes)
![Registry](https://img.shields.io/badge/GHCR-Distroless-blue?style=flat&logo=github)

---
## Pipeline Overview
```mermaid
graph TD
    Push[Push / PR to main] --> SecretScan[1. Secret Scan: Gitleaks]
    
    SecretScan --> SAST[2. SAST: Semgrep]
    SecretScan --> IaC[3. IaC Scan: Checkov]
    
    SAST --> ContainerScan[4. Image Scan: Trivy]
    IaC --> ContainerScan
    
    ContainerScan --> CD[5. CD: Push to GHCR & Kubeconform]
    CD --> Alert[6. Telegram Notification]
```
---
## Security Scanning & Tooling

| Stage | Tool | Scope / Targets | Enforcement Policy |
| :--- | :--- | :--- | :--- |
| **Secrets** | Gitleaks | Git commit history | Fails on exposed API keys, tokens, or private keys |
| **SAST** | Semgrep | `app/` (Go code) | OWASP Top 10 & Go security rulesets |
| **IaC** | Checkov | `k8s/` (Manifests) | CIS Kubernetes Benchmarks & Pod Security Standards |
| **Container** | Trivy | Built Docker image | Scans OS and Go runtime CVEs |
| **Schema Validation** | Kubeconform | Updated K8s manifests | Strict offline K8s API schema validation |
| **Notifications** | Telegram Action | Workflow execution status | Posts success/failure status to SecOps channel |

---
## Security Implementation Details
### Application & Container
* **Multi-stage Dockerfile:** Builds static binary with `CGO_ENABLED=0` and copies it into `gcr.io/distroless/static-debian12:nonroot`.
* **Execution Context:** Runs explicitly under UID `65532` (`nonroot`), removing shell binaries, package managers, and root access.
### Kubernetes Hardening (`k8s/`)
* **Pod Security Context:**
  * `readOnlyRootFilesystem: true`
  * `runAsNonRoot: true` & `runAsUser: 65532`
  * `seccompProfile: { type: RuntimeDefault }`
* **Cluster Security:**
  * `automountServiceAccountToken: false` (prevents API token mounting)
  * Capabilities dropped: `capabilities.drop: ["ALL"]`
* **Resource Management:** Explicit CPU/Memory `requests` and `limits` to prevent noisy-neighbor / DoS scenarios.
* **Network Isolation:** Ingress restricted via `NetworkPolicy` (`k8s/networkpolicy.yaml`).
### Pipeline Security (Supply Chain)
* **Least Privilege:** Global workflow permission set to `contents: read`. `packages: write` is scoped strictly to the CD publishing job.
* **Concurrency Handling:** Cancels in-flight pipeline runs on new commits (`cancel-in-progress: true`).
---
## Repository Structure
```text
.
├── .github/
│   └── workflows/
│       └── security-pipeline.yml   # GitHub Actions workflow
├── app/
│   ├── main.go                     # Go microservice
│   ├── go.mod                      # Module definition
│   └── Dockerfile                  # Hardened multi-stage build
├── k8s/
│   ├── deployment.yaml             # K8s Deployment manifest
│   └── networkpolicy.yaml          # Ingress NetworkPolicy
└── README.md
```
---
## Local Verification
Run equivalent security checks locally before pushing changes:
```bash
# 1. Build and scan container image
docker build -t security-demo-app:local ./app
trivy image security-demo-app:local
# 2. Run IaC security checks
checkov -d k8s/ --framework kubernetes
# 3. Validate Kubernetes manifest schemas
kubeconform -summary -strict k8s/
```
---
## Required Secrets
Set the following environment secrets in **Settings -> Secrets and variables -> Actions**:
* `TELEGRAM_TOKEN` — Bot API token from `@BotFather`
* `TELEGRAM_TO` — Chat/User ID from `@userinfobot`
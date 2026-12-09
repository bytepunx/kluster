---
title: "Supporting Go libraries"
updated: 2026-12-09
status: active
topics: [kluster-lib]
---

# Supporting Go libraries

| Module | Version | Used in | For |
|--------|---------|---------|-----|
| `github.com/Masterminds/semver/v3` | v3.5.0 | `kluster-lib/versions/` | Choosing the latest stable chart version |
| `github.com/sirupsen/logrus` | v1.10.2 | `kluster-lib/provider/k3d.go` | Quieting k3d's global logger |
| `golang.org/x/crypto` | v0.55.0 | `kluster-lib/addon/` | bcrypt for the ArgoCD password |
| `gopkg.in/yaml.v3` | v3.0.1 | `kluster-lib` | Helm values and `chart-versions.yaml` |

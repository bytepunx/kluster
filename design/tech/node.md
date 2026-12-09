---
title: "Node.js"
updated: 2026-12-09
status: active
topics: [rabbitmq-provisioner]
---

# Node.js

| What | Version | Used in |
|------|---------|---------|
| Node.js | 22 (`node:22-alpine`) | `images/rabbitmq-provisioner/` |
| `@bytepunx/signet-client` | 0.4.1 | `images/rabbitmq-provisioner/` |
| `@kubernetes/client-node` | 1.4.0 | `images/rabbitmq-provisioner/` |
| `@grpc/grpc-js` | ^1.10.0 | `images/rabbitmq-provisioner/` |

**Why:** the provisioner Job runs inside the cluster and uses Signet's published JavaScript client to write per-service RabbitMQ credentials. Its image is `bytepunx/rabbitmq-provisioner:0.1.0`.

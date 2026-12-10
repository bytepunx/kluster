---
id: I-0006
title: The cluster tier's RabbitMQ credential check fails intermittently because the rabbit app is not running
class: defect
status: closed
count: 1
cost: 11m
first_reported: 2026-12-10T21:26:01Z
last_reported: 2026-12-10T21:26:01Z
updated: 2026-12-10T22:05:38Z
---

# I-0006 The cluster tier's RabbitMQ credential check fails intermittently because the rabbit app is not running

## Description
The cluster tier's RabbitMQ credential check fails intermittently because the rabbit app is not running

## Instances

### 2026-12-10T21:26:01Z
Story: S-0009.
scripts/cluster.sh's rabbitmqctl authenticate_user on rabbitmq-0 failed with "this command requires the 'rabbit' app to be running" in 2 of the 3 runs that reached it, though kluster up had ended and the pod had been Ready. One of the two ran the script as main had it, so the resume this story adds does not explain it. The host was loaded (load average about 20, other clusters running). The cause is not known: in the run that passed, the pod never restarted. The script now prints the pod's description when the check fails.

## Remediation
Closed 2026-12-10T22:05:38Z: S-0009: the Bitnami image's first-boot setup starts the broker, stops it, and starts it again, and the chart's readiness probe passed on the first start. Reproduced on the image; the rabbitmq addon's own probe now fails while setup runs.

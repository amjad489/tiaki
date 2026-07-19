---
name: New check proposal
about: Propose a new read-only readiness check
title: "[check] "
labels: enhancement, check
---

**Proposed check**
Short name and the AWS setting/state it evaluates.

**Control mapping**
Which NZISM and/or PSR control(s) this is relevant to.

**Pass / fail logic**
When should it PASS, FAIL, WARN, or ERROR?

**Read-only APIs required**
List the list/describe/get calls needed (no mutating calls permitted).

**Limitation**
State plainly what this automated check would NOT be able to verify.

**False positives**
Known conditions where this could legitimately be flagged but acceptable.

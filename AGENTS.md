# Abakuc development

Read README.md, the owning specs/ files and proofs/README.md before changing behaviour.
The shared architecture, development procedure and GitHub lifecycle are canonical in
abakuc/docs. Component consumers pin that contract in contracts.lock.json.

Keep specification, proof inputs, negative controls and implementation conformance
checks together in a change. Distinguish model proof from implementation and rig
verification. Planned tests and proposed approvals are never passing evidence.

Use the documented proof checker when changing finite contracts. It requires the
pinned tools and sibling checkouts; report missing prerequisites explicitly. Keep
full generated evidence outside source control and retain its input/tool digests.

Labels request actions or display state; they do not grant authority. Bind approvals
to exact packets/candidates. Changes to the evaluator or approval policy are explicit
reviewable changes. Do not weaken a gate to make a task pass.

Rebuild in Abakuc. Do not copy private implementation code from another organisation
without an explicit reuse/provenance decision. Preserve existing uncommitted work.

Design-system dependencies flow outward only. Never import Vinculum, Holodeck,
Alcove or application domain code. Implement typography only in v0.1.0. Application
adoption is a separate workload. The owner has authorised the public static catalogue at design.abakuc.com. Keep private source, evidence and credentials out of the published tree.

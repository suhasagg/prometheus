# Agent tool runtime SLO recording rules

Instrument agent_tool_calls_total as a monotonically increasing counter labeled service and outcome (error or ok). This example aggregates tool-call rate across instances per service and computes the fraction of calls with outcome=error. If a service has traffic but no error series the numerator is explicitly zero; zero traffic does not produce an error ratio. Missing telemetry is not equivalent to a healthy service.

AgentToolErrorRatioHigh fires when the ratio is above 5% and the rate is at least one call/second continuously for ten minutes. These are demonstration thresholds, not a prescribed production SLO. Adjust them for workload and add separate scrape-health, missing-data, saturation and availability alerts. Keep service/outcome labels bounded; do not export run IDs, user IDs or prompts as labels. The rules do not trigger remediation.

From this directory run promtool check rules rules.yml and promtool test rules test.yml. The fixture covers sustained high error rate, healthy traffic with absent error series, idle traffic and low-volume failures. This is a deployable rules reference, not a change to Prometheus runtime behavior.

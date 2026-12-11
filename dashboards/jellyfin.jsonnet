// Jellyfin: the media server on ragnarok, from its built-in Prometheus endpoint (job
// jellyfin, role jellyfin with EnableMetrics). Operational health: up, request rate and
// errors, latency, active requests, data served, memory, GC and the busiest endpoints.
// Media stats (library counts, sessions) are not in the built-in metrics. Built to
// ansible/roles/monitoring/files/dashboards/jellyfin.json.
local a = import 'lib/anvil.libsonnet';
local g = a.g;

local J = '{job="jellyfin"}';
local onoff(on, off) = g.panel.stat.standardOptions.withMappings([
  { type: 'value', options: { '0': { text: off }, '1': { text: on } } },
]);

a.dashboard('anvil-jellyfin', 'Jellyfin',
            'The media server on ragnarok, from its built-in Prometheus endpoint: up, request rate and errors, latency, active requests, data served, memory and GC. Managed by anvil: change dashboards/jellyfin.jsonnet.',
            ['jellyfin', 'media'])
+ g.dashboard.withPanels(a.rows([
  [
    a.stat('Jellyfin', [a.q('max(up%s)' % J, 'Up')], 'none', [['red', null], ['green', 1]]) + onoff('Up', 'Down') + { gridPos: { h: 5 } },
    a.stat('Requests in progress', [a.q('sum(http_requests_in_progress%s)' % J, 'In progress')], 'short') + { gridPos: { h: 5 } },
    a.stat('Requests per second', [a.q('sum(rate(http_requests_received_total%s[5m]))' % J, 'req/s')], 'reqps') + { gridPos: { h: 5 } },
    a.stat('Server errors per second', [a.q('sum(rate(http_requests_received_total{job="jellyfin",code=~"5.."}[5m]))', 'err/s')], 'reqps', [['green', null], ['red', 0.1]]) + { gridPos: { h: 5 } },
    a.stat('Managed memory', [a.q('dotnet_total_memory_bytes%s' % J, 'Memory')], 'bytes') + { gridPos: { h: 5 } },
    a.stat('Data served per second', [a.q('rate(dotnet_sockets_bytes_sent_total%s[5m])' % J, 'Out')], 'Bps') + { gridPos: { h: 5 } },
  ],
  [
    a.ts('Requests per second by status', [a.q('sum by (code) (rate(http_requests_received_total%s[5m]))' % J, '{{code}}')], 'reqps', 0),
    a.ts('Request latency', [
      a.q('histogram_quantile(0.50, sum by (le) (rate(http_request_duration_seconds_bucket%s[5m])))' % J, 'p50'),
      a.q('histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket%s[5m])))' % J, 'p95'),
      a.q('histogram_quantile(0.99, sum by (le) (rate(http_request_duration_seconds_bucket%s[5m])))' % J, 'p99'),
    ], 's', 0),
  ],
  [
    a.ts('Network throughput', [
      a.q('rate(dotnet_sockets_bytes_sent_total%s[5m])' % J, 'Sent'),
      a.q('rate(dotnet_sockets_bytes_received_total%s[5m])' % J, 'Received'),
    ], 'Bps', 0),
    a.ts('Active requests by endpoint', [a.q('sum by (endpoint) (http_requests_in_progress%s) > 0' % J, '{{endpoint}}')], 'short', 0),
  ],
  [
    a.ts('Managed memory', [a.q('dotnet_total_memory_bytes%s' % J, 'Total')], 'bytes', 0),
    a.ts('GC collections per second by generation', [a.q('sum by (gc_generation) (rate(dotnet_gc_collection_count_total%s[5m]))' % J, 'gen {{gc_generation}}')], 'short', 0),
  ],
  [
    a.ts('Busiest endpoints', [a.q('topk(10, sum by (endpoint) (rate(http_requests_received_total%s[5m])))' % J, '{{endpoint}}')], 'reqps', 0),
    a.ts('Thread pool queue length', [a.q('rate(dotnet_threadpool_queue_length_sum%s[5m]) / rate(dotnet_threadpool_queue_length_count%s[5m])' % [J, J], 'Queue')], 'short', 0),
  ],
]))

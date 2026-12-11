// Jellyfin: the media server on ragnarok, from its media exporter (job jellyfin, role jellyfin
// files/exporter.py over the Jellyfin API). Library size, users, who is watching what, and how
// streams are being played (direct or transcode). Built to
// ansible/roles/monitoring/files/dashboards/jellyfin.json.
local a = import 'lib/anvil.libsonnet';
local g = a.g;
local tb = g.panel.table;

local J = '{job="jellyfin"}';
local onoff(on, off) = g.panel.stat.standardOptions.withMappings([
  { type: 'value', options: { '0': { text: off }, '1': { text: on } } },
]);
local item(kind) = 'max(jellyfin_library_items{job="jellyfin",kind="%s"})' % kind;

// Now playing: one row per active stream, the useful labels only.
local col(expr) = a.q(expr, '') + g.query.prometheus.withInstant(true) + g.query.prometheus.withFormat('table') + { refId: 'A' };
local nowplaying =
  tb.new('Now playing')
  + tb.queryOptions.withDatasource('prometheus', a.ds.metrics)
  + tb.queryOptions.withTargets([col('jellyfin_now_playing%s' % J)])
  + tb.queryOptions.withTransformations([
    { id: 'organize', options: {
      excludeByName: { Time: true, Value: true, __name__: true, job: true, host: true, instance: true },
      indexByName: { user: 0, title: 1, client: 2, device: 3, method: 4 },
      renameByName: { user: 'User', title: 'Title', client: 'Client', device: 'Device', method: 'Method' },
    } },
  ])
  + { gridPos: { h: 7 } };

a.dashboard('anvil-jellyfin', 'Jellyfin',
            'The media server on ragnarok, from its media exporter: library size, users, who is watching what, and direct play versus transcode. Managed by anvil: change dashboards/jellyfin.jsonnet.',
            ['jellyfin', 'media'])
+ g.dashboard.withPanels(a.rows([
  [
    a.stat('Jellyfin', [a.q('max(jellyfin_up%s)' % J, 'API')], 'none', [['red', null], ['green', 1]]) + onoff('Up', 'Down') + { gridPos: { h: 5 } },
    a.stat('Movies', [a.q(item('movies'), 'Movies')], 'short') + { gridPos: { h: 5 } },
    a.stat('Series', [a.q(item('series'), 'Series')], 'short') + { gridPos: { h: 5 } },
    a.stat('Episodes', [a.q(item('episodes'), 'Episodes')], 'short') + { gridPos: { h: 5 } },
    a.stat('Users', [a.q('max(jellyfin_users_total%s)' % J, 'Users')], 'short') + { gridPos: { h: 5 } },
    a.stat('Active streams', [a.q('max(jellyfin_streams_active%s)' % J, 'Streams')], 'short', [['green', null], ['yellow', 2], ['red', 4]]) + { gridPos: { h: 5 } },
  ],
  [
    nowplaying,
  ],
  [
    a.ts('Active streams', [
      a.q('jellyfin_streams_active%s' % J, 'Playing'),
      a.q('jellyfin_sessions_total%s' % J, 'Connected sessions'),
    ], 'short', 0),
    a.ts('Streams by play method', [a.q('jellyfin_streams_by_method%s' % J, '{{method}}')], 'short', 0),
  ],
  [
    a.ts('Library size', [
      a.q(item('movies'), 'Movies'),
      a.q(item('series'), 'Series'),
      a.q(item('episodes'), 'Episodes'),
    ], 'short', 0),
    a.ts('Music', [
      a.q(item('albums'), 'Albums'),
      a.q(item('songs'), 'Songs'),
    ], 'short', 0),
  ],
]))

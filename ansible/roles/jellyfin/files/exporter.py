#!/usr/bin/env python3
"""Jellyfin media exporter: library counts, users, sessions and active streams from the
Jellyfin API, in Prometheus text format. Standard library only (no pip). Reads JELLYFIN_URL,
JELLYFIN_API_KEY and EXPORTER_PORT from the environment and serves /metrics."""
import json
import os
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

URL = os.environ.get("JELLYFIN_URL", "http://jellyfin:8096").rstrip("/")
KEY = os.environ.get("JELLYFIN_API_KEY", "")
PORT = int(os.environ.get("EXPORTER_PORT", "9105"))
TIMEOUT = float(os.environ.get("JELLYFIN_TIMEOUT", "8"))

# Count kinds the dashboard reads, mapped to the Items/Counts field name.
COUNTS = {"movies": "MovieCount", "series": "SeriesCount", "episodes": "EpisodeCount",
          "albums": "AlbumCount", "songs": "SongCount", "boxsets": "BoxSetCount"}


def _get(path):
    # Jellyfin accepts the API key only as an Authorization header in this form.
    req = urllib.request.Request(URL + path, headers={
        "Authorization": 'MediaBrowser Token="%s"' % KEY,
        "Accept": "application/json"})
    with urllib.request.urlopen(req, timeout=TIMEOUT) as r:
        return json.loads(r.read().decode("utf-8"))


def _esc(v):
    return str(v).replace("\\", "\\\\").replace('"', '\\"').replace("\n", " ")


def _family(lines, name, help_, typ, samples):
    """Emit one metric family: HELP, TYPE, then every sample contiguously."""
    lines.append("# HELP %s %s" % (name, help_))
    lines.append("# TYPE %s %s" % (name, typ))
    for labels, value in samples:
        lbl = ""
        if labels:
            lbl = "{%s}" % ",".join('%s="%s"' % (k, _esc(v)) for k, v in labels.items())
        lines.append("%s%s %s" % (name, lbl, value))


def collect():
    start = time.time()
    up = 1
    lib, users, sessions_total, playing = {}, 0, 0, []
    try:
        counts = _get("/Items/Counts")
        lib = {kind: int(counts.get(field, 0)) for kind, field in COUNTS.items()}
        users = len(_get("/Users"))
        sessions = _get("/Sessions")
        sessions_total = len(sessions)
        playing = [s for s in sessions if s.get("NowPlayingItem")]
    except (urllib.error.URLError, OSError, ValueError, KeyError):
        up = 0

    lines = []
    _family(lines, "jellyfin_library_items", "Items in the library by kind", "gauge",
            [({"kind": k}, v) for k, v in lib.items()])
    _family(lines, "jellyfin_users_total", "Configured users", "gauge", [(None, users)])
    _family(lines, "jellyfin_sessions_total", "Connected client sessions", "gauge",
            [(None, sessions_total)])
    _family(lines, "jellyfin_streams_active", "Sessions currently playing", "gauge",
            [(None, len(playing))])

    methods = {"DirectPlay": 0, "DirectStream": 0, "Transcode": 0}
    now = []
    for s in playing:
        m = (s.get("PlayState") or {}).get("PlayMethod") or "DirectPlay"
        methods[m] = methods.get(m, 0) + 1
        item = s.get("NowPlayingItem") or {}
        if item.get("SeriesName"):
            title = "%s - %s" % (item["SeriesName"], item.get("Name", ""))
        else:
            title = item.get("Name", "unknown")
        now.append(({"user": s.get("UserName", "?"), "title": title,
                     "client": s.get("Client", "?"), "device": s.get("DeviceName", "?"),
                     "method": m}, 1))
    _family(lines, "jellyfin_streams_by_method", "Active streams by play method", "gauge",
            [({"method": m}, n) for m, n in methods.items()])
    _family(lines, "jellyfin_now_playing", "One per active stream, labelled", "gauge", now)
    _family(lines, "jellyfin_scrape_duration_seconds", "Time to collect from the API", "gauge",
            [(None, round(time.time() - start, 4))])
    _family(lines, "jellyfin_up", "1 if the Jellyfin API answered", "gauge", [(None, up)])
    return "\n".join(lines) + "\n"


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path.split("?")[0] != "/metrics":
            self.send_response(404)
            self.end_headers()
            return
        body = collect().encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "text/plain; version=0.0.4")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


if __name__ == "__main__":
    ThreadingHTTPServer(("0.0.0.0", PORT), Handler).serve_forever()

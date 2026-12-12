# Logs

What Orbit writes to its log, how to read it, and how to send it somewhere
you can search: Grafana Loki (next to the Prometheus of
[deploy/](../deploy/README.md)) or Elasticsearch. The same in Orbit and NTE.

## What it writes

One line per event on the container's output. In release mode (the default)
each line is a JSON object; with `GIN_MODE=debug` they are readable text.

```json
{"level":"info","ts":"2026-12-07T18:40:02.114Z","msg":"http","method":"GET","path":"/api/v1/auth/me","status":200,"latency":0.0012,"ip":"203.0.113.7","request_id":"9f2c…"}
```

| Field | What |
|---|---|
| `ts`, `level`, `msg` | When, how bad (`debug`, `info`, `warn`, `error`), what |
| `method`, `path`, `status`, `latency`, `ip`, `request_id` | Every request (`msg: "http"`). `latency` in seconds. `request_id` is also sent back in `X-Request-Id`, so a person's report can be matched to its line |
| `error` | What went wrong, on a failed request (`msg` says what was being done) |
| `sql`, `rows` | A failed or slow database statement (`msg: "sql"`, `"slow sql"`); every statement at `debug` |

**Never in the log:** passwords, tokens, cookies, secrets of any kind, a
request's query string (where the live-update ticket rides), and secrets
that are part of an address (calendar feeds and invite links are logged as `/ical/…`, `/join/…`). The audit
trail is kept apart, in the database (Admin → Audit log), and can also go to
syslog (over TLS with `tls://`): `SYSLOG_ADDR` in [CONFIGURATION.md](CONFIGURATION.md).

## Settings

| Variable | Default | What |
|---|---|---|
| `LOG_LEVEL` | `info`; `debug` with `GIN_MODE=debug` | `debug`, `info`, `warn` or `error`: the least a line must be to be written |
| `LOG_FORMAT` | `json` in release, else `text` | `json` for a log collector, `text` to read by eye |

## Reading it

```sh
make logs                                    # follow it (docker compose logs -f orbit)
docker compose logs --since 1h orbit | grep '"level":"error"'
docker compose logs orbit | grep 9f2c    # one request, by its request id
```

The compose files keep five files of 10 MB per container (`logging:` in
each service), so the log never fills the disk; older lines are dropped.
Keep them longer by sending them somewhere (below).

## Sending them to Loki (Grafana Alloy)

Grafana Alloy reads the containers' output through the Docker socket and
sends it to Loki; Grafana (the one in [deploy/](../deploy/README.md)) then
searches it, with `level` as a label. `config.alloy`:

```alloy
discovery.docker "containers" {
  host = "unix:///var/run/docker.sock"
}

discovery.relabel "orbit" {
  targets = discovery.docker.containers.targets
  rule {
    source_labels = ["__meta_docker_container_name"]
    regex         = "/orbit"
    action        = "keep"
  }
  rule {
    source_labels = ["__meta_docker_container_name"]
    regex         = "/(.*)"
    target_label  = "container"
  }
}

loki.source.docker "orbit" {
  host       = "unix:///var/run/docker.sock"
  targets    = discovery.relabel.orbit.output
  forward_to = [loki.process.json.receiver]
}

loki.process "json" {
  stage.json {
    expressions = { level = "level" }
  }
  stage.labels {
    values = { level = "" }
  }
  forward_to = [loki.write.default.receiver]
}

loki.write "default" {
  endpoint {
    url = "http://loki:3100/loki/api/v1/push"
  }
}
```

Run Alloy with the socket mounted read-only
(`/var/run/docker.sock:/var/run/docker.sock:ro`) on the same network as Loki.
In Grafana: Explore → Loki → `{container="orbit"} | json | status >= 500`.

## Sending them to Elasticsearch (Vector)

Vector does the same for an ELK stack: it reads the container, parses each
JSON line into fields and writes them to Elasticsearch. `vector.yaml`:

```yaml
sources:
  orbit:
    type: docker_logs
    include_containers: ["orbit"]

transforms:
  fields:
    type: remap
    inputs: ["orbit"]
    source: |
      parsed, err = parse_json(.message)
      if err == null && is_object(parsed) {
        . = merge(., object!(parsed))
      }

sinks:
  elasticsearch:
    type: elasticsearch
    inputs: ["fields"]
    endpoints: ["http://elasticsearch:9200"]
```

Filebeat works too: its `container` input on
`/var/lib/docker/containers/*/*.log` with the `decode_json_fields` processor
on `message`.

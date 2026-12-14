[![Docker Pulls](https://img.shields.io/docker/pulls/itzg/mc-monitor)](https://hub.docker.com/r/itzg/mc-monitor)
[![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/itzg/mc-monitor)](https://github.com/itzg/mc-monitor/releases/latest)
[![Test](https://github.com/itzg/mc-monitor/actions/workflows/test.yml/badge.svg)](https://github.com/itzg/mc-monitor/actions/workflows/test.yml)

Command/agent to monitor the status of Minecraft servers

## Install module

```shell
go install github.com/itzg/mc-monitor@latest
```

## Usage

```
Top-level flags:
  -debug
    	enable debug logging (env DEBUG)

Subcommands:
	flags            describe all known top-level flags
	help             describe subcommands and their syntax
	version          Show version and exit

Subcommands for monitoring:
	export-for-prometheus  Registers an HTTP metrics endpoints for Prometheus export
	gather-for-telegraf  Periodically gathers to status of one or more Minecraft servers and sends metrics to telegraf over TCP using Influx line protocol
	collect-otel Periodically collects to status of one or more Minecraft servers and sends metrics to an OpenTelemetry Collector using the gRPC protocol

Subcommands for status:
	status           Retrieves and displays the status of the given Minecraft server
	status-bedrock   Retrieves and displays the status of the given Minecraft Bedrock Dedicated server
```

Usage for any of the sub-commands can be displayed by add `--help` after each, such as:

```shell
mc-monitor status --help
```

### status

```
  -host string
    	hostname of the Minecraft server (env MC_HOST) (default "localhost")
  -json
    	output server status as JSON
  -port int
    	port of the Minecraft server (env MC_PORT) (default 25565)
  -retry-interval duration
    	if retry-limit is non-zero, status will be retried at this interval (default 10s)
  -retry-limit int
    	if non-zero, failed status will be retried this many times before exiting
  -show-player-count
    	show just the online player count
  -skip-readiness-check
    	returns success when pinging a server without player info, or with a max player count of 0
  -timeout duration
    	the timeout the ping can take as a maximum (default 15s)
  -use-mc-utils
    	(experimental) try using mcutils to query the server
  -use-old-server-list-ping
    	indicates older legacy, old server list ping is used for b1.8 to 1.3
  -use-proxy
    	supports contacting Bungeecord when proxy_protocol enabled
  -use-server-list-ping
    	indicates the legacy, server list ping should be used for pre-1.12
```

### status-bedrock

```
  -host string
    	 (default "localhost")
  -port int
    	 (default 19132)
  -protocol string
    	protocol to use: auto, nethernet, or raknet (default "auto")
  -nethernet-mode string
    	nethernet mode to use: auto, http, or https (default "auto")
  -retry-interval duration
    	if retry-limit is non-zero, status will be retried at this interval (default 10s)
  -retry-limit int
    	if non-zero, failed status will be retried this many times before exiting
```

**Protocol selection:**

Bedrock Dedicated Server (BDS) is transitioning from the legacy RakNet UDP protocol to the NetherNet (WebRTC/HTTP) transport protocol. Starting from version **1.26.60 and newer**, NetherNet will be the only option. For earlier versions supporting both (such as 1.26.5x), protocol support depends on the `transport` setting configured on the server (`transport=nethernet` vs `transport=raknet` in `server.properties`).

| Protocol    | When to use                                                                                                      |
| ----------- | ---------------------------------------------------------------------------------------------------------------- |
| `auto`      | Default. Tries NetherNet first (HTTP `GET /v1/join`), falling back to RakNet (UDP) on error or timeout (3s).     |
| `nethernet` | Bedrock 1.26.60 and newer (where NetherNet is the only option) or servers configured with `transport=nethernet`. |
| `raknet`    | Bedrock 1.26.5X and older servers configured with `transport=raknet` (legacy RakNet UDP protocol).               |

### export-for-prometheus

```
  -bedrock-nethernet-mode string
    	nethernet mode to use: auto, http, or https (env EXPORT_BEDROCK_NETHERNET_MODE) (default "auto")
  -bedrock-protocol string
    	protocol to use: auto, nethernet, or raknet (env EXPORT_BEDROCK_PROTOCOL) (default "auto")
  -bedrock-servers host:port
    	one or more host:port addresses of Bedrock servers to monitor, when port is omitted 19132 is used (env EXPORT_BEDROCK_SERVERS)
  -java-servers host:port
    	one or more host:port addresses of Java servers to monitor, when port is omitted 25565 is used (env EXPORT_SERVERS)
  -port int
    	HTTP port where Prometheus metrics are exported (env EXPORT_PORT) (default 8080)
  -proxy-version uint
    	version of PROXY protocol to use (env EXPORT_PROXY_VERSION) (default 1)
  -servers host:port
    	one or more host:port addresses of Java servers to monitor, when port is omitted 25565 is used (env EXPORT_SERVERS)
  -timeout duration
    	timeout when checking each servers (env TIMEOUT) (default 1m0s)
  -use-old-server-list-ping
    	indicates older legacy, old server list ping should be used for Java servers, such as b1.8 to 1.3 (env EXPORT_USE_OLD_SERVER_LIST_PING)
  -use-proxy
    	supports contacting servers when proxy_protocol is enabled (env EXPORT_USE_PROXY)
  -use-server-list-ping
    	indicates the legacy, server list ping should be used for Java servers, such as 1.4 to 1.6 (env EXPORT_USE_SERVER_LIST_PING)
```

### gather-for-telegraf

```
  -interval duration
    	gathers and sends metrics at this interval (env GATHER_INTERVAL) (default 1m0s)
  -servers host:port
    	one or more host:port addresses of servers to monitor (env GATHER_SERVERS)
  -telegraf-address host:port
    	host:port of telegraf accepting Influx line protocol (env GATHER_TELEGRAF_ADDRESS) (default "localhost:8094")
```

### collect-otel

```
  -bedrock-servers host:port
    	one or more host:port addresses of Bedrock servers to monitor, when port is omitted 19132 is used (env EXPORT_BEDROCK_SERVERS)
  -interval duration
    	Collect and sends OpenTelemetry data at this interval (env EXPORT_INTERVAL) (default 10s)
  -otel-collector-endpoint string
    	OpenTelemetry gRPC endpoint to export data (env EXPORT_OTEL_COLLECTOR_ENDPOINT) (default "localhost:4317")
  -otel-collector-timeout duration
    	Timeout for collecting OpenTelemetry data (env EXPORT_OTEL_COLLECTOR_TIMEOUT) (default 35s)
  -servers host:port
    	one or more host:port addresses of Java servers to monitor, when port is omitted 25565 is used (env EXPORT_SERVERS)
```

## Examples

### Checking the status of a server

To check the status of a Java edition server:

```shell
docker run -it --rm itzg/mc-monitor status --host mc.hypixel.net
```

To check the status of a Bedrock Dedicated server (using auto protocol detection):

```shell
docker run -it --rm itzg/mc-monitor status-bedrock --host play.fallentech.io
```

Or explicitly specifying the protocol:

```shell
docker run -it --rm itzg/mc-monitor status-bedrock --host play.fallentech.io --protocol nethernet
```

where exit code will be 0 for success or 1 for failure.

### Workarounds for some status errors

Some Forge servers may cause a `string length out of bounds` error during status messages due to how the [FML2 protocol](https://wiki.vg/Minecraft_Forge_Handshake#FML2_protocol_.281.13_-_Current.29) bundles the entire modlist for client compatibility check. If there are issues with `status` failing when it otherwise should work, you can try out the experimental `--use-mc-utils` flag below (enables the [mcutils](https://github.com/xrjr/mcutils) protocol library):

```
docker run -it --rm itzg/mc-monitor status --use-mc-utils --host play.fallentech.io
```

### Monitoring a server with Telegraf

> The following example is provided in [examples/mc-monitor-telegraf](examples/mc-monitor-telegraf)

Given the telegraf config file:

```toml
[[inputs.socket_listener]]
  service_address = "tcp://:8094"

[[outputs.file]]
  files = ["stdout"]
```

...and a Docker composition of telegraf and mc-monitor services:

```yaml
version: "3"

services:
  telegraf:
    image: telegraf:1.13
    volumes:
      - ./telegraf.conf:/etc/telegraf/telegraf.conf:ro
  monitor:
    image: itzg/mc-monitor
    command: gather-for-telegraf
    environment:
      GATHER_INTERVAL: 10s
      GATHER_TELEGRAF_ADDRESS: telegraf:8094
      GATHER_SERVERS: mc.hypixel.net
```

The output of the telegraf service will show metric entries such as:

```
minecraft_status,host=mc.hypixel.net,port=25565,status=success response_time=0.172809649,online=51201i,max=90000i 1576971568953660767
minecraft_status,host=mc.hypixel.net,port=25565,status=success response_time=0.239236074,online=51198i,max=90000i 1576971579020125479
minecraft_status,host=mc.hypixel.net,port=25565,status=success response_time=0.225942383,online=51198i,max=90000i 1576971589006821324
```

### Monitoring a server with Prometheus

When using the `export-for-prometheus` subcommand, mc-monitor will serve a Prometheus exporter on port 8080, by default, that collects Minecraft server metrics during each scrape of `/metrics`.

The same HTTP server provides `/health` for uptime monitors. Each request checks all configured Java and Bedrock servers without caching: HTTP 200 (`ok`) means all report `minecraft_status_healthy = 1`; HTTP 500 (`unhealthy`) means at least one is unhealthy, health metrics are missing, or collection failed. `/metrics` behavior is unchanged.

```shell
curl -i localhost:8080/health
```

The sub-command accepts the following arguments, which can also be viewed using `--help`:

```
  -bedrock-servers host:port
    	one or more host:port addresses of Bedrock servers to monitor, when port is omitted 19132 is used (env EXPORT_BEDROCK_SERVERS)
  -port int
    	HTTP port where Prometheus metrics are exported (env EXPORT_PORT) (default 8080)
  -proxy-version uint
        version of PROXY protocol to use (env EXPORT_PROXY_VERSION) (default 1)
  -servers host:port
    	one or more host:port addresses of Java servers to monitor, when port is omitted 25565 is used (env EXPORT_SERVERS)
  -timeout duration
        timeout when checking each servers (env TIMEOUT) (default 1m0s)
  -use-old-server-list-ping
    	indicates older legacy, old server list ping should be used for Java servers, such as b1.8 to 1.3 (env EXPORT_USE_OLD_SERVER_LIST_PING)
  -use-proxy
        supports contacting servers when proxy_protocol is enabled (env EXPORT_USE_PROXY)
  -use-server-list-ping
    	indicates the legacy, server list ping should be used for Java servers, such as 1.4 to 1.6 (env EXPORT_USE_SERVER_LIST_PING)
```

The following metrics are exported

- `minecraft_status_healthy`
- `minecraft_status_response_time_seconds`
- `minecraft_status_players_online_count`
- `minecraft_status_players_max_count`

with the labels

- `server_host`
- `server_port`
- `server_edition` : `java` or `bedrock`
- `server_version`

Java servers older than 1.7 don't support the status protocol used by default, so they are reported as unhealthy and log a protocol error for each scrape. For those, pass `--use-server-list-ping` for versions 1.4 to 1.6 or `--use-old-server-list-ping` for versions b1.8 to 1.3. The chosen ping is used for all of the given Java servers; however, newer servers also respond to the legacy pings. The `server_version` label is empty with `--use-old-server-list-ping` since that response doesn't include the version. The response time includes waiting for the server to close the connection, which those old servers delay by a couple of seconds. Neither option can be combined with `--use-proxy`.

An example Docker composition is provided in [examples/mc-monitor-prom](examples/mc-monitor-prom), which was used to grab the following screenshot:

![Prometheus Chart](docs/prometheus_online_count_chart.png)

### Monitoring a server with Open Telemetry

Open Telemetry is a vendor-agnostic way to receive, process and export telemetry data. In this context, monitoring a Minecraft Server with Open Telemetry requires a running [Open Telemetry Collector](https://opentelemetry.io/docs/collector/) to receive the exported data. An example on how to initialize it can be found in [examples/mc-monitor-otel](examples/mc-monitor-otel).

Once you run the mc-monitor application using the `collect-otel` subcommand, mc-monitor will create the necessary [instrumentation](https://opentelemetry.io/docs/languages/go/instrumentation/#metrics) to export the metrics to the collector through the gRPC protocol.

The Collector will receive and process the data, sending the metrics to any of the supported [backends](https://opentelemetry.io/docs/collector/configuration/#exporters). In our example, you will find the necessary configurations to export metrics through Prometheus.

The `collect-otel` sub-command accepts the following arguments, which can also be viewed using `--help`:

```
  -servers host:port
    	one or more host:port addresses of Java servers to monitor, when port is omitted 25565 is used (env EXPORT_SERVERS)
  -bedrock-servers host:port
    	one or more host:port addresses of Bedrock servers to monitor, when port is omitted 19132 is used (env EXPORT_BEDROCK_SERVERS)
  -interval duration
    	Collect and sends OpenTelemetry data at this interval (env EXPORT_INTERVAL) (default 10s)

  -otel-collector-endpoint string
    	OpenTelemetry gRPC endpoint to export data (env EXPORT_OTEL_COLLECTOR_ENDPOINT) (default "localhost:4317")
  -otel-collector-timeout duration
    	Timeout for collecting OpenTelemetry data (env EXPORT_OTEL_COLLECTOR_TIMEOUT) (default 35s)
```

The following metrics are exported

- `minecraft_status_healthy`
- `minecraft_status_response_time_seconds`
- `minecraft_status_players_online_count`
- `minecraft_status_players_max_count`

with the labels

- `server_host`
- `server_port`
- `server_edition` : `java` or `bedrock`
- `server_version`

An example Docker composition is provided in [examples/mc-monitor-otel](examples/mc-monitor-otel).

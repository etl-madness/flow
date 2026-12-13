# KAFKA Node Reference

The `<kafka>` node performs one bounded Kafka read or write operation using the Flow runtime.

## Operations

| Operation | Required output/source |
| :--- | :--- |
| `read` | `output_variable` for variable-backed reads, or `db` plus `target_table` for database-backed reads |
| `write` | `input_variable` for variable-backed writes, or `db` plus an inline `SELECT` query for database-backed writes |

## Core Attributes

| Attribute | Required | Description |
| :--- | :--- | :--- |
| `id` | No | Unique node ID. If omitted, Flow generates `kafka_N`. |
| `operation` | Yes | `read` or `write`. |
| `brokers` | Yes | Comma-separated broker addresses. Supports `{{Variables}}`. |
| `topic` | Yes | Kafka topic name. Supports `{{Variables}}`. |
| `group` | Conditional (read) | Consumer group ID. Required when `commit_offsets` is `true` (default); optional when `commit_offsets="false"`. |
| `start_offset` | No | Consumer start position: `earliest` (default) or `latest`. |
| `commit_offsets` | No (read) | Commit consumed offsets on success (`true` default). Set `false` to peek or read without committing. |
| `input_variable` | Variable write | Variable payload source. |
| `output_variable` | Variable read | Variable receiving consumed payloads (`[]` on `idle_timeout`). |
| `db` | Conditional | Registered database for SQL integration. |
| `target_table` | Database read | Pre-existing table receiving read records. |
| `timeout` | No | Overall operation deadline (default `30s`; expiry fails the node). |
| `idle_timeout` | No (read) | Clean empty-poll wait duration (`<= timeout`, e.g. `500ms`, `2s`); returns `0` messages cleanly when empty after broker/group readiness. |
| `max_messages` | No | Maximum message count for bounded reads (default `100`, max `10000`). |
| `max_message_bytes` | No | Maximum bytes per message (default `1 MiB`). |
| `max_batch_bytes` | No | Maximum bytes per batch (default `4 MiB`, max `64 MiB`). |

## Variable Read / Write

```xml
<kafka id="ConsumeEvent"
       operation="read"
       brokers="{{KafkaBrokers}}"
       topic="events"
       group="flow-consumer"
       start_offset="earliest"
       output_variable="EventPayload" />

<kafka id="PublishEvent"
       operation="write"
       brokers="{{KafkaBrokers}}"
       topic="processed-events"
       input_variable="EventPayload" />
```

## Non-Committing Peek & Idle Timeout

```xml
<kafka id="DrainAvailable"
       operation="read"
       brokers="{{KafkaBrokers}}"
       topic="events"
       group="flow-consumer"
       idle_timeout="2s"
       timeout="30s"
       output_variable="AvailableEvents" />

<kafka id="PeekEarliest"
       operation="read"
       brokers="{{KafkaBrokers}}"
       topic="events"
       start_offset="earliest"
       commit_offsets="false"
       idle_timeout="1s"
       max_messages="25"
       output_variable="PeekedEvents" />
```

## Kafka to SQL

```xml
<kafka id="LoadEvents"
       operation="read"
       brokers="{{KafkaBrokers}}"
       topic="events"
       group="flow-loader"
       db="local_sqlite"
       target_table="event_messages"
       idle_timeout="2s"
       max_messages="100" />
```

The target table must already exist (`topic`, `partition`, `offset`, `timestamp`, `key`, `value`, `headers`).

## SQL to Kafka

```xml
<kafka id="PublishPending"
       operation="write"
       brokers="{{KafkaBrokers}}"
       topic="events"
       db="local_sqlite"
       timeout="30s">
SELECT "key", "value", "headers", "timestamp" FROM pending_events;
</kafka>
```

Database-backed writes require a `SELECT` query returning `key`, `value`, `headers`, and `timestamp` columns.

## Security, Timeouts, and Transaction Notes

- Broker credentials and secrets should come from the registry or pipeline variable configuration.
- TLS settings include `tls`, `tls_ca_file`, `tls_cert_file`, `tls_key_file`, and `tls_server_name`.
- SASL settings include `sasl_mechanism`, `sasl_username`, and `sasl_password` (requires `tls="true"`).
- When `commit_offsets="false"`, offsets are never committed: specify `group` to peek at uncommitted group offsets, or omit `group` to read partitions directly from `start_offset`.
- When `idle_timeout` is set, Flow verifies broker/topic metadata and any group assignment under `timeout` first; unreachable brokers or auth errors still fail, while an empty poll cleanly returns `0` messages.
- Kafka and SQL operations are not atomic; failure or retry in one system does not roll back the other.

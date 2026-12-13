# KAFKA Node Reference

Flow uses the Kafka runtime in `github.com/etl-madness/flow` (`v1.5.3`). The CLI, Visual Builder, Mermaid renderer, XSD, and documentation integrate the upstream `<kafka>` AST node; they do not duplicate Kafka networking code.

## Attributes

| Attribute | Required | Description |
| :--- | :--- | :--- |
| `id` | No | Optional node ID (`kafka_N` when omitted). |
| `operation` | Yes | `read` or `write`. |
| `brokers` | Yes | Comma-separated `host:port` bootstrap addresses. Supports `{{Variables}}`. |
| `topic` | Yes | Kafka topic name. Supports `{{Variables}}`. |
| `group` | Conditional (read) | Consumer group ID for reads. Required when `commit_offsets` is `true` (default); optional when `commit_offsets="false"`. Supports `{{Variables}}`. |
| `start_offset` | No (read) | `earliest` (default) or `latest` when no committed offset exists, it is out of range, or `group` is omitted. |
| `commit_offsets` | No (read) | Commit consumed offsets on success. Default: `true`; set `false` to peek or replay messages without advancing offsets. |
| `input_variable` | Conditional (write) | Variable containing a JSON array of message envelopes (`key`, `value`, `headers`, `timestamp`). |
| `output_variable` | Conditional (read) | Variable receiving consumed envelopes as a JSON array (also stored in `LAST_OUTPUT`). |
| `db` | Conditional | Registered database for Kafka-to-SQL reads (with `target_table`) or SQL-to-Kafka writes (with inline `SELECT`). |
| `target_table` | Read with `db` | Pre-existing destination table (`topic`, `partition`, `offset`, `timestamp`, `key`, `value`, `headers`). |
| `timeout` | No | Overall operation timeout (default `30s`). Reaching `timeout` fails the node. |
| `idle_timeout` | No (read) | Clean empty-poll wait duration (`<= timeout`). Starts after broker/topic readiness and any group assignment succeed; returns `0` messages cleanly when empty instead of failing. |
| `max_messages` | No | Maximum messages per execution (default `100`, maximum `10,000`). |
| `max_message_bytes` | No | Maximum accounted bytes per message (default `1 MiB`). |
| `max_batch_bytes` | No | Maximum accounted bytes per batch (default `4 MiB`, maximum `64 MiB`). |
| `tls` | No | Enables TLS (`MinVersion: TLS 1.2`) with certificate verification (`false` default). |
| `tls_ca_file` | No | Optional PEM CA bundle appended to system roots (confined to `workDir`). |
| `tls_cert_file`, `tls_key_file` | No | Optional PEM client certificate and key for mutual TLS (supply both). |
| `tls_server_name` | No | Optional TLS SNI / hostname override. |
| `sasl_mechanism` | No | `PLAIN`, `SCRAM-SHA-256`, or `SCRAM-SHA-512` (requires `tls="true"`). |
| `sasl_username`, `sasl_password` | Conditional | SASL credentials (supply via registry variables; redacted in errors). |

## Variable round trip

```xml
<kafka id="ConsumeEvent" operation="read"
       brokers="{{KafkaBrokers}}" topic="events" group="flow-consumer"
       start_offset="earliest" max_messages="100"
       output_variable="EventPayload" />

<kafka id="PublishEvent" operation="write"
       brokers="{{KafkaBrokers}}" topic="processed-events"
       input_variable="EventPayload" />
```

## Non-committing peek & clean empty poll (`commit_offsets` & `idle_timeout`)

Drain available messages from a consumer group without failing when caught up (`idle_timeout="2s"`), or inspect a topic directly from `earliest` without joining a consumer group or committing offsets (`commit_offsets="false"`):

```xml
<kafka id="DrainAvailable" operation="read"
       brokers="{{KafkaBrokers}}" topic="events" group="flow-consumer"
       idle_timeout="2s" timeout="30s"
       output_variable="AvailableEvents" />

<kafka id="PeekEarliest" operation="read"
       brokers="{{KafkaBrokers}}" topic="events"
       start_offset="earliest" commit_offsets="false"
       idle_timeout="1s" max_messages="25"
       output_variable="PeekedEvents" />
```

## Kafka to SQLite

Kafka reads can insert received records into a pre-existing database table:

```xml
<databases>
  <database name="local_sqlite" driver="sqlite" connection_string="./pipeline.db" />
</databases>

<kafka id="LoadEvents" operation="read"
       brokers="{{KafkaBrokers}}" topic="events" group="flow-loader"
       db="local_sqlite" target_table="event_messages"
       idle_timeout="2s" max_messages="100" />
```

The target table must already exist. The runtime requires `target_table` for Kafka database reads.

## SQLite to Kafka

Database-backed Kafka writes require a `SELECT` query returning `key`, `value`, `headers`, and `timestamp` columns:

```xml
<kafka id="PublishPending" operation="write"
       brokers="{{KafkaBrokers}}" topic="events"
       db="local_sqlite" timeout="30s">
SELECT "key", "value", "headers", "timestamp" FROM pending_events;
</kafka>
```

## Security, timeouts, and transactions

- Broker credentials and other secrets should come from the pipeline variable/registry configuration, not source-controlled XML.
- `sasl_username`, `sasl_password`, broker addresses, topics, groups, target tables, and TLS paths support `{{VariableName}}` interpolation.
- When `commit_offsets` is `true` (default), variable output is stored before offsets are committed, and database reads commit offsets after the SQL transaction commits (deferred until the outermost matching `<group transaction="true">` commits).
- When `commit_offsets="false"`, offsets are never committed: specifying `group` peeks at the group's uncommitted messages without advancing it, omitting `group` reads partitions directly from `start_offset`, and enclosing SQL transactions close the consumer immediately after inserting rows.
- When `idle_timeout` is set, Flow verifies broker connectivity, topic metadata, and any consumer-group partition assignment under `timeout` before starting the `idle_timeout` poll timer. Dead brokers, TLS/SASL errors, missing topics, and `timeout` expirations still fail the node, while an empty poll cleanly returns `0` messages (`[]` in `output_variable` or `"0"` in `LAST_OUTPUT`).
- A Kafka/SQL workflow is not atomic: Kafka writes and database commits can succeed or fail independently.
- Database reads require a pre-existing `target_table`; database writes require a `SELECT` query; variable writes require `input_variable`; variable reads require `output_variable`.


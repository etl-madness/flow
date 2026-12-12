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
| `group` | Read | Required consumer group. |
| `start_offset` | No | Consumer start position: `earliest` or `latest`. |
| `input_variable` | Variable write | Variable payload source. |
| `output_variable` | Variable read | Variable receiving consumed payloads. |
| `db` | Conditional | Registered database for SQL integration. |
| `target_table` | Database read | Pre-existing table receiving read records. |
| `timeout` | No | Operation deadline such as `30s` or `5m`. |
| `max_messages` | No | Maximum message count for bounded reads. |
| `max_message_bytes` | No | Maximum bytes per message. |
| `max_batch_bytes` | No | Maximum bytes per batch. |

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

## Kafka to SQL

```xml
<kafka id="LoadEvents"
       operation="read"
       brokers="{{KafkaBrokers}}"
       topic="events"
       group="flow-loader"
       db="local_sqlite"
       target_table="event_messages"
       max_messages="100" />
```

The target table must already exist.

## SQL to Kafka

```xml
<kafka id="PublishPending"
       operation="write"
       brokers="{{KafkaBrokers}}"
       topic="events"
       db="local_sqlite"
       timeout="30s">
SELECT id, payload FROM pending_events;
</kafka>
```

Database-backed writes require a `SELECT` query.

## Security and Transaction Notes

- Broker credentials and secrets should come from the registry or pipeline variable configuration.
- TLS settings include `tls`, `tls_ca_file`, `tls_cert_file`, `tls_key_file`, and `tls_server_name`.
- SASL settings include `sasl_mechanism`, `sasl_username`, and `sasl_password`.
- Kafka and SQL operations are not atomic; failure or retry in one system does not roll back the other.

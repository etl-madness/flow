# KAFKA Node Reference

Flow uses the Kafka runtime in `github.com/etl-madness/flow`. The CLI, Visual Builder, Mermaid renderer, XSD, and documentation integrate the upstream `<kafka>` AST node; they do not duplicate Kafka networking code.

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

## Kafka to SQLite

Kafka reads can insert received records into a pre-existing database table:

```xml
<databases>
  <database name="local_sqlite" driver="sqlite" connection_string="./pipeline.db" />
</databases>

<kafka id="LoadEvents" operation="read"
       brokers="{{KafkaBrokers}}" topic="events" group="flow-loader"
       db="local_sqlite" target_table="event_messages"
       max_messages="100" />
```

The target table must already exist. The runtime requires `target_table` for Kafka database reads.

## SQLite to Kafka

Database-backed Kafka writes require a `SELECT` query. The result set is sent to the topic:

```xml
<kafka id="PublishPending" operation="write"
       brokers="{{KafkaBrokers}}" topic="events"
       db="local_sqlite" timeout="30s">
SELECT id, payload FROM pending_events;
</kafka>
```

## Security and transactions

- Broker credentials and other secrets should come from the pipeline variable/registry configuration, not source-controlled XML.
- `SASL_USERNAME`, `SASL_PASSWORD`, broker addresses, and topics support variable interpolation.
- A Kafka/SQL workflow is not atomic: Kafka writes and database commits can succeed or fail independently.
- Database reads require a pre-existing `target_table`.
- Database writes require a `SELECT` query.
- Variable writes require `input_variable`; variable reads require `output_variable`.


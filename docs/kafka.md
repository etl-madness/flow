# Kafka node

`<kafka>` reads a bounded batch from a Kafka topic into a variable or a
database, or writes messages from a variable or database query to a topic.
The node uses consumer groups and an idempotent producer.

## Attributes

| Attribute | Description |
| --- | --- |
| `id` | Optional node ID; generated when omitted. |
| `operation` | Required: `read` or `write`. |
| `brokers` | Required comma-separated `host:port` bootstrap addresses. |
| `topic` | Required topic name. |
| `group` | Consumer group for reads. Required when `commit_offsets` is `true` (default); optional when `commit_offsets="false"`. |
| `start_offset` | `earliest` (default) or `latest` when no committed offset exists, it is out of range, or `group` is omitted. |
| `commit_offsets` | Commit read offsets on success; default `true`. Set to `false` to peek or replay messages without advancing offsets (read only). |
| `output_variable` | Read destination: JSON message array, also stored in `LAST_OUTPUT`. |
| `input_variable` | Write source: JSON message array. |
| `db` | Registered database for a read destination or write query. |
| `target_table` | Pre-existing table for database reads. |
| `timeout` | Overall operation timeout, default `30s`. Reaching `timeout` fails the node. |
| `idle_timeout` | Optional read poll wait duration (`<= timeout`). After broker/topic readiness and any group assignment succeed, an empty poll that reaches `idle_timeout` completes cleanly with `0` messages instead of failing. |
| `max_messages` | Maximum messages per execution, default 100, maximum 10,000. |
| `max_message_bytes` | Maximum accounted size per message, default 1 MiB. |
| `max_batch_bytes` | Maximum accounted batch size, default 4 MiB, maximum 64 MiB. |
| `tls` | Enable TLS; default `false`. TLS verifies certificates. |
| `tls_ca_file` | Optional PEM CA bundle, added to system roots. |
| `tls_cert_file`, `tls_key_file` | Optional PEM client certificate and key; supply both. |
| `tls_server_name` | Optional TLS server-name override. |
| `sasl_mechanism` | `PLAIN`, `SCRAM-SHA-256`, or `SCRAM-SHA-512`. SASL requires TLS. |
| `sasl_username`, `sasl_password` | SASL credentials. |

Supply exactly one read destination (`output_variable` or `db` and
`target_table`), or one write source (`input_variable` or `db` and a SELECT
in the element body). Broker, topic, group, table, TLS file and SASL
string attributes support `{{VariableName}}` interpolation. Supply secrets via
the registry rather than committing them to XML. TLS file paths obey the
configured Flow working-directory confinement.

Sizes include key, value and header bytes plus an allowance per message and
header. Kafka brokers can send oversized compressed batches despite fetch
limits; the client may temporarily buffer more than the configured batch size.
Flow rejects an oversized decoded message or batch without committing offsets.

## Message format

Variable input and output are JSON arrays of envelopes:

```json
[
  {
    "topic": "events",
    "partition": 0,
    "offset": 42,
    "timestamp": "2026-12-11T12:00:00Z",
    "key": "a2V5",
    "value": "aGVsbG8=",
    "headers": [{"key": "source", "value": "Zmxvdw=="}]
  }
]
```

Keys, values and header values are base64-encoded bytes. JSON `null` and an
empty byte string (`""`) are distinct. Headers are an ordered array, so
duplicate names are preserved. Timestamps use RFC 3339. On write, the
configured `topic` is used; envelope topic, partition and offset are not used
to direct the producer. Each input message must explicitly include `value`;
use `null` to publish a tombstone.

## Examples

Read to a variable and publish that batch:

```xml
<flow>
  <kafka id="read_events" operation="read"
         brokers="{{KAFKA_BROKERS}}" topic="events"
         group="flow-consumer" start_offset="earliest"
         output_variable="EVENTS" timeout="30s" />
  <kafka id="write_events" operation="write"
         brokers="{{KAFKA_BROKERS}}" topic="events-copy"
         input_variable="EVENTS" />
</flow>
```

Drain up to 100 messages with a clean `2s` idle timeout when the topic has no
unread messages, or peek from the start of a topic without joining a group or
committing offsets:

```xml
<flow>
  <kafka id="drain_if_available" operation="read"
         brokers="{{KAFKA_BROKERS}}" topic="events"
         group="flow-consumer" idle_timeout="2s" timeout="30s"
         output_variable="AVAILABLE_EVENTS" />
  <kafka id="peek_earliest" operation="read"
         brokers="{{KAFKA_BROKERS}}" topic="events"
         start_offset="earliest" commit_offsets="false"
         idle_timeout="1s" output_variable="PEEKED_EVENTS" />
</flow>
```

For authenticated connections, add attributes such as:

```xml
tls="true" tls_ca_file="certs/ca.pem"
sasl_mechanism="SCRAM-SHA-512"
sasl_username="{{KAFKA_USER}}" sasl_password="{{KAFKA_PASSWORD}}"
```

Read to a pre-existing SQLite table (use equivalent types for other SQL
drivers):

```sql
CREATE TABLE kafka_events (
  "topic" TEXT NOT NULL, "partition" INTEGER NOT NULL,
  "offset" INTEGER NOT NULL, "timestamp" TEXT NOT NULL,
  "key" BLOB, "value" BLOB, "headers" TEXT NOT NULL,
  UNIQUE ("topic", "partition", "offset")
);
```

```xml
<kafka id="load_events" operation="read" brokers="{{KAFKA_BROKERS}}"
       topic="events" group="flow-loader" db="app_db"
       target_table="kafka_events" />
```

Database output inserts one row per message with parameterized SQL. The
`headers` column contains the JSON header array. The database and table must
already exist. The unique constraint detects duplicates; it does not
automatically ignore them.

Publish rows from a SELECT. The query must return columns named `key`, `value`,
`headers` and `timestamp`; keys and values are nullable binary or text,
headers are a nullable JSON header array, and timestamp is nullable RFC 3339
text or a database time value:

```xml
<kafka id="publish_events" operation="write" brokers="{{KAFKA_BROKERS}}"
       topic="events-copy" db="app_db">
  SELECT "key", "value", "headers", "timestamp" FROM kafka_events
</kafka>
```

Use database credentials with read-only permissions for this source. A SELECT
can invoke database functions with side effects; SQL syntax validation is not a
substitute for database permissions.

### Runnable local examples

These complete pipelines target a plaintext Kafka broker on `localhost:9092`:

- [Variable round trip](examples/kafka/variable-roundtrip.xml): publish a JSON
  message variable and read it into another variable.
- [Kafka to SQLite](examples/kafka/kafka-to-sqlite.xml): publish a message and
  load it into SQLite within a transaction.
- [SQLite to Kafka](examples/kafka/sqlite-to-kafka.xml): publish an outbox
  SELECT and read the resulting message into a variable.

The following PowerShell commands run from the repository root and require Go,
Docker, and a running broker. If you have the local, untracked
`private\docker-compose-kafka.yml`, you can start it with the command below.
Skip this step if your broker is already running; do not recreate it just to
run the examples.

```powershell
docker compose -p flow -f .\private\docker-compose-kafka.yml up -d
```

For that Compose container, create the example topics if they do not already
exist:

```powershell
$topics = @('flow-example-variable', 'flow-example-to-sqlite', 'flow-example-from-sqlite')
foreach ($topic in $topics) {
    docker exec kafka bash -lc "cd opt; cd kafka; cd bin; bash kafka-topics.sh --bootstrap-server localhost:9092 --create --if-not-exists --topic $topic --partitions 1 --replication-factor 1"
}
```

Run each example with the included runner:

```powershell
go run .\docs\examples\kafka .\docs\examples\kafka\variable-roundtrip.xml
go run .\docs\examples\kafka .\docs\examples\kafka\kafka-to-sqlite.xml
go run .\docs\examples\kafka .\docs\examples\kafka\sqlite-to-kafka.xml
```

The broker address, topic, and consumer group are variables at the top of each
XML file and can be changed for another environment. These examples use
plaintext without authentication and are intended only for local testing.
Topics, messages, and consumer-group offsets persist on the broker; each run
publishes another message. Successful reads commit offsets automatically, so
subsequent runs continue from the committed position. Old unconsumed messages
may also be returned. Each SQLite database is in memory and disappears when
its pipeline exits.

## Delivery and transactions

Consumer auto-commit is disabled. When `commit_offsets` is `true` (default),
variable output is stored before offsets are committed automatically. A
subsequent pipeline failure can therefore lose downstream processing; the
variable itself is not durable. A failed multi-partition offset commit may have
succeeded for some partitions, so a failed batch is not necessarily replayed in
full.

When `commit_offsets="false"`, offsets are never committed:
- With `group` set, the consumer joins the group to read from its committed
  offsets (or `start_offset` when none exist) and leaves without advancing the
  group's committed position.
- With `group` omitted, the consumer reads all partitions of `topic` directly
  from `start_offset` without consumer-group coordination.
- Inside an enclosing database transaction, rows are inserted into the active
  SQL transaction and the Kafka consumer closes immediately rather than holding
  partition assignments open until SQL commit.

When `idle_timeout` is set on a read, Flow first verifies broker reachability,
topic metadata, and (when `group` is set) consumer-group partition assignment
within the outer `timeout`. Only after readiness succeeds does the
`idle_timeout` window begin; unreachable brokers, authentication errors,
missing topics, or outer `timeout` expirations still fail the node, whereas a
genuinely empty poll returns `0` messages (`[]` in `output_variable` or `"0"`
in `LAST_OUTPUT`).

Database output commits offsets after its database transaction commits. Inside
a transaction group on the same database, this is deferred until the outermost
transaction commits, including nested savepoints. Rollback closes the
consumer without committing its offsets. Kafka and SQL do not share an atomic
transaction: a crash, group rebalance or offset-commit failure after SQL
commit can cause redelivery. A long-running transaction can also exceed the
consumer group's rebalance timeout. A deferred offset commit gets a fresh node
`timeout` after the SQL commit, bounded by the enclosing context. Use an
idempotent database strategy where
duplicates matter. A transaction on another database does not make the Kafka
destination atomic with that database. Avoid multiple reads using the same
consumer group inside one transaction: the first read holds its assignment
until the transaction finishes, which can block the next read's group join.

The producer waits for all in-sync replicas and enables idempotence for
client-level retries. Failed or ambiguous acknowledgments fail the node.
Cancellation is allowed even for in-flight records, so an application-level
retry may duplicate a message already accepted by the broker. Some messages in
a failed batch may already have been acknowledged. Publishing
inside a database transaction cannot be rolled back if that transaction fails.
Ordering is guaranteed only within a Kafka partition. On success, the message
count is stored in `LAST_OUTPUT`.

## Tests

Unit tests do not require a broker. To opt into the broker integration test,
set `FLOW_KAFKA_TEST_BROKERS` and `FLOW_KAFKA_TEST_TOPIC` to a plaintext broker
and a dedicated, pre-existing topic, then run
`go test -run '^TestKafkaBroker(Integration|DatabaseIntegration|ReadWithoutCommitAndIdleTimeoutIntegration)$' .`.
The tests publish messages and create consumer groups on that topic. They cover
variable and database sources and destinations, transaction rollback, and
offset commits. Use a fresh topic with fewer than 1,000 existing messages.

The runnable examples also have an opt-in live test. Set
`FLOW_KAFKA_TEST_BROKERS` and `FLOW_KAFKA_EXAMPLE_TEST_TOPIC_PREFIX`, and
pre-create three dedicated topics by appending `-variable`, `-to-sqlite`, and
`-from-sqlite` to that prefix. Run
`go test -run '^TestKafkaExamplePipelinesLive$' .`. This publishes messages
and creates a `<topic>-reader` consumer group for each topic.

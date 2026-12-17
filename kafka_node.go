package flowcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/twmb/franz-go/pkg/kerr"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/kmsg"
)

const (
	kafkaDefaultMessages     = 100
	kafkaDefaultMessageBytes = 1 << 20
	kafkaDefaultBatchBytes   = 4 << 20
	kafkaMaximumBatchBytes   = 64 << 20
	kafkaMaximumMessages     = 10000
	kafkaDefaultFetchMaxWait = 5 * time.Second
	kafkaMinFetchMaxWait     = 10 * time.Millisecond
)

type kafkaConsumer interface {
	WaitReady(context.Context) error
	PollRecords(context.Context, int) kgo.Fetches
	CommitRecords(context.Context, ...*kgo.Record) error
	CloseAllowingRebalance()
}

type kafkaGroupReadiness struct {
	assignedOnce sync.Once
	assignedCh   chan struct{}
	errMu        sync.Mutex
	groupErr     error
	errNotify    chan struct{}
}

func newKafkaGroupReadiness() *kafkaGroupReadiness {
	return &kafkaGroupReadiness{
		assignedCh: make(chan struct{}),
		errNotify:  make(chan struct{}, 1),
	}
}

func (r *kafkaGroupReadiness) onAssigned(context.Context, *kgo.Client, map[string][]int32) {
	r.assignedOnce.Do(func() {
		close(r.assignedCh)
	})
}

func (r *kafkaGroupReadiness) OnGroupManageError(err error) {
	if err == nil || kerr.IsRetriable(err) {
		return
	}
	r.errMu.Lock()
	r.groupErr = err
	r.errMu.Unlock()
	select {
	case r.errNotify <- struct{}{}:
	default:
	}
}

type kafkaReadClient struct {
	*kgo.Client
	topic     string
	readiness *kafkaGroupReadiness
}

func (c *kafkaReadClient) WaitReady(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for {
		req := kmsg.NewPtrMetadataRequest()
		req.AllowAutoTopicCreation = false
		reqTopic := kmsg.NewMetadataRequestTopic()
		reqTopic.Topic = kmsg.StringPtr(c.topic)
		req.Topics = append(req.Topics, reqTopic)
		resp, err := req.RequestWith(ctx, c.Client)
		if err != nil {
			return err
		}
		if len(resp.Topics) == 0 {
			return fmt.Errorf("metadata response missing topic %q", c.topic)
		}
		topicMeta := resp.Topics[0]
		if topicErr := kerr.ErrorForCode(topicMeta.ErrorCode); topicErr != nil {
			if errors.Is(topicErr, kerr.LeaderNotAvailable) || errors.Is(topicErr, kerr.ListenerNotFound) {
				if err := sleepWithContext(ctx, 50*time.Millisecond); err != nil {
					return err
				}
				continue
			}
			return fmt.Errorf("topic %q metadata error: %w", c.topic, topicErr)
		}
		if len(topicMeta.Partitions) == 0 {
			return fmt.Errorf("topic %q has no partitions", c.topic)
		}
		leaderPending := false
		for _, p := range topicMeta.Partitions {
			if partErr := kerr.ErrorForCode(p.ErrorCode); partErr != nil {
				if errors.Is(partErr, kerr.LeaderNotAvailable) || errors.Is(partErr, kerr.ListenerNotFound) ||
					errors.Is(partErr, kerr.ReplicaNotAvailable) {
					leaderPending = true
					continue
				}
				return fmt.Errorf("topic %q partition %d error: %w", c.topic, p.Partition, partErr)
			}
		}
		if !leaderPending {
			break
		}
		if err := sleepWithContext(ctx, 50*time.Millisecond); err != nil {
			return err
		}
	}

	if c.readiness == nil {
		return nil
	}
	for {
		select {
		case <-c.readiness.assignedCh:
			return nil
		case <-c.readiness.errNotify:
			c.readiness.errMu.Lock()
			err := c.readiness.groupErr
			c.readiness.errMu.Unlock()
			select {
			case <-c.readiness.assignedCh:
				return nil
			default:
			}
			if err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func buildKafkaConsumerOptions(baseOpts []kgo.Opt, elem KafkaElement, idleDuration time.Duration) ([]kgo.Opt, *kafkaGroupReadiness) {
	opts := make([]kgo.Opt, len(baseOpts))
	copy(opts, baseOpts)

	start := kgo.NewOffset().AtStart()
	if strings.EqualFold(elem.StartOffset, "latest") {
		start = kgo.NewOffset().AtEnd()
	}

	var readiness *kafkaGroupReadiness
	if strings.TrimSpace(elem.Group) != "" {
		opts = append(opts,
			kgo.ConsumerGroup(elem.Group),
			kgo.ConsumeTopics(elem.Topic),
			kgo.ConsumeResetOffset(start),
			kgo.DisableAutoCommit(),
			kgo.BlockRebalanceOnPoll(),
		)
		if idleDuration > 0 {
			readiness = newKafkaGroupReadiness()
			opts = append(opts, kgo.OnPartitionsAssigned(readiness.onAssigned), kgo.WithHooks(readiness))
		}
	} else {
		opts = append(opts,
			kgo.ConsumeTopics(elem.Topic),
			kgo.ConsumeStartOffset(start),
			kgo.ConsumeResetOffset(start),
		)
	}

	opts = append(opts,
		kgo.FetchMaxBytes(int32(elem.MaxBatchBytes)),
		kgo.FetchMaxPartitionBytes(int32(elem.MaxBatchBytes)),
		kgo.AllowIdempotentProduceCancellation(),
	)
	if idleDuration > 0 && idleDuration < kafkaDefaultFetchMaxWait {
		fetchWait := idleDuration
		if fetchWait < kafkaMinFetchMaxWait {
			fetchWait = kafkaMinFetchMaxWait
		}
		opts = append(opts, kgo.FetchMaxWait(fetchWait))
	}
	return opts, readiness
}

func redactKafkaError(err error, elem KafkaElement) string {
	message := err.Error()
	for _, secret := range []string{elem.SASLPassword, elem.SASLUsername} {
		if secret != "" {
			message = strings.ReplaceAll(message, secret, "[redacted]")
		}
	}
	return message
}

func kafkaDefaults(elem *KafkaElement) {
	if elem.Timeout == "" {
		elem.Timeout = kafkaDefaultTimeout.String()
	}
	if elem.MaxMessages == 0 {
		elem.MaxMessages = kafkaDefaultMessages
	}
	if elem.MaxMessageBytes == 0 {
		elem.MaxMessageBytes = kafkaDefaultMessageBytes
	}
	if elem.MaxBatchBytes == 0 {
		elem.MaxBatchBytes = kafkaDefaultBatchBytes
	}
}

func (e *Executor) executeKafkaNode(ctx context.Context, elem KafkaElement, results *[]ScriptResult) bool {
	started := time.Now()
	elem.Operation = strings.ToLower(strings.TrimSpace(elem.Operation))
	elem.StartOffset = strings.ToLower(strings.TrimSpace(elem.StartOffset))
	result := ScriptResult{ScriptID: elem.ID}
	finish := func(err error, count int) bool {
		result.Duration = time.Since(started).String()
		if err != nil {
			result.ReturnCode = redactKafkaError(err, elem)
		} else {
			result.ReturnCode = 0
			result.ResultsString = fmt.Sprintf("Kafka %s: %d message(s)", elem.Operation, count)
		}
		e.appendResult(results, result)
		return err != nil
	}

	for _, field := range []*string{
		&elem.Brokers, &elem.Topic, &elem.Group, &elem.TargetTable,
		&elem.TLSCAFile, &elem.TLSCertFile, &elem.TLSKeyFile, &elem.TLSServerName,
		&elem.SASLMechanism, &elem.SASLUsername, &elem.SASLPassword,
	} {
		*field = e.registry.InterpolateVars(*field)
	}
	kafkaDefaults(&elem)
	if errs := validateKafkaElement(elem); len(errs) != 0 {
		return finish(errors.New(strings.Join(errs, "; ")), 0)
	}
	if elem.MaxMessages > kafkaMaximumMessages || elem.MaxBatchBytes > kafkaMaximumBatchBytes ||
		elem.MaxMessageBytes > elem.MaxBatchBytes {
		return finish(errors.New("Kafka limits exceed supported bounds or max_message_bytes exceeds max_batch_bytes"), 0)
	}
	duration, err := time.ParseDuration(elem.Timeout)
	if err != nil || duration <= 0 {
		return finish(errors.New("invalid Kafka timeout"), 0)
	}
	var idleDuration time.Duration
	if elem.IdleTimeout != "" {
		idleDuration, err = time.ParseDuration(elem.IdleTimeout)
		if err != nil || idleDuration <= 0 {
			return finish(errors.New("invalid Kafka idle_timeout"), 0)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	conn := KafkaConnectionConfig{
		Brokers: elem.Brokers, TLS: elem.TLS, TLSCAFile: elem.TLSCAFile,
		TLSCertFile: elem.TLSCertFile, TLSKeyFile: elem.TLSKeyFile,
		TLSServerName: elem.TLSServerName, SASLMechanism: elem.SASLMechanism,
		SASLUsername: elem.SASLUsername, SASLPassword: elem.SASLPassword,
	}
	for _, path := range []*string{&conn.TLSCAFile, &conn.TLSCertFile, &conn.TLSKeyFile} {
		if *path != "" {
			*path, err = ResolveConfinedPath(e.workDir, *path)
			if err != nil {
				return finish(fmt.Errorf("invalid Kafka TLS file path: %w", err), 0)
			}
		}
	}
	opts, err := buildKafkaConnectionOptions(conn)
	if err != nil {
		return finish(err, 0)
	}
	if strings.EqualFold(elem.Operation, "read") {
		consumerOpts, readiness := buildKafkaConsumerOptions(opts, elem, idleDuration)
		client, err := kgo.NewClient(consumerOpts...)
		if err != nil {
			return finish(fmt.Errorf("create Kafka consumer: %w", err), 0)
		}
		consumer := &kafkaReadClient{Client: client, topic: elem.Topic, readiness: readiness}
		count, err := e.executeKafkaRead(ctx, elem, consumer)
		return finish(err, count)
	}

	client, err := kgo.NewClient(opts...)
	if err != nil {
		return finish(fmt.Errorf("create Kafka producer: %w", err), 0)
	}
	defer client.Close()
	count, err := e.executeKafkaProduce(ctx, elem, client)
	if err == nil {
		e.storeScriptOutput("", fmt.Sprint(count))
	}
	return finish(err, count)
}

func kafkaRecordSize(record *kgo.Record) int {
	size := 64 + len(record.Key) + len(record.Value)
	for _, header := range record.Headers {
		size += 64 + len(header.Key) + len(header.Value)
	}
	return size
}

func (e *Executor) executeKafkaRead(ctx context.Context, elem KafkaElement, consumer kafkaConsumer) (int, error) {
	owned := true
	defer func() {
		if owned {
			consumer.CloseAllowingRebalance()
		}
	}()
	commitTimeout := kafkaDefaultTimeout
	if elem.Timeout != "" {
		var err error
		commitTimeout, err = time.ParseDuration(elem.Timeout)
		if err != nil || commitTimeout <= 0 {
			return 0, errors.New("invalid Kafka timeout")
		}
	}
	var idleTimeout time.Duration
	if elem.IdleTimeout != "" {
		var err error
		idleTimeout, err = time.ParseDuration(elem.IdleTimeout)
		if err != nil || idleTimeout <= 0 {
			return 0, errors.New("invalid Kafka idle_timeout")
		}
	}
	pollCtx := ctx
	var pollCancel context.CancelFunc
	if idleTimeout > 0 {
		if err := consumer.WaitReady(ctx); err != nil {
			return 0, fmt.Errorf("Kafka consumer readiness failed: %w", err)
		}
		pollCtx, pollCancel = context.WithTimeout(ctx, idleTimeout)
		defer pollCancel()
	}
	fetches := consumer.PollRecords(pollCtx, elem.MaxMessages)
	if fetchErrs := fetches.Errors(); len(fetchErrs) != 0 {
		if idleTimeout == 0 || ctx.Err() != nil {
			return 0, fmt.Errorf("Kafka fetch failed: %w", fetchErrs[0].Err)
		}
		for _, fe := range fetchErrs {
			if !errors.Is(fe.Err, context.DeadlineExceeded) {
				return 0, fmt.Errorf("Kafka fetch failed: %w", fe.Err)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("Kafka fetch canceled: %w", err)
	}
	records := fetches.Records()
	if len(records) > elem.MaxMessages {
		return 0, errors.New("Kafka batch exceeds configured message limit")
	}
	totalBytes := 0
	messages := make([]kafkaEnvelope, 0, len(records))
	for _, record := range records {
		size := kafkaRecordSize(record)
		if size > elem.MaxMessageBytes || size > elem.MaxBatchBytes-totalBytes {
			return 0, errors.New("Kafka message or batch exceeds configured size limit")
		}
		totalBytes += size
		messages = append(messages, kafkaEnvelopeFromRecord(record))
	}
	commitOffsets := elem.commitOffsetsEnabled()
	if elem.OutputVar != "" {
		data, err := json.Marshal(messages)
		if err != nil {
			return 0, fmt.Errorf("encode Kafka messages: %w", err)
		}
		e.storeScriptOutput(elem.OutputVar, string(data))
		if commitOffsets && len(records) != 0 {
			if err := consumer.CommitRecords(ctx, records...); err != nil {
				return len(records), fmt.Errorf("commit Kafka offsets after storing output variable: %w", err)
			}
		}
		return len(records), nil
	}

	tx := e.getActiveTx(elem.DBName)
	if tx != nil {
		if err := e.insertKafkaMessages(ctx, elem, tx, messages); err != nil {
			return 0, err
		}
		if !commitOffsets || len(records) == 0 {
			e.storeScriptOutput("", fmt.Sprint(len(records)))
			return len(records), nil
		}
		if !registerTransactionCallbacks(ctx, elem.DBName, func(commitCtx context.Context) error {
			commitCtx, cancel := context.WithTimeout(commitCtx, commitTimeout)
			defer cancel()
			if err := consumer.CommitRecords(commitCtx, records...); err != nil {
				return fmt.Errorf("commit Kafka offsets after database commit: %s", redactKafkaError(err, elem))
			}
			return nil
		}, consumer.CloseAllowingRebalance) {
			return 0, errors.New("active database transaction cannot defer Kafka offset commit")
		}
		owned = false
	} else {
		handle, err := e.registry.GetDBHandle(elem.DBName)
		if err != nil {
			return 0, err
		}
		var ownTx *sql.Tx
		if conn := e.getActiveConn(elem.DBName); conn != nil {
			ownTx, err = conn.BeginTx(ctx, nil)
		} else {
			ownTx, err = handle.Conn.BeginTx(ctx, nil)
		}
		if err != nil {
			return 0, fmt.Errorf("begin Kafka database transaction: %w", err)
		}
		defer ownTx.Rollback()
		if err := e.insertKafkaMessages(ctx, elem, ownTx, messages); err != nil {
			return 0, err
		}
		if err := ownTx.Commit(); err != nil {
			return 0, fmt.Errorf("commit Kafka database transaction: %w", err)
		}
		if commitOffsets && len(records) != 0 {
			if err := consumer.CommitRecords(ctx, records...); err != nil {
				return len(records), fmt.Errorf("commit Kafka offsets after database commit: %w", err)
			}
		}
	}
	e.storeScriptOutput("", fmt.Sprint(len(records)))
	return len(records), nil
}

func (e *Executor) insertKafkaMessages(ctx context.Context, elem KafkaElement, tx *sql.Tx, messages []kafkaEnvelope) error {
	if err := ValidateSQLTableRef("target_table", elem.TargetTable); err != nil {
		return err
	}
	handle, err := e.registry.GetDBHandle(elem.DBName)
	if err != nil {
		return err
	}
	columns := []string{"topic", "partition", "offset", "timestamp", "key", "value", "headers"}
	quoted := make([]string, len(columns))
	binds := make([]string, len(columns))
	for i, column := range columns {
		quoted[i] = quoteIdent(handle.Driver, column)
		binds[i] = formatPlaceholder(handle.Driver, i+1)
	}
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		quoteTableRef(handle.Driver, elem.TargetTable), strings.Join(quoted, ","), strings.Join(binds, ","))
	for _, message := range messages {
		headers, err := json.Marshal(message.Headers)
		if err != nil {
			return fmt.Errorf("encode Kafka headers: %w", err)
		}
		if _, err := tx.ExecContext(ctx, query, message.Topic, message.Partition, message.Offset,
			message.Timestamp.Format(time.RFC3339Nano), message.Key, message.Value, string(headers)); err != nil {
			return fmt.Errorf("insert Kafka message: %w", err)
		}
	}
	return nil
}

# VetSoft - Golang Instructions

## Interfaces

- Interfaces should be defined where they are used, typically in the same file. It's ok to define interfaces in multiple places where they're used. Most interfaces should no be exported.
- For API services, used DDD to co-locate the models, handlers, serivces and repositories that are specific to that domain. They should all be in the same package.
- Do not use ORMs.
- Add context with comments in the code.

## Rules

- Do not use environment varibles, use flags instead.
- Flags should only be read in the main package.
- Prefer command-line flags and config / .env file over environment variables.
- Generate code from OpenAPI specifications. Create OpenAPI specifications for APIs and generate the code from these specifications.
- Use the [standard go project layout](https://github.com/golang-standards/project-layout). You should only need the api, cmd and internal folders to begin with. Use pkg only if you need to export your code to be used by other repositories.

## Files and packages

Your package should contain all the code related to a 'slice' of functionality.  This is [vertical slice](https://www.jimmybogard.com/vertical-slice-architecture/) package design approach.

Avoid creating packages for layers (e.g. `service`, `repository`, `model`).

For a web server, common package file name conventions are `{handler, consumer, service, repo}.go`. A single file with the name of the package will suffice for small packages.

```markdown
└── names
    ├── handler.go     # HTTP handling.
    ├── consumer.go    # If using kafka consumers.
    ├── service.go     # Business logic.
    └── repo.go        # DB specific calls.
```

## Errors

- Following [adding-information-to errors](https://google.github.io/styleguide/go/best-practices#adding-information-to-errors),  when enhancing an error message string, don't wrap errors when `"%w"`.
- We use `"%v"` instead of `"%w"` to avoid losing the original error type or having to check wrapped errors.

```go
// Bad
return fmt.Errorf("extra info: %w", err)
// Good
return fmt.Errorf("extra info: %v", err)
```

## Logging

- Use JSON structured logging when deployed with [slog](https://pkg.go.dev/log/slog#pkg-overview).
- `Error` logging should be limited to the highest level in the application (e.g. http handlers or the `main` package).
- `Info` and `Debug` logging can be at the point in the code where it makes sense.

## Testing

- Favor component / integration tests (testing through the API with running dependencies) over unit tests.
- Use the standard library `testing` package for unit tests.
- Avoid creating `_test` package unless it is needed.

## CDC Consumer Applications

For Change Data Capture (CDC) consumer applications that process Kafka messages:

### Package Structure

Use vertical slice architecture with domain-specific packages:

```
internal/
└── {domain}/              # e.g., billingtrigger, inventory, etc.
    ├── models.go          # Domain models, message types, stats
    ├── consumer.go        # Kafka consumer logic
    ├── service.go         # Business logic for message processing
    ├── repo.go           # Database operations
    └── {domain}.go       # Public API/factory functions
```

### Key Principles

1. **Domain-Specific**: Name everything specifically for your domain (e.g., `NewDefaultBillingTriggerConsumer` not `NewConsumerService`)

2. **No Generic Abstractions**: Avoid creating generic "messaging" or "consumer" packages. Keep everything domain-specific.

3. **Inline Useful Components**: Include message metadata, tracing, and statistics directly in your domain package rather than abstracting them.

4. **Validation**: Add domain-specific validation (e.g., topic name validation) in your factory functions.

### Consumer Implementation Pattern

```go
// Domain-specific consumer factory with validation
func NewDomainConsumer(kafkaClient *kafka.Client, dbClient *db.Client, batchSize int) (*Consumer, error) {
    // Validate domain-specific constraints
    expectedTopic := "your-domain-topic"
    if kafkaClient.GetTopic() != expectedTopic {
        return nil, fmt.Errorf("kafka client configured for wrong topic: expected %s, got %s",
            expectedTopic, kafkaClient.GetTopic())
    }

    // Create domain-specific components
    svc := newDomainService()
    repo := newDomainRepo(dbClient)

    return NewConsumer(kafkaClient, batchSize, svc, repo)
}

// Consumer directly implements Kafka logic without generic abstractions
type Consumer struct {
    kafkaClient *kafka.Client
    consumerGrp sarama.ConsumerGroup
    service     *service
    repo        repository
    stats       *Stats
    // ... other fields
}
```

### Message Processing Pattern

```go
// Include message metadata for tracing
type MessageWithMetadata struct {
    Value     []byte
    Topic     string
    Partition int32
    Offset    int64
    Timestamp time.Time
    // ... other metadata
}

// Domain-specific batch processing
func (c *Consumer) processBatch(ctx context.Context, messages []*sarama.ConsumerMessage) error {
    // Convert to domain metadata wrapper
    messagesWithMetadata := make([]*MessageWithMetadata, len(messages))
    for i, msg := range messages {
        messagesWithMetadata[i] = NewMessageWithMetadata(msg)
    }

    // Process with domain service - NEVER return error for invalid messages
    records, err := c.service.processMessageBatch(messagesWithMetadata)
    if err != nil {
        return fmt.Errorf("failed to process %s messages: %v", domainName, err)
    }

    // Handle case where all messages were invalid (records == 0)
    if len(records) == 0 {
        // Still return success - invalid messages should be skipped, not retried
        return nil
    }

    // Store with domain repository
    return c.repo.upsertBatch(ctx, records)
}

// Service layer should NEVER return errors for invalid messages
func (s *service) processMessageBatch(messages []*MessageWithMetadata) ([]*Record, error) {
    records := make([]*Record, 0, len(messages))
    var errorCount int

    for i, msgWithMetadata := range messages {
        record, err := s.processMessage(msgWithMetadata)
        if err != nil {
            // Log invalid message and skip it (do not retry)
            slog.Warn("Skipping invalid message",
                "error", err,
                "kafka.traceID", msgWithMetadata.GetTraceID(),
                "action", "message_skipped")
            errorCount++
            continue // Skip invalid messages
        }
        records = append(records, record)
    }

    // ALWAYS return success, even if some/all messages were invalid
    // Invalid messages are logged and skipped to prevent infinite retry loops
    return records, nil
}
```

### What to Avoid

- ❌ Generic `messaging` packages with `BatchProcessor` interfaces
- ❌ Abstract consumer factories that work for "any domain"
- ❌ Layer-based packages (`service`, `repository`, `model`)
- ❌ Generic error types or complex error wrapping
- ❌ Over-engineered abstractions for single-use cases

### Invalid Message Handling

**Critical Rule**: Invalid messages must be logged and skipped, never retried.

```go
// ❌ BAD - This causes infinite retry loops
if len(records) == 0 && errorCount > 0 {
    return nil, fmt.Errorf("failed to process any messages in batch")
}

// ✅ GOOD - Always return success, log and skip invalid messages
slog.Warn("Some messages were invalid and skipped",
    "invalidCount", errorCount,
    "validCount", len(records))
return records, nil // Always return success
```

**Why this matters**: If you return an error for invalid messages, Kafka will not commit the offsets and will keep redelivering the same invalid messages, causing:
- Infinite retry loops
- Consumer group rebalancing
- Resource waste
- Service instability


## Acceptable abbreviations

Do not drop letters or use initialisms to save typing. See: [variable names](https://google.github.io/styleguide/go/decisions#variable-names), and [intialisms](https://google.github.io/styleguide/go/decisions#initialisms).

The following are exceptions to this rule, these abbreviations that are acceptable for un-exported variables:

```text
addr - address
cfg - config
ctx - context
db - database
env - environment
repo - repository
res - result
resp - response
req - request
src - source
svc - service
tx - transaction
r - request (in http handler)
w - writer (in http handler)
```

## Golang Library Recommendations

According to the [Least mechanism](https://google.github.io/styleguide/go/guide#least-mechanism), we prefer what exists in the standard library.

If looking for a library beyond the std lib, these are libraries we recommend if the situation warrants.

| Category               | Library                                                       | Description                                                          |
|------------------------|---------------------------------------------------------------|----------------------------------------------------------------------|
| API Design             | [OAPI codegen](https://github.com/oapi-codegen/oapi-codegen/) | OpenAPI based 'Design-first' HTTP server and client code-generation. |
|                        | [Validator](https://github.com/go-playground/validator)       | Validation of request data.                                          |
| Cloud                  | [AWS SDK](https://aws.github.io/aws-sdk-go-v2/docs/)          |                                                                      |
| Database               | [MySQL Driver](https://github.com/go-sql-driver/mysql)        |                                                                      |
|                        | [SQLx](https://github.com/jmoiron/sqlx)                       |                                                                      |
| Routing and Middleware | [net/http](https://pkg.go.dev/net/http)                       | *Note*: We prefer the std lib package.                               |
| Testing                | [go-cmp](https://github.com/google/go-cmp)                    | Structural comparison of values.                                     |


*Note*: Use of assertion libraries like testify/assert is not permitted as part of our standards and style-guide. %
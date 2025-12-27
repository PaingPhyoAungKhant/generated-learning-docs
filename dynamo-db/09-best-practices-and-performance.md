# DynamoDB: Best Practices and Performance

## Table of Contents
- [Capacity Planning](#capacity-planning)
- [Read/Write Capacity Units](#readwrite-capacity-units)
- [Throttling and Handling](#throttling-and-handling)
- [Connection Pooling](#connection-pooling)
- [Error Handling and Retries](#error-handling-and-retries)
- [Monitoring and CloudWatch](#monitoring-and-cloudwatch)
- [Cost Optimization](#cost-optimization)
- [Security Best Practices](#security-best-practices)
- [Backup and Restore](#backup-and-restore)
- [Summary](#summary)

---

## Capacity Planning

### Understanding Capacity Units

```go
// Read Capacity Unit (RCU)
// - 1 RCU = 1 strongly consistent read of 4 KB per second
// - 1 RCU = 2 eventually consistent reads of 4 KB per second

// Write Capacity Unit (WCU)
// - 1 WCU = 1 write of 1 KB per second

// Example calculation:
// Item size: 2 KB
// Reads: 100 strongly consistent reads/second
// RCU needed: (100 reads * 2 KB) / 4 KB = 50 RCU

// Item size: 500 bytes
// Writes: 200 writes/second
// WCU needed: (200 writes * 0.5 KB) / 1 KB = 100 WCU
```

### Capacity Planning Process

```go
// 1. Measure item sizes
func calculateItemSize(item map[string]types.AttributeValue) int {
    size := 0
    for name, value := range item {
        size += len(name) // Attribute name
        // Add value size based on type
        switch v := value.(type) {
        case *types.AttributeValueMemberS:
            size += len(v.Value)
        case *types.AttributeValueMemberN:
            size += len(v.Value)
        // ... handle other types
        }
    }
    return size
}

// 2. Estimate read/write patterns
// 3. Calculate required capacity
// 4. Add buffer (20-30%)
// 5. Monitor and adjust
```

---

## Read/Write Capacity Units

### RCU Calculation

```go
// Strongly consistent read
// RCU = ceil(item_size / 4 KB)

// Eventually consistent read
// RCU = ceil(item_size / 4 KB) / 2

func calculateRCU(itemSizeKB float64, consistent bool) int {
    rcu := math.Ceil(itemSizeKB / 4.0)
    if !consistent {
        rcu = rcu / 2.0
    }
    return int(rcu)
}
```

### WCU Calculation

```go
// Write capacity unit
// WCU = ceil(item_size / 1 KB)

func calculateWCU(itemSizeKB float64) int {
    return int(math.Ceil(itemSizeKB / 1.0))
}
```

### GSI Capacity

```go
// GSI has separate capacity
// Each base table write also writes to GSI
// Total WCU = Base table WCU + GSI WCU

// Example:
// Base table write: 1 KB item = 1 WCU
// GSI write (ALL projection): 1 KB = 1 WCU
// Total: 2 WCU per write
```

---

## Throttling and Handling

### Understanding Throttling

```go
// Throttling occurs when:
// - Exceed provisioned capacity
// - Hot partition receives too much traffic
// - Burst capacity exhausted

// Throttling errors:
// - ProvisionedThroughputExceededException
// - ThrottlingException
```

### Exponential Backoff

```go
func putItemWithRetry(client *dynamodb.Client, item map[string]types.AttributeValue, maxRetries int) error {
    var lastErr error
    
    for i := 0; i < maxRetries; i++ {
        _, err := client.PutItem(context.TODO(), &dynamodb.PutItemInput{
            TableName: aws.String("Users"),
            Item:       item,
        })
        
        if err == nil {
            return nil
        }
        
        // Check if throttling error
        var throttlingErr *types.ProvisionedThroughputExceededException
        if errors.As(err, &throttlingErr) {
            // Exponential backoff
            backoff := time.Duration(math.Pow(2, float64(i))) * time.Millisecond * 100
            time.Sleep(backoff)
            lastErr = err
            continue
        }
        
        // Other error, don't retry
        return err
    }
    
    return fmt.Errorf("max retries exceeded: %w", lastErr)
}
```

### SDK Retry Configuration

```go
// Configure automatic retries in SDK
cfg, err := config.LoadDefaultConfig(context.TODO(),
    config.WithRetryMaxAttempts(3),
    config.WithRetryMode(aws.RetryModeAdaptive),
)
```

---

## Connection Pooling

### HTTP Client Configuration

```go
// Configure HTTP client for connection pooling
import "net/http"

func createDynamoDBClient() *dynamodb.Client {
    cfg, _ := config.LoadDefaultConfig(context.TODO())
    
    // Custom HTTP client with connection pooling
    httpClient := &http.Client{
        Transport: &http.Transport{
            MaxIdleConns:        100,
            MaxIdleConnsPerHost: 10,
            IdleConnTimeout:     90 * time.Second,
        },
        Timeout: 30 * time.Second,
    }
    
    // Apply custom HTTP client to config
    cfg.HTTPClient = httpClient
    
    return dynamodb.NewFromConfig(cfg)
}
```

---

## Error Handling and Retries

### Comprehensive Error Handling

```go
func handleDynamoDBError(err error) error {
    if err == nil {
        return nil
    }
    
    // Throttling errors
    var throttlingErr *types.ProvisionedThroughputExceededException
    if errors.As(err, &throttlingErr) {
        // Retry with backoff
        return fmt.Errorf("throttled: %w", err)
    }
    
    // Conditional check failed
    var condErr *types.ConditionalCheckFailedException
    if errors.As(err, &condErr) {
        // Item already exists or condition not met
        return fmt.Errorf("condition failed: %w", err)
    }
    
    // Resource not found
    var notFoundErr *types.ResourceNotFoundException
    if errors.As(err, &notFoundErr) {
        return fmt.Errorf("resource not found: %w", err)
    }
    
    // Validation error
    var validationErr *types.ValidationException
    if errors.As(err, &validationErr) {
        return fmt.Errorf("validation error: %w", err)
    }
    
    // Unknown error
    return fmt.Errorf("dynamodb error: %w", err)
}
```

### Retry Strategy

```go
type RetryConfig struct {
    MaxRetries      int
    InitialBackoff  time.Duration
    MaxBackoff      time.Duration
    BackoffMultiplier float64
}

func retryOperation(operation func() error, config RetryConfig) error {
    var lastErr error
    
    for i := 0; i < config.MaxRetries; i++ {
        err := operation()
        if err == nil {
            return nil
        }
        
        // Check if retryable
        if !isRetryableError(err) {
            return err
        }
        
        lastErr = err
        
        // Calculate backoff
        backoff := time.Duration(float64(config.InitialBackoff) * math.Pow(config.BackoffMultiplier, float64(i)))
        if backoff > config.MaxBackoff {
            backoff = config.MaxBackoff
        }
        
        time.Sleep(backoff)
    }
    
    return fmt.Errorf("max retries exceeded: %w", lastErr)
}

func isRetryableError(err error) bool {
    var throttlingErr *types.ProvisionedThroughputExceededException
    var serviceErr *types.InternalServerError
    return errors.As(err, &throttlingErr) || errors.As(err, &serviceErr)
}
```

---

## Monitoring and CloudWatch

### Key Metrics

```go
// Important CloudWatch metrics:
// - ConsumedReadCapacityUnits
// - ConsumedWriteCapacityUnits
// - ProvisionedReadCapacityUnits
// - ProvisionedWriteCapacityUnits
// - ThrottledRequests
// - UserErrors
// - SystemErrors

// Monitor these metrics:
// 1. Capacity utilization
// 2. Throttling events
// 3. Error rates
// 4. Latency (P50, P99)
```

### Setting Up Alarms

```go
// Example: CloudWatch alarm for throttling
// (Typically done via CloudFormation or Console)
//
// Alarm: HighThrottleRate
// Metric: ThrottledRequests
// Threshold: > 10 requests/minute
// Action: Send SNS notification
```

### Custom Metrics

```go
// Publish custom metrics
import "github.com/aws/aws-sdk-go-v2/service/cloudwatch"

func publishCustomMetric(client *cloudwatch.Client, metricName string, value float64) error {
    _, err := client.PutMetricData(context.TODO(), &cloudwatch.PutMetricDataInput{
        Namespace: aws.String("MyApp/DynamoDB"),
        MetricData: []types.MetricDatum{
            {
                MetricName: aws.String(metricName),
                Value:      aws.Float64(value),
                Timestamp:  aws.Time(time.Now()),
            },
        },
    })
    return err
}
```

---

## Cost Optimization

### Strategies

```go
// 1. Use eventually consistent reads when possible
// Saves 50% on read costs

func getItemEventuallyConsistent(client *dynamodb.Client, key map[string]types.AttributeValue) (*User, error) {
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName:      aws.String("Users"),
        Key:            key,
        ConsistentRead: aws.Bool(false), // Eventually consistent (cheaper)
    })
    // ...
}

// 2. Use KEYS_ONLY projection for GSIs
// Reduces storage and write costs

// 3. Use TTL for temporary data
// Automatically deletes old data

// 4. Batch operations
// More efficient than individual operations

// 5. Use on-demand for unpredictable traffic
// Pay only for what you use
```

### Cost Calculation

```go
// Example cost calculation:
// On-demand pricing:
// - Write: $1.25 per million write units
// - Read: $0.25 per million read units
// - Storage: $0.25 per GB-month

// Provisioned pricing:
// - Write: $0.00065 per WCU-hour
// - Read: $0.00013 per RCU-hour
// - Storage: $0.25 per GB-month

func calculateMonthlyCost(writes, reads int, storageGB float64, onDemand bool) float64 {
    if onDemand {
        writeCost := float64(writes) / 1_000_000 * 1.25
        readCost := float64(reads) / 1_000_000 * 0.25
        storageCost := storageGB * 0.25
        return writeCost + readCost + storageCost
    }
    
    // Provisioned calculation
    // Assume 730 hours/month
    // Need to calculate required capacity first
    return 0 // Calculate based on capacity
}
```

---

## Security Best Practices

### IAM Policies

```go
// Principle of least privilege
// Grant only necessary permissions

// Example IAM policy:
{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Action": [
                "dynamodb:GetItem",
                "dynamodb:PutItem",
                "dynamodb:UpdateItem"
            ],
            "Resource": "arn:aws:dynamodb:region:account:table/Users"
        }
    ]
}
```

### Encryption

```go
// Enable encryption at rest
func createEncryptedTable(client *dynamodb.Client) error {
    _, err := client.CreateTable(context.TODO(), &dynamodb.CreateTableInput{
        TableName: aws.String("Users"),
        // ... other configuration
        SSESpecification: &types.SSESpecification{
            Enabled:        aws.Bool(true),
            SSEType:        types.SSETypeKms,
            KMSMasterKeyId: aws.String("arn:aws:kms:..."),
        },
    })
    return err
}
```

### VPC Endpoints

```go
// Use VPC endpoints for private access
// No internet gateway needed
// More secure and potentially faster
```

---

## Backup and Restore

### On-Demand Backups

```go
// Create on-demand backup
func createBackup(client *dynamodb.Client, tableName, backupName string) error {
    _, err := client.CreateBackup(context.TODO(), &dynamodb.CreateBackupInput{
        TableName: aws.String(tableName),
        BackupName: aws.String(backupName),
    })
    return err
}
```

### Restore from Backup

```go
// Restore table from backup
func restoreFromBackup(client *dynamodb.Client, backupArn, targetTableName string) error {
    _, err := client.RestoreTableFromBackup(context.TODO(), &dynamodb.RestoreTableFromBackupInput{
        TargetTableName: aws.String(targetTableName),
        BackupArn:       aws.String(backupArn),
    })
    return err
}
```

### Point-in-Time Recovery

```go
// Enable PITR for continuous backups
func enablePITR(client *dynamodb.Client, tableName string) error {
    _, err := client.UpdateContinuousBackups(context.TODO(), &dynamodb.UpdateContinuousBackupsInput{
        TableName: aws.String(tableName),
        PointInTimeRecoverySpecification: &types.PointInTimeRecoverySpecification{
            PointInTimeRecoveryEnabled: aws.Bool(true),
        },
    })
    return err
}
```

---

## Summary

**Key Takeaways:**

1. ✅ **Capacity Planning**: Calculate RCU/WCU based on item size and traffic
2. ✅ **Throttling**: Implement exponential backoff for retries
3. ✅ **Connection Pooling**: Configure HTTP client for efficiency
4. ✅ **Error Handling**: Handle different error types appropriately
5. ✅ **Monitoring**: Track CloudWatch metrics for performance
6. ✅ **Cost Optimization**: Use eventually consistent reads, TTL, batching
7. ✅ **Security**: IAM policies, encryption, VPC endpoints
8. ✅ **Backup**: On-demand backups and PITR for data protection

**Performance Tips:**

- Use Query instead of Scan
- Create indexes for access patterns
- Use eventually consistent reads when possible
- Batch operations when possible
- Monitor and adjust capacity
- Use connection pooling
- Implement proper retry logic

**Cost Optimization:**

- Eventually consistent reads (50% savings)
- KEYS_ONLY GSI projection
- TTL for temporary data
- Batch operations
- On-demand for unpredictable traffic
- Right-size capacity

**Next Steps:**

- **[Real-World Examples](./10-real-world-examples.md)** - Complete applications
- Review and optimize your DynamoDB usage
- Set up monitoring and alerts

---

## Exercises

1. **Capacity Planning**: Calculate capacity for your use case
2. **Error Handling**: Implement comprehensive error handling
3. **Monitoring**: Set up CloudWatch alarms
4. **Cost Analysis**: Calculate and optimize costs
5. **Security**: Review and improve IAM policies


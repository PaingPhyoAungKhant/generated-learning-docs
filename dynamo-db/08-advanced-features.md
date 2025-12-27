# DynamoDB: Advanced Features

## Table of Contents
- [DynamoDB Streams](#dynamodb-streams)
- [Transactions](#transactions)
- [Time To Live (TTL)](#time-to-live-ttl)
- [Conditional Writes](#conditional-writes)
- [Atomic Counters](#atomic-counters)
- [Point-in-Time Recovery](#point-in-time-recovery)
- [On-Demand vs Provisioned Capacity](#on-demand-vs-provisioned-capacity)
- [Auto Scaling](#auto-scaling)
- [Summary](#summary)

---

## DynamoDB Streams

DynamoDB Streams capture changes to items in a table and can trigger Lambda functions or other applications.

### Enabling Streams

```go
// Enable stream when creating table
func createTableWithStream(client *dynamodb.Client) error {
    _, err := client.CreateTable(context.TODO(), &dynamodb.CreateTableInput{
        TableName: aws.String("Users"),
        // ... other table configuration
        StreamSpecification: &types.StreamSpecification{
            StreamEnabled:  aws.Bool(true),
            StreamViewType: types.StreamViewTypeNewAndOldImages, // NEW_IMAGE, OLD_IMAGE, NEW_AND_OLD_IMAGES, KEYS_ONLY
        },
    })
    return err
}
```

### Processing Stream Records

```go
// Example: Process stream records (typically in Lambda)
func processStreamRecords(records []types.Record) error {
    for _, record := range records {
        // Check event type
        switch record.EventName {
        case types.OperationTypeInsert:
            handleInsert(record)
        case types.OperationTypeModify:
            handleModify(record)
        case types.OperationTypeRemove:
            handleRemove(record)
        }
    }
    return nil
}

func handleInsert(record types.Record) {
    // New item inserted
    newImage := record.Dynamodb.NewImage
    // Process new item
}

func handleModify(record types.Record) {
    // Item modified
    oldImage := record.Dynamodb.OldImage
    newImage := record.Dynamodb.NewImage
    // Compare old and new
}
```

---

## Transactions

Transactions provide ACID guarantees for multiple operations across one or more tables.

### TransactWriteItems

```go
// Write multiple items atomically
func transactWrite(client *dynamodb.Client, userID string, order Order) error {
    userItem, _ := attributevalue.MarshalMap(User{UserID: userID, OrderCount: 1})
    orderItem, _ := attributevalue.MarshalMap(order)
    
    _, err := client.TransactWriteItems(context.TODO(), &dynamodb.TransactWriteItemsInput{
        TransactItems: []types.TransactWriteItem{
            {
                Put: &types.Put{
                    TableName: aws.String("Users"),
                    Item:       userItem,
                },
            },
            {
                Put: &types.Put{
                    TableName: aws.String("Orders"),
                    Item:       orderItem,
                },
            },
        },
    })
    
    return err
}
```

### TransactGetItems

```go
// Read multiple items atomically
func transactGet(client *dynamodb.Client, userID, orderID string) (*User, *Order, error) {
    result, err := client.TransactGetItems(context.TODO(), &dynamodb.TransactGetItemsInput{
        TransactItems: []types.TransactGetItem{
            {
                Get: &types.Get{
                    TableName: aws.String("Users"),
                    Key: map[string]types.AttributeValue{
                        "user_id": &types.AttributeValueMemberS{Value: userID},
                    },
                },
            },
            {
                Get: &types.Get{
                    TableName: aws.String("Orders"),
                    Key: map[string]types.AttributeValue{
                        "user_id":  &types.AttributeValueMemberS{Value: userID},
                        "order_id": &types.AttributeValueMemberS{Value: orderID},
                    },
                },
            },
        },
    })
    
    if err != nil {
        return nil, nil, err
    }
    
    var user User
    var order Order
    
    attributevalue.UnmarshalMap(result.Responses[0].Item, &user)
    attributevalue.UnmarshalMap(result.Responses[1].Item, &order)
    
    return &user, &order, nil
}
```

---

## Time To Live (TTL)

TTL automatically deletes items after a specified time.

### Enabling TTL

```go
// Enable TTL on table
func enableTTL(client *dynamodb.Client, tableName, ttlAttribute string) error {
    _, err := client.UpdateTimeToLive(context.TODO(), &dynamodb.UpdateTimeToLiveInput{
        TableName: aws.String(tableName),
        TimeToLiveSpecification: &types.TimeToLiveSpecification{
            Enabled:       aws.Bool(true),
            AttributeName: aws.String(ttlAttribute),
        },
    })
    return err
}
```

### Using TTL

```go
// Set TTL attribute (Unix timestamp)
type Session struct {
    SessionID string `dynamodbav:"session_id"`
    UserID    string `dynamodbav:"user_id"`
    TTL       int64  `dynamodbav:"ttl"`  // Unix timestamp
    Data      string `dynamodbav:"data"`
}

func createSession(client *dynamodb.Client, session Session) error {
    // Set TTL to 24 hours from now
    session.TTL = time.Now().Add(24 * time.Hour).Unix()
    
    item, _ := attributevalue.MarshalMap(session)
    _, err := client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName: aws.String("Sessions"),
        Item:       item,
    })
    return err
}
```

---

## Conditional Writes

Conditional writes only succeed if specified conditions are met.

### Conditional PutItem

```go
// Only create if item doesn't exist
func createUserIfNotExists(client *dynamodb.Client, user User) error {
    item, _ := attributevalue.MarshalMap(user)
    
    _, err := client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName:           aws.String("Users"),
        Item:                item,
        ConditionExpression: aws.String("attribute_not_exists(user_id)"),
    })
    
    if err != nil {
        var condCheckErr *types.ConditionalCheckFailedException
        if errors.As(err, &condCheckErr) {
            return fmt.Errorf("user already exists")
        }
        return err
    }
    
    return nil
}
```

### Conditional UpdateItem

```go
// Only update if version matches (optimistic locking)
func updateUserWithVersion(client *dynamodb.Client, userID string, newData map[string]interface{}, expectedVersion int) error {
    _, err := client.UpdateItem(context.TODO(), &dynamodb.UpdateItemInput{
        TableName: aws.String("Users"),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: userID},
        },
        UpdateExpression:    aws.String("SET #data = :data, version = version + :inc"),
        ConditionExpression: aws.String("version = :expected_version"),
        ExpressionAttributeNames: map[string]string{
            "#data": "data",
        },
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":data":            &types.AttributeValueMemberM{Value: convertToAttributeValue(newData)},
            ":expected_version": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", expectedVersion)},
            ":inc":             &types.AttributeValueMemberN{Value: "1"},
        },
    })
    
    return err
}
```

---

## Atomic Counters

Use UpdateItem with ADD operation for atomic counters.

```go
// Increment counter atomically
func incrementCounter(client *dynamodb.Client, counterID string) error {
    _, err := client.UpdateItem(context.TODO(), &dynamodb.UpdateItemInput{
        TableName: aws.String("Counters"),
        Key: map[string]types.AttributeValue{
            "counter_id": &types.AttributeValueMemberS{Value: counterID},
        },
        UpdateExpression: aws.String("ADD #count :inc"),
        ExpressionAttributeNames: map[string]string{
            "#count": "count",
        },
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":inc": &types.AttributeValueMemberN{Value: "1"},
        },
    })
    return err
}

// Decrement counter
func decrementCounter(client *dynamodb.Client, counterID string) error {
    _, err := client.UpdateItem(context.TODO(), &dynamodb.UpdateItemInput{
        TableName: aws.String("Counters"),
        Key: map[string]types.AttributeValue{
            "counter_id": &types.AttributeValueMemberS{Value: counterID},
        },
        UpdateExpression: aws.String("ADD #count :dec"),
        ExpressionAttributeNames: map[string]string{
            "#count": "count",
        },
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":dec": &types.AttributeValueMemberN{Value: "-1"},
        },
    })
    return err
}
```

---

## Point-in-Time Recovery

Point-in-Time Recovery (PITR) enables continuous backups.

### Enabling PITR

```go
// Enable PITR when creating table
func createTableWithPITR(client *dynamodb.Client) error {
    _, err := client.CreateTable(context.TODO(), &dynamodb.CreateTableInput{
        TableName: aws.String("Users"),
        // ... other configuration
    })
    
    if err != nil {
        return err
    }
    
    // Enable PITR
    _, err = client.UpdateContinuousBackups(context.TODO(), &dynamodb.UpdateContinuousBackupsInput{
        TableName: aws.String("Users"),
        PointInTimeRecoverySpecification: &types.PointInTimeRecoverySpecification{
            PointInTimeRecoveryEnabled: aws.Bool(true),
        },
    })
    
    return err
}
```

### Restore from Backup

```go
// Restore table to point in time
func restoreTable(client *dynamodb.Client, tableName string, restoreTime time.Time) error {
    _, err := client.RestoreTableFromBackup(context.TODO(), &dynamodb.RestoreTableFromBackupInput{
        TargetTableName: aws.String(tableName + "-restored"),
        BackupArn:       aws.String("arn:aws:dynamodb:..."), // Or use restore date
        RestoreDateTime: aws.Time(restoreTime),
    })
    return err
}
```

---

## On-Demand vs Provisioned Capacity

### On-Demand Capacity

```go
// Pay per request, no capacity planning
func createOnDemandTable(client *dynamodb.Client) error {
    _, err := client.CreateTable(context.TODO(), &dynamodb.CreateTableInput{
        TableName:  aws.String("Users"),
        BillingMode: types.BillingModePayPerRequest,
        // No ProvisionedThroughput needed
    })
    return err
}
```

### Provisioned Capacity

```go
// Set read/write capacity units
func createProvisionedTable(client *dynamodb.Client) error {
    _, err := client.CreateTable(context.TODO(), &dynamodb.CreateTableInput{
        TableName:  aws.String("Users"),
        BillingMode: types.BillingModeProvisioned,
        ProvisionedThroughput: &types.ProvisionedThroughput{
            ReadCapacityUnits:  aws.Int64(5),
            WriteCapacityUnits: aws.Int64(5),
        },
    })
    return err
}
```

### Choosing Capacity Mode

```go
// On-Demand: Good for
// - Unpredictable traffic
// - New applications
// - Pay per request

// Provisioned: Good for
// - Predictable, steady traffic
// - Cost optimization
// - Known capacity requirements
```

---

## Auto Scaling

Auto Scaling automatically adjusts capacity based on traffic.

### Enabling Auto Scaling

```go
// Enable auto scaling (typically via Application Auto Scaling API)
// This is usually done via AWS Console or CloudFormation
// But can be done programmatically:

func enableAutoScaling(tableName string) {
    // Use Application Auto Scaling API
    // Set min/max capacity and target utilization
    // DynamoDB will scale automatically
}
```

### Auto Scaling Configuration

```go
// Auto scaling settings:
// - Minimum capacity: 5 RCU/WCU
// - Maximum capacity: 100 RCU/WCU
// - Target utilization: 70%
//
// DynamoDB will scale up/down automatically
// based on actual usage
```

---

## Summary

**Key Takeaways:**

1. ✅ **Streams**: Capture changes, trigger Lambda functions
2. ✅ **Transactions**: ACID guarantees for multiple operations
3. ✅ **TTL**: Automatically delete expired items
4. ✅ **Conditional Writes**: Ensure conditions before write
5. ✅ **Atomic Counters**: Thread-safe counter operations
6. ✅ **PITR**: Continuous backups, restore to any point
7. ✅ **On-Demand**: Pay per request, no capacity planning
8. ✅ **Provisioned**: Set capacity, use auto-scaling

**When to Use:**

- **Streams**: Real-time processing, event-driven architecture
- **Transactions**: Multi-item updates, consistency requirements
- **TTL**: Temporary data, session management
- **Conditional Writes**: Optimistic locking, prevent overwrites
- **Atomic Counters**: Vote counting, like counters
- **PITR**: Critical data, compliance requirements
- **On-Demand**: Unpredictable traffic
- **Provisioned**: Predictable traffic, cost optimization

**Next Steps:**

- **[Best Practices](./09-best-practices-and-performance.md)** - Optimization and monitoring
- **[Real-World Examples](./10-real-world-examples.md)** - Complete applications

---

## Exercises

1. **Streams**: Set up DynamoDB Streams and process records
2. **Transactions**: Implement multi-item transactions
3. **TTL**: Create items with TTL and observe deletion
4. **Conditional Writes**: Implement optimistic locking
5. **Capacity**: Compare on-demand vs provisioned costs


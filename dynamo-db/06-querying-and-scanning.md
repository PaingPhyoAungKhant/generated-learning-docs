# DynamoDB: Querying and Scanning

## Table of Contents
- [Query Operation](#query-operation)
- [Scan Operation](#scan-operation)
- [Query vs Scan Comparison](#query-vs-scan-comparison)
- [Query Conditions](#query-conditions)
- [Filter Expressions](#filter-expressions)
- [Pagination](#pagination)
- [Batch Operations](#batch-operations)
- [Performance Considerations](#performance-considerations)
- [Examples](#examples)
- [Summary](#summary)

---

## Query Operation

The **Query** operation finds items using the primary key or an index. Query is efficient because it uses indexes and only reads the items that match your query criteria.

### Key Characteristics

- **Efficient**: Uses indexes, only reads matching items
- **Requires partition key**: Must specify partition key
- **Optional sort key**: Can specify sort key conditions
- **Fast**: Typically < 10ms for small result sets
- **Cost-effective**: Only pays for items read

### Basic Query

```go
// Query by partition key
func queryByPartitionKey(client *dynamodb.Client, userID string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        KeyConditionExpression: aws.String("user_id = :user_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    
    if err != nil {
        return nil, err
    }
    
    var orders []Order
    for _, item := range result.Items {
        var order Order
        if err := attributevalue.UnmarshalMap(item, &order); err != nil {
            return nil, err
        }
        orders = append(orders, order)
    }
    
    return orders, nil
}
```

### Query with Sort Key

```go
// Query with sort key condition
func queryByDateRange(client *dynamodb.Client, userID, startDate, endDate string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        KeyConditionExpression: aws.String("user_id = :user_id AND order_date BETWEEN :start AND :end"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
            ":start":   &types.AttributeValueMemberS{Value: startDate},
            ":end":     &types.AttributeValueMemberS{Value: endDate},
        },
    })
    
    // ...
}
```

---

## Scan Operation

The **Scan** operation examines every item in the table. Scan is less efficient than Query because it reads the entire table, but it's useful when you need to examine all items.

### Key Characteristics

- **Reads entire table**: Examines every item
- **Less efficient**: Slower and more expensive than Query
- **No partition key required**: Can scan without specifying keys
- **Use sparingly**: Only when Query cannot meet your needs

### Basic Scan

```go
// Scan entire table
func scanTable(client *dynamodb.Client) ([]User, error) {
    result, err := client.Scan(context.TODO(), &dynamodb.ScanInput{
        TableName: aws.String("Users"),
    })
    
    if err != nil {
        return nil, err
    }
    
    var users []User
    for _, item := range result.Items {
        var user User
        if err := attributevalue.UnmarshalMap(item, &user); err != nil {
            return nil, err
        }
        users = append(users, user)
    }
    
    return users, nil
}
```

### Scan with Filter

```go
// Scan with filter expression
func scanWithFilter(client *dynamodb.Client, minAge int) ([]User, error) {
    result, err := client.Scan(context.TODO(), &dynamodb.ScanInput{
        TableName:        aws.String("Users"),
        FilterExpression: aws.String("age >= :min_age"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":min_age": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", minAge)},
        },
    })
    
    // Note: Filter is applied AFTER reading items
    // You still pay for all items read, even if filtered out
    // ...
}
```

---

## Query vs Scan Comparison

### Performance Comparison

| Aspect | Query | Scan |
|--------|-------|------|
| **Efficiency** | High (uses indexes) | Low (reads all items) |
| **Speed** | Fast (< 10ms typically) | Slower (depends on table size) |
| **Cost** | Low (only reads matching items) | High (reads all items) |
| **Partition Key** | Required | Not required |
| **Use Case** | Known partition key | Need to examine all items |

### When to Use Query

```go
// ✅ Good: Use Query when you know partition key
func getUserOrders(client *dynamodb.Client, userID string) ([]Order, error) {
    // Know user_id → Use Query
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        KeyConditionExpression: aws.String("user_id = :user_id"),
        // ...
    })
    // ...
}
```

### When to Use Scan

```go
// ⚠️ Use Scan only when necessary
// Example: Need to find all users with specific attribute
// and don't have GSI on that attribute

func findUsersByCity(client *dynamodb.Client, city string) ([]User, error) {
    // No GSI on city → Must use Scan
    result, err := client.Scan(context.TODO(), &dynamodb.ScanInput{
        TableName:        aws.String("Users"),
        FilterExpression: aws.String("city = :city"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":city": &types.AttributeValueMemberS{Value: city},
        },
    })
    // ...
}

// ✅ Better: Create GSI on city, then use Query
```

---

## Query Conditions

### Equality Condition

```go
// Exact match on partition key
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Orders"),
    KeyConditionExpression: aws.String("user_id = :user_id"),
    ExpressionAttributeValues: map[string]types.AttributeValue{
        ":user_id": &types.AttributeValueMemberS{Value: userID},
    },
})
```

### Begins With

```go
// Sort key begins with prefix
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Messages"),
    KeyConditionExpression: aws.String("chat_id = :chat_id AND begins_with(message_id, :prefix)"),
    ExpressionAttributeValues: map[string]types.AttributeValue{
        ":chat_id": &types.AttributeValueMemberS{Value: chatID},
        ":prefix":  &types.AttributeValueMemberS{Value: "msg-2024"},
    },
})
```

### Between

```go
// Sort key between two values
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Orders"),
    KeyConditionExpression: aws.String("user_id = :user_id AND order_date BETWEEN :start AND :end"),
    ExpressionAttributeValues: map[string]types.AttributeValue{
        ":user_id": &types.AttributeValueMemberS{Value: userID},
        ":start":   &types.AttributeValueMemberS{Value: startDate},
        ":end":     &types.AttributeValueMemberS{Value: endDate},
    },
})
```

### Comparison Operators

```go
// Sort key comparison operators
// =, <, <=, >, >=, BETWEEN, begins_with

result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Orders"),
    KeyConditionExpression: aws.String("user_id = :user_id AND order_date >= :since"),
    ExpressionAttributeValues: map[string]types.AttributeValue{
        ":user_id": &types.AttributeValueMemberS{Value: userID},
        ":since":   &types.AttributeValueMemberS{Value: sinceDate},
    },
})
```

---

## Filter Expressions

Filter expressions are applied AFTER items are read, so you still pay for filtered items.

### Filter on Non-Key Attributes

```go
// Filter by status (non-key attribute)
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Orders"),
    KeyConditionExpression: aws.String("user_id = :user_id"),
    FilterExpression:       aws.String("status = :status"),
    ExpressionAttributeValues: map[string]types.AttributeValue{
        ":user_id": &types.AttributeValueMemberS{Value: userID},
        ":status":  &types.AttributeValueMemberS{Value: "pending"},
    },
})
```

### Complex Filters

```go
// Multiple conditions
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Orders"),
    KeyConditionExpression: aws.String("user_id = :user_id"),
    FilterExpression:       aws.String("status = :status AND total > :min_total"),
    ExpressionAttributeValues: map[string]types.AttributeValue{
        ":user_id":   &types.AttributeValueMemberS{Value: userID},
        ":status":    &types.AttributeValueMemberS{Value: "pending"},
        ":min_total": &types.AttributeValueMemberN{Value: "100"},
    },
})
```

### Filter Functions

```go
// Using functions in filter
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Users"),
    KeyConditionExpression: aws.String("user_id = :user_id"),
    FilterExpression:       aws.String("contains(tags, :tag)"),
    ExpressionAttributeValues: map[string]types.AttributeValue{
        ":user_id": &types.AttributeValueMemberS{Value: userID},
        ":tag":     &types.AttributeValueMemberS{Value: "premium"},
    },
})
```

---

## Pagination

DynamoDB limits result size to 1 MB. Use pagination to retrieve larger result sets.

### Basic Pagination

```go
func queryWithPagination(client *dynamodb.Client, userID string) ([]Order, error) {
    var allOrders []Order
    var lastEvaluatedKey map[string]types.AttributeValue
    
    for {
        input := &dynamodb.QueryInput{
            TableName:              aws.String("Orders"),
            KeyConditionExpression: aws.String("user_id = :user_id"),
            ExpressionAttributeValues: map[string]types.AttributeValue{
                ":user_id": &types.AttributeValueMemberS{Value: userID},
            },
        }
        
        // Use last evaluated key for pagination
        if lastEvaluatedKey != nil {
            input.ExclusiveStartKey = lastEvaluatedKey
        }
        
        result, err := client.Query(context.TODO(), input)
        if err != nil {
            return nil, err
        }
        
        // Process items
        for _, item := range result.Items {
            var order Order
            if err := attributevalue.UnmarshalMap(item, &order); err != nil {
                return nil, err
            }
            allOrders = append(allOrders, order)
        }
        
        // Check if more items
        if result.LastEvaluatedKey == nil {
            break // No more items
        }
        
        lastEvaluatedKey = result.LastEvaluatedKey
    }
    
    return allOrders, nil
}
```

### Limit Results

```go
// Limit number of items per page
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Orders"),
    KeyConditionExpression: aws.String("user_id = :user_id"),
    ExpressionAttributeValues: map[string]types.AttributeValue{
        ":user_id": &types.AttributeValueMemberS{Value: userID},
    },
    Limit: aws.Int32(10),  // Max 10 items per page
})
```

---

## Batch Operations

### BatchGetItem

```go
// Get multiple items from one or more tables
func batchGetItems(client *dynamodb.Client, userIDs []string) ([]User, error) {
    // Prepare keys
    keys := make([]map[string]types.AttributeValue, len(userIDs))
    for i, userID := range userIDs {
        keys[i] = map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: userID},
        }
    }
    
    result, err := client.BatchGetItem(context.TODO(), &dynamodb.BatchGetItemInput{
        RequestItems: map[string]types.KeysAndAttributes{
            "Users": {
                Keys: keys,
            },
        },
    })
    
    if err != nil {
        return nil, err
    }
    
    var users []User
    for _, item := range result.Responses["Users"] {
        var user User
        if err := attributevalue.UnmarshalMap(item, &user); err != nil {
            return nil, err
        }
        users = append(users, user)
    }
    
    return users, nil
}
```

### BatchWriteItem

```go
// Write multiple items (PutItem or DeleteItem)
func batchWriteItems(client *dynamodb.Client, users []User) error {
    var writeRequests []types.WriteRequest
    
    for _, user := range users {
        item, err := attributevalue.MarshalMap(user)
        if err != nil {
            return err
        }
        
        writeRequests = append(writeRequests, types.WriteRequest{
            PutRequest: &types.PutRequest{
                Item: item,
            },
        })
    }
    
    // BatchWriteItem has 25 item limit per request
    // Split into chunks if needed
    chunkSize := 25
    for i := 0; i < len(writeRequests); i += chunkSize {
        end := i + chunkSize
        if end > len(writeRequests) {
            end = len(writeRequests)
        }
        
        _, err := client.BatchWriteItem(context.TODO(), &dynamodb.BatchWriteItemInput{
            RequestItems: map[string][]types.WriteRequest{
                "Users": writeRequests[i:end],
            },
        })
        
        if err != nil {
            return err
        }
    }
    
    return nil
}
```

---

## Performance Considerations

### Query Performance

```go
// ✅ Good: Query is efficient
// - Uses indexes
// - Only reads matching items
// - Fast and cost-effective

// Performance tips:
// 1. Use Query instead of Scan when possible
// 2. Use indexes for alternative access patterns
// 3. Limit result size with Limit parameter
// 4. Use pagination for large result sets
```

### Scan Performance

```go
// ⚠️ Scan is less efficient
// - Reads entire table
// - Slower and more expensive
// - Use sparingly

// Performance tips:
// 1. Use FilterExpression to reduce result size
// 2. Use Limit to reduce items read
// 3. Use parallel scans for large tables
// 4. Consider creating GSI instead
```

### Parallel Scans

```go
// For very large tables, use parallel scans
func parallelScan(client *dynamodb.Client, segments int) ([]User, error) {
    var allUsers []User
    var wg sync.WaitGroup
    var mu sync.Mutex
    
    for i := 0; i < segments; i++ {
        wg.Add(1)
        go func(segment int) {
            defer wg.Done()
            
            result, err := client.Scan(context.TODO(), &dynamodb.ScanInput{
                TableName:     aws.String("Users"),
                Segment:      aws.Int32(int32(segment)),
                TotalSegments: aws.Int32(int32(segments)),
            })
            
            if err != nil {
                return
            }
            
            mu.Lock()
            for _, item := range result.Items {
                var user User
                if err := attributevalue.UnmarshalMap(item, &user); err == nil {
                    allUsers = append(allUsers, user)
                }
            }
            mu.Unlock()
        }(i)
    }
    
    wg.Wait()
    return allUsers, nil
}
```

---

## Examples

### Complete Query Example

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type Order struct {
    UserID    string  `dynamodbav:"user_id"`
    OrderID   string  `dynamodbav:"order_id"`
    OrderDate string  `dynamodbav:"order_date"`
    Status    string  `dynamodbav:"status"`
    Total     float64 `dynamodbav:"total"`
}

func main() {
    cfg, err := config.LoadDefaultConfig(context.TODO())
    if err != nil {
        log.Fatalf("unable to load SDK config, %v", err)
    }

    client := dynamodb.NewFromConfig(cfg)

    // Query orders for user with filters
    userID := "user-123"
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        KeyConditionExpression: aws.String("user_id = :user_id AND order_date >= :since"),
        FilterExpression:       aws.String("status = :status"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
            ":since":   &types.AttributeValueMemberS{Value: "2024-01-01"},
            ":status": &types.AttributeValueMemberS{Value: "pending"},
        },
        Limit: aws.Int32(10),
    })
    
    if err != nil {
        log.Fatalf("failed to query, %v", err)
    }

    var orders []Order
    for _, item := range result.Items {
        var order Order
        if err := attributevalue.UnmarshalMap(item, &order); err != nil {
            log.Fatalf("failed to unmarshal, %v", err)
        }
        orders = append(orders, order)
    }

    fmt.Printf("Found %d orders\n", len(orders))
    for _, order := range orders {
        fmt.Printf("  %s: $%.2f - %s\n", order.OrderDate, order.Total, order.Status)
    }
}
```

---

## Summary

**Key Takeaways:**

1. ✅ **Query** is efficient, uses indexes, requires partition key
2. ✅ **Scan** reads entire table, use sparingly
3. ✅ **Filter expressions** applied after read, still pay for filtered items
4. ✅ **Pagination** required for results > 1 MB
5. ✅ **Batch operations** for multiple items (25 item limit)
6. ✅ **Query conditions**: =, <, <=, >, >=, BETWEEN, begins_with
7. ✅ Always prefer Query over Scan when possible

**Performance Tips:**
- Use Query instead of Scan
- Create indexes for access patterns
- Use Limit to reduce result size
- Use pagination for large results
- Consider parallel scans for very large tables

**Next Steps:**

- **[Data Modeling](./07-data-modeling-and-access-patterns.md)** - Design for efficient queries
- **[Best Practices](./09-best-practices-and-performance.md)** - Optimization strategies
- **[Advanced Features](./08-advanced-features.md)** - Transactions and streams

---

## Common Pitfalls

### Pitfall 1: Using Scan Instead of Query

```go
// ❌ Bad: Scanning to find user orders
result, err := client.Scan(context.TODO(), &dynamodb.ScanInput{
    TableName:        aws.String("Orders"),
    FilterExpression: aws.String("user_id = :user_id"),
    // ...
})

// ✅ Good: Use Query with partition key
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Orders"),
    KeyConditionExpression: aws.String("user_id = :user_id"),
    // ...
})
```

### Pitfall 2: Not Understanding Filter Costs

```go
// ❌ Bad: Assuming filter reduces cost
// Filter is applied AFTER reading items
// You still pay for all items read

// ✅ Good: Use Query with key conditions when possible
// Key conditions are applied before reading (more efficient)
```

---

## Exercises

1. **Query Practice**: Write queries with different conditions
2. **Pagination**: Implement pagination for large result sets
3. **Batch Operations**: Use BatchGetItem and BatchWriteItem
4. **Performance**: Compare Query vs Scan performance
5. **Filter Expressions**: Practice complex filter expressions


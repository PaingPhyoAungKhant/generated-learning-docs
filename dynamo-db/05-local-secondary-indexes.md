# DynamoDB: Local Secondary Indexes (LSI)

## Table of Contents
- [What are Local Secondary Indexes?](#what-are-local-secondary-indexes)
- [LSI vs GSI Differences](#lsi-vs-gsi-differences)
- [LSI Requirements](#lsi-requirements)
- [Querying LSIs](#querying-lsis)
- [LSI Limitations](#lsi-limitations)
- [Use Cases](#use-cases)
- [Examples](#examples)
- [Summary](#summary)

---

## What are Local Secondary Indexes?

A **Local Secondary Index (LSI)** is an index that has the same partition key as the base table but a different sort key. LSIs enable alternative sort orders for items within the same partition.

### Key Characteristics

- **Same partition key**: Must use the same partition key as base table
- **Different sort key**: Can use different sort key
- **Local scope**: Only spans items within the same partition
- **Shared capacity**: Uses base table's read/write capacity
- **Strongly consistent**: Supports strongly consistent reads
- **Created at table creation**: Must be created when table is created

### Why Use LSIs?

```go
// Base table: Orders
// Primary Key: user_id (partition) + order_id (sort)
// 
// Problem: Want to query orders sorted by date instead of order_id

type Order struct {
    UserID    string `dynamodbav:"user_id"`    // Partition key
    OrderID   string `dynamodbav:"order_id"`   // Sort key (base table)
    OrderDate string `dynamodbav:"order_date"`  // Want to sort by this
    Total     float64 `dynamodbav:"total"`
}

// ✅ Solution: Create LSI with order_date as sort key
// LSI: OrderDateIndex
// Partition Key: user_id (same as base table)
// Sort Key: order_date (different from base table)
```

---

## LSI vs GSI Differences

### Comparison Table

| Aspect | LSI | GSI |
|--------|-----|-----|
| **Partition Key** | Same as base table | Can be different |
| **Sort Key** | Different from base table | Can be different |
| **Scope** | Local (same partition) | Global (all partitions) |
| **Capacity** | Shares base table capacity | Separate capacity units |
| **Consistency** | Strongly consistent | Eventually consistent (default) |
| **Creation** | At table creation only | Can create anytime |
| **Limit** | 5 per table | 20 per table |
| **Cost** | No additional write cost | Additional write cost |

### Visual Comparison

```
Base Table: Orders
Partition Key: user_id
Sort Key: order_id

┌─────────────────────────────────────────┐
│  Partition: user-001                     │
│  ┌─────────────┬─────────────┐          │
│  │ order_id    │ order_date  │          │
│  ├─────────────┼─────────────┤          │
│  │ order-001   │ 2024-01-01  │          │
│  │ order-002   │ 2024-01-03  │          │
│  │ order-003   │ 2024-01-02  │          │
│  └─────────────┴─────────────┘          │
└─────────────────────────────────────────┘

LSI: OrderDateIndex
Partition Key: user_id (same)
Sort Key: order_date (different)

┌─────────────────────────────────────────┐
│  Partition: user-001                    │
│  ┌─────────────┬─────────────┐          │
│  │ order_date  │ order_id    │          │
│  ├─────────────┼─────────────┤          │
│  │ 2024-01-01  │ order-001   │          │
│  │ 2024-01-02  │ order-003   │          │
│  │ 2024-01-03  │ order-002   │          │
│  └─────────────┴─────────────┘          │
│  (Sorted by date instead of order_id)   │
└─────────────────────────────────────────┘
```

---

## LSI Requirements

### 1. Same Partition Key

LSI must use the same partition key as the base table.

```go
// ✅ Valid: Same partition key
// Base table: user_id (partition), order_id (sort)
// LSI: user_id (partition), order_date (sort)

// ❌ Invalid: Different partition key
// Base table: user_id (partition), order_id (sort)
// LSI: order_id (partition), order_date (sort)  // Wrong! Use GSI instead
```

### 2. Different Sort Key

LSI must have a different sort key than the base table.

```go
// ✅ Valid: Different sort key
// Base table: user_id (partition), order_id (sort)
// LSI: user_id (partition), order_date (sort)

// ❌ Invalid: Same sort key
// Base table: user_id (partition), order_id (sort)
// LSI: user_id (partition), order_id (sort)  // Same as base table!
```

### 3. Created at Table Creation

LSIs must be created when the table is created. You cannot add LSIs to an existing table.

```go
// ✅ Good: Create LSI when creating table
func createTableWithLSI(client *dynamodb.Client) error {
    _, err := client.CreateTable(context.TODO(), &dynamodb.CreateTableInput{
        TableName: aws.String("Orders"),
        KeySchema: []types.KeySchemaElement{
            {AttributeName: aws.String("user_id"), KeyType: types.KeyTypeHash},
            {AttributeName: aws.String("order_id"), KeyType: types.KeyTypeRange},
        },
        AttributeDefinitions: []types.AttributeDefinition{
            {AttributeName: aws.String("user_id"), AttributeType: types.ScalarAttributeTypeS},
            {AttributeName: aws.String("order_id"), AttributeType: types.ScalarAttributeTypeS},
            {AttributeName: aws.String("order_date"), AttributeType: types.ScalarAttributeTypeS},
        },
        LocalSecondaryIndexes: []types.LocalSecondaryIndex{
            {
                IndexName: aws.String("OrderDateIndex"),
                KeySchema: []types.KeySchemaElement{
                    {AttributeName: aws.String("user_id"), KeyType: types.KeyTypeHash},
                    {AttributeName: aws.String("order_date"), KeyType: types.KeyTypeRange},
                },
                Projection: &types.Projection{
                    ProjectionType: types.ProjectionTypeAll,
                },
            },
        },
        BillingMode: types.BillingModePayPerRequest,
    })
    return err
}

// ❌ Bad: Cannot add LSI to existing table
// Must recreate table or use GSI instead
```

### 4. Composite Primary Key Required

Base table must have a composite primary key (partition key + sort key) to use LSI.

```go
// ✅ Valid: Base table has composite key
// Primary Key: user_id (partition) + order_id (sort)
// LSI: user_id (partition) + order_date (sort)

// ❌ Invalid: Base table has simple key
// Primary Key: user_id (partition only)
// Cannot create LSI - need sort key in base table first
```

---

## Querying LSIs

### Basic LSI Query

```go
// Query LSI by partition key
func getOrdersByUserSortedByDate(client *dynamodb.Client, userID string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        IndexName:               aws.String("OrderDateIndex"),  // Use LSI
        KeyConditionExpression: aws.String("user_id = :user_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
        },
        ScanIndexForward: aws.Bool(false),  // Sort descending (newest first)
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

### LSI Query with Sort Key Condition

```go
// Query LSI with sort key range
func getRecentOrders(client *dynamodb.Client, userID string, sinceDate string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        IndexName:               aws.String("OrderDateIndex"),
        KeyConditionExpression: aws.String("user_id = :user_id AND order_date >= :since"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
            ":since":   &types.AttributeValueMemberS{Value: sinceDate},
        },
    })
    
    // ...
}
```

### LSI Query with Strong Consistency

```go
// LSI supports strongly consistent reads
func getOrdersConsistent(client *dynamodb.Client, userID string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        IndexName:               aws.String("OrderDateIndex"),
        KeyConditionExpression: aws.String("user_id = :user_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
        },
        ConsistentRead: aws.Bool(true),  // Strongly consistent (LSI supports this)
    })
    
    // ...
}
```

---

## LSI Limitations

### 1. Must Be Created at Table Creation

```go
// ❌ Cannot add LSI to existing table
// Must either:
// 1. Recreate table (lose data - need backup/restore)
// 2. Use GSI instead (can add anytime)

// ✅ Plan LSIs before creating table
// Design access patterns upfront
```

### 2. Limited to 5 LSIs Per Table

```go
// Maximum 5 LSIs per table
// If you need more alternative sort orders:
// - Use GSIs (limit 20)
// - Redesign table structure
```

### 3. Same Partition Key Constraint

```go
// LSI can only query within same partition
// Cannot query across partitions like GSI

// Example:
// Base table: user_id (partition), order_id (sort)
// LSI: user_id (partition), order_date (sort)
// 
// ✅ Can query: All orders for user-001
// ❌ Cannot query: All orders across all users
```

### 4. Item Size Limit

```go
// Items in LSI count toward base table's 400KB limit
// If base table item is 300KB and LSI projects 200KB:
// Total: 500KB → Exceeds limit!

// ✅ Solution: Use KEYS_ONLY or INCLUDE projection
// Reduce projected attributes
```

---

## Use Cases

### Use Case 1: Alternative Sort Order

```go
// Base table: Orders sorted by order_id
// Need: Orders sorted by date

type Order struct {
    UserID    string  `dynamodbav:"user_id"`
    OrderID   string  `dynamodbav:"order_id"`   // Base table sort key
    OrderDate string  `dynamodbav:"order_date"`  // LSI sort key
    Total     float64 `dynamodbav:"total"`
}

// LSI: OrderDateIndex
// Query orders sorted by date
func getOrdersByDate(client *dynamodb.Client, userID string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        IndexName:               aws.String("OrderDateIndex"),
        KeyConditionExpression: aws.String("user_id = :user_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
        },
        ScanIndexForward: aws.Bool(false),  // Descending (newest first)
    })
    // ...
}
```

### Use Case 2: Range Queries on Different Attribute

```go
// Base table: Messages sorted by message_id
// Need: Messages sorted by timestamp

type Message struct {
    ChatID     string `dynamodbav:"chat_id"`      // Partition key
    MessageID  string `dynamodbav:"message_id"`    // Base table sort key
    Timestamp  string `dynamodbav:"timestamp"`    // LSI sort key
    Content    string `dynamodbav:"content"`
}

// LSI: TimestampIndex
// Query messages in time range
func getMessagesInRange(client *dynamodb.Client, chatID, startTime, endTime string) ([]Message, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Messages"),
        IndexName:               aws.String("TimestampIndex"),
        KeyConditionExpression: aws.String("chat_id = :chat_id AND timestamp BETWEEN :start AND :end"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":chat_id": &types.AttributeValueMemberS{Value: chatID},
            ":start":   &types.AttributeValueMemberS{Value: startTime},
            ":end":     &types.AttributeValueMemberS{Value: endTime},
        },
    })
    // ...
}
```

### Use Case 3: Multiple Sort Orders

```go
// Base table: Products sorted by product_id
// Need: Sort by price and by name

type Product struct {
    CategoryID string  `dynamodbav:"category_id"`  // Partition key
    ProductID  string  `dynamodbav:"product_id"`   // Base table sort key
    Name       string  `dynamodbav:"name"`         // LSI sort key 1
    Price      float64 `dynamodbav:"price"`        // LSI sort key 2
}

// LSI 1: NameIndex (sort by name)
// LSI 2: PriceIndex (sort by price)

// Query products sorted by price
func getProductsByPrice(client *dynamodb.Client, categoryID string) ([]Product, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Products"),
        IndexName:               aws.String("PriceIndex"),
        KeyConditionExpression: aws.String("category_id = :category_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":category_id": &types.AttributeValueMemberS{Value: categoryID},
        },
        ScanIndexForward: aws.Bool(true),  // Ascending (lowest price first)
    })
    // ...
}
```

---

## Examples

### Example 1: Orders Sorted by Date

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

    // Query orders sorted by date (using LSI)
    userID := "user-123"
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        IndexName:               aws.String("OrderDateIndex"),
        KeyConditionExpression: aws.String("user_id = :user_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
        },
        ScanIndexForward: aws.Bool(false),  // Newest first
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
        fmt.Printf("  %s: %s - $%.2f\n", order.OrderDate, order.OrderID, order.Total)
    }
}
```

### Example 2: Messages Sorted by Timestamp

```go
type Message struct {
    ChatID    string `dynamodbav:"chat_id"`
    MessageID string `dynamodbav:"message_id"`
    Timestamp string `dynamodbav:"timestamp"`
    Content   string `dynamodbav:"content"`
    SenderID  string `dynamodbav:"sender_id"`
}

func getRecentMessages(client *dynamodb.Client, chatID string, limit int) ([]Message, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Messages"),
        IndexName:               aws.String("TimestampIndex"),
        KeyConditionExpression: aws.String("chat_id = :chat_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":chat_id": &types.AttributeValueMemberS{Value: chatID},
        },
        ScanIndexForward: aws.Bool(false),  // Newest first
        Limit:            aws.Int32(int32(limit)),
    })
    
    if err != nil {
        return nil, err
    }
    
    var messages []Message
    for _, item := range result.Items {
        var message Message
        if err := attributevalue.UnmarshalMap(item, &message); err != nil {
            return nil, err
        }
        messages = append(messages, message)
    }
    
    return messages, nil
}
```

---

## Summary

**Key Takeaways:**

1. ✅ **LSI** has same partition key, different sort key
2. ✅ **Local scope**: Only spans items in same partition
3. ✅ **Shared capacity**: Uses base table capacity
4. ✅ **Strongly consistent**: Supports consistent reads
5. ✅ **Created at table creation**: Cannot add to existing table
6. ✅ **Maximum 5 LSIs** per table
7. ✅ **No additional write cost**: Unlike GSI

**When to Use LSI:**
- Need alternative sort order for same partition
- Want strongly consistent reads on index
- Want to avoid additional write costs
- Access pattern is within same partition

**When NOT to Use LSI:**
- Need different partition key (use GSI)
- Table already exists (use GSI)
- Need more than 5 alternative sort orders
- Need to query across partitions

**LSI vs GSI Decision:**

| Requirement | Use LSI | Use GSI |
|-------------|---------|---------|
| Different partition key | ❌ | ✅ |
| Different sort key, same partition | ✅ | ✅ |
| Strongly consistent reads | ✅ | ⚠️ (more expensive) |
| Table already exists | ❌ | ✅ |
| No additional write cost | ✅ | ❌ |
| More than 5 indexes needed | ❌ | ✅ |

**Next Steps:**

- **[Global Secondary Indexes](./04-global-secondary-indexes.md)** - Compare with GSI
- **[Querying and Scanning](./06-querying-and-scanning.md)** - Advanced query patterns
- **[Data Modeling](./07-data-modeling-and-access-patterns.md)** - Design patterns

---

## Common Pitfalls

### Pitfall 1: Trying to Add LSI to Existing Table

```go
// ❌ Bad: Cannot add LSI after table creation
// This will fail
_, err := client.UpdateTable(context.TODO(), &dynamodb.UpdateTableInput{
    LocalSecondaryIndexUpdates: []types.LocalSecondaryIndexUpdate{
        // This is not supported!
    },
})

// ✅ Good: Plan LSIs before creating table
// Or use GSI if table already exists
```

### Pitfall 2: Using LSI for Different Partition Key

```go
// ❌ Bad: LSI cannot have different partition key
// Base table: user_id (partition)
// LSI: order_id (partition)  // Wrong! Use GSI

// ✅ Good: LSI uses same partition key
// Base table: user_id (partition), order_id (sort)
// LSI: user_id (partition), order_date (sort)
```

### Pitfall 3: Not Understanding Scope

```go
// ❌ Bad: Expecting LSI to query across partitions
// LSI only queries within same partition

// ✅ Good: Understand LSI is local to partition
// Query user-001's orders → Works
// Query all orders across users → Use GSI or Scan
```

---

## Exercises

1. **Design LSI**: Design LSIs for a messaging application
2. **Create Table**: Create a table with multiple LSIs
3. **Query LSI**: Write functions to query using LSIs
4. **Compare LSI/GSI**: Compare when to use LSI vs GSI
5. **Access Patterns**: Design LSIs based on access patterns


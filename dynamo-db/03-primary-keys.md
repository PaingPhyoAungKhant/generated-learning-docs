# DynamoDB: Primary Keys

## Table of Contents
- [What is a Primary Key?](#what-is-a-primary-key)
- [Partition Key (Hash Key)](#partition-key-hash-key)
- [Sort Key (Range Key)](#sort-key-range-key)
- [Simple Primary Key](#simple-primary-key)
- [Composite Primary Key](#composite-primary-key)
- [Data Distribution](#data-distribution)
- [Hot Partition Problem](#hot-partition-problem)
- [Choosing Effective Keys](#choosing-effective-keys)
- [Examples](#examples)
- [Summary](#summary)

---

## What is a Primary Key?

A **primary key** uniquely identifies each item in a DynamoDB table. It's the only way to directly access an item using `GetItem`. The primary key is immutable - you cannot change it after creating the table.

### Key Characteristics

- **Unique**: Each item must have a unique primary key
- **Immutable**: Cannot be changed after table creation
- **Required**: Every item must have a primary key
- **Used for distribution**: Determines which partition stores the item

### Primary Key Types

DynamoDB supports two types of primary keys:

1. **Simple Primary Key**: Just a partition key
2. **Composite Primary Key**: Partition key + sort key

---

## Partition Key (Hash Key)

The **partition key** (also called hash key) is used to determine which partition (physical storage location) will store the item.

### How Partition Keys Work

```go
// DynamoDB uses hash function on partition key
// Hash function: MD5(partition_key) % number_of_partitions

// Example:
// Partition key: "user-123"
// Hash: MD5("user-123") = 0x3f4a2b...
// Partition: 0x3f4a2b... % 10 = Partition 7
```

### Simple Primary Key Example

```go
type User struct {
    UserID   string `dynamodbav:"user_id"`  // Partition key only
    Email    string `dynamodbav:"email"`
    Username string `dynamodbav:"username"`
}

// Table structure:
// Table: Users
// Primary Key: user_id (Partition Key)
```

### Access Pattern

```go
// GetItem requires full primary key
func getUser(client *dynamodb.Client, userID string) (*User, error) {
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName: aws.String("Users"),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    // ...
}
```

---

## Sort Key (Range Key)

The **sort key** (also called range key) is optional and used together with the partition key to create a composite primary key. Items with the same partition key are stored together and sorted by the sort key.

### Composite Primary Key Example

```go
type Order struct {
    UserID    string `dynamodbav:"user_id"`    // Partition key
    OrderID   string `dynamodbav:"order_id"`   // Sort key
    OrderDate string `dynamodbav:"order_date"`
    Total     float64 `dynamodbav:"total"`
}

// Table structure:
// Table: Orders
// Primary Key: user_id (Partition Key) + order_id (Sort Key)
```

### Benefits of Sort Keys

1. **Multiple items per partition key**: Store multiple items with same partition key
2. **Sorted storage**: Items are sorted by sort key within partition
3. **Efficient queries**: Query all items for a partition key
4. **Range queries**: Query items within sort key range

### Access Patterns with Sort Key

```go
// GetItem: Need both partition key AND sort key
func getOrder(client *dynamodb.Client, userID, orderID string) (*Order, error) {
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName: aws.String("Orders"),
        Key: map[string]types.AttributeValue{
            "user_id":  &types.AttributeValueMemberS{Value: userID},
            "order_id": &types.AttributeValueMemberS{Value: orderID},
        },
    })
    // ...
}

// Query: Can query all orders for a user (partition key only)
func getUserOrders(client *dynamodb.Client, userID string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        KeyConditionExpression: aws.String("user_id = :user_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    // ...
}
```

---

## Simple Primary Key

A **simple primary key** consists of only a partition key. Each item must have a unique partition key value.

### When to Use Simple Primary Key

- ✅ Each item is uniquely identified by a single attribute
- ✅ No need to query multiple items with same identifier
- ✅ Simple access patterns (get by ID)

### Example: User Profiles

```go
type User struct {
    UserID   string `dynamodbav:"user_id"`  // Partition key
    Email    string `dynamodbav:"email"`
    Username string `dynamodbav:"username"`
    Name     string `dynamodbav:"name"`
}

// Table: Users
// Primary Key: user_id
// 
// Items:
// - user_id: "user-001" → Partition 3
// - user_id: "user-002" → Partition 7
// - user_id: "user-003" → Partition 1
```

### Operations with Simple Primary Key

```go
// PutItem
func createUser(client *dynamodb.Client, user User) error {
    item, _ := attributevalue.MarshalMap(user)
    _, err := client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName: aws.String("Users"),
        Item:       item,
    })
    return err
}

// GetItem
func getUser(client *dynamodb.Client, userID string) (*User, error) {
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName: aws.String("Users"),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    // ...
}

// Cannot Query - need sort key for Query operation
// Must use Scan (inefficient) or GetItem (one at a time)
```

---

## Composite Primary Key

A **composite primary key** consists of a partition key and a sort key. This allows multiple items to share the same partition key value, distinguished by different sort key values.

### When to Use Composite Primary Key

- ✅ Need to store multiple items per entity (e.g., multiple orders per user)
- ✅ Want to query items by partition key
- ✅ Need range queries on sort key
- ✅ Related items should be stored together

### Example: User Orders

```go
type Order struct {
    UserID    string  `dynamodbav:"user_id"`    // Partition key
    OrderID   string  `dynamodbav:"order_id"`   // Sort key
    OrderDate string  `dynamodbav:"order_date"`
    Status    string  `dynamodbav:"status"`
    Total     float64 `dynamodbav:"total"`
}

// Table: Orders
// Primary Key: user_id + order_id
//
// Items:
// - user_id: "user-001", order_id: "order-001" → Partition 3
// - user_id: "user-001", order_id: "order-002" → Partition 3 (same partition!)
// - user_id: "user-002", order_id: "order-001" → Partition 7
```

### Operations with Composite Primary Key

```go
// PutItem: Need both keys
func createOrder(client *dynamodb.Client, order Order) error {
    item, _ := attributevalue.MarshalMap(order)
    _, err := client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName: aws.String("Orders"),
        Item:       item,
    })
    return err
}

// GetItem: Need both keys
func getOrder(client *dynamodb.Client, userID, orderID string) (*Order, error) {
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName: aws.String("Orders"),
        Key: map[string]types.AttributeValue{
            "user_id":  &types.AttributeValueMemberS{Value: userID},
            "order_id": &types.AttributeValueMemberS{Value: orderID},
        },
    })
    // ...
}

// Query: Can query by partition key only
func getUserOrders(client *dynamodb.Client, userID string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        KeyConditionExpression: aws.String("user_id = :user_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    // ...
}

// Query with range: Query with sort key conditions
func getRecentOrders(client *dynamodb.Client, userID string, sinceDate string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        KeyConditionExpression: aws.String("user_id = :user_id AND order_id >= :since"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
            ":since":   &types.AttributeValueMemberS{Value: sinceDate},
        },
    })
    // ...
}
```

---

## Data Distribution

### How DynamoDB Distributes Data

DynamoDB uses the partition key to distribute data across multiple partitions (physical storage locations).

```
Partition Key → Hash Function → Partition Number → Physical Storage
```

### Distribution Example

```go
// Items with different partition keys
items := []User{
    {UserID: "user-001", Email: "alice@example.com"},
    {UserID: "user-002", Email: "bob@example.com"},
    {UserID: "user-003", Email: "charlie@example.com"},
}

// DynamoDB distributes:
// - user-001 → Hash → Partition 3
// - user-002 → Hash → Partition 7
// - user-003 → Hash → Partition 1

// Items with same partition key (composite key)
orders := []Order{
    {UserID: "user-001", OrderID: "order-001"},
    {UserID: "user-001", OrderID: "order-002"},
    {UserID: "user-001", OrderID: "order-003"},
}

// All stored in same partition (Partition 3)
// Sorted by order_id (sort key)
```

### Even Distribution

```go
// ✅ Good: Even distribution
// Partition keys: user-001, user-002, user-003, user-004, ...
// → Distributed evenly across partitions

// ❌ Bad: Skewed distribution
// Partition keys: user-001, user-001, user-001, user-001, ...
// → All in same partition (hot partition!)
```

---

## Hot Partition Problem

A **hot partition** occurs when a single partition receives a disproportionate amount of traffic, causing performance issues and throttling.

### Causes of Hot Partitions

1. **Sequential IDs**: `user-001`, `user-002`, `user-003` may hash to same partition
2. **Time-based keys**: All items with same timestamp
3. **Popular items**: One partition key receives most traffic
4. **Poor key design**: Not enough partition key diversity

### Example: Hot Partition

```go
// ❌ Bad: Sequential partition keys
type LogEntry struct {
    Timestamp string `dynamodbav:"timestamp"`  // "2024-01-01T00:00:00Z"
    Message   string `dynamodbav:"message"`
}

// Problem: All items with same timestamp go to same partition
// During peak hour, one partition gets all traffic

// ✅ Good: Add random suffix or use composite key
type LogEntry struct {
    LogID     string `dynamodbav:"log_id"`     // "2024-01-01T00:00:00Z#uuid"
    Timestamp string `dynamodbav:"timestamp"`
    Message   string `dynamodbav:"message"`
}
```

### Solutions

```go
// Solution 1: Add random suffix
func generateLogID(timestamp time.Time) string {
    uuid := generateUUID()
    return fmt.Sprintf("%s#%s", timestamp.Format(time.RFC3339), uuid)
}

// Solution 2: Use composite key with shard
type LogEntry struct {
    DateShard string `dynamodbav:"date_shard"`  // "2024-01-01"
    LogID     string `dynamodbav:"log_id"`       // UUID
    Timestamp string `dynamodbav:"timestamp"`
    Message   string `dynamodbav:"message"`
}

// Solution 3: Add random partition key component
type LogEntry struct {
    Shard     int    `dynamodbav:"shard"`       // Random 0-9
    Timestamp string `dynamodbav:"timestamp"`
    LogID     string `dynamodbav:"log_id"`
    Message   string `dynamodbav:"message"`
}
```

---

## Choosing Effective Keys

### Guidelines for Partition Keys

1. **High Cardinality**: Many unique values
2. **Even Distribution**: Values should distribute evenly
3. **Access Pattern Alignment**: Match your query patterns
4. **Avoid Sequential**: Don't use sequential IDs
5. **Avoid Time-based**: Don't use timestamps alone

### Guidelines for Sort Keys

1. **Support Query Patterns**: Enable range queries you need
2. **Logical Ordering**: Sort in order you'll query
3. **Composite Values**: Can combine multiple attributes
4. **Prefix Patterns**: Use prefixes for filtering

### Good Partition Key Examples

```go
// ✅ Good: UUID (high cardinality, random)
type User struct {
    UserID string `dynamodbav:"user_id"`  // "550e8400-e29b-41d4-a716-446655440000"
}

// ✅ Good: Composite with random component
type Order struct {
    UserID  string `dynamodbav:"user_id"`   // "user-123"
    OrderID string `dynamodbav:"order_id"`  // UUID
}

// ✅ Good: Hashed value
type Session struct {
    SessionHash string `dynamodbav:"session_hash"`  // Hash of session data
}

// ❌ Bad: Sequential
type User struct {
    UserID int `dynamodbav:"user_id"`  // 1, 2, 3, 4...
}

// ❌ Bad: Time-based alone
type Log struct {
    Timestamp string `dynamodbav:"timestamp"`  // All same hour → same partition
}
```

### Good Sort Key Examples

```go
// ✅ Good: Timestamp (for time-ordered queries)
type Order struct {
    UserID    string `dynamodbav:"user_id"`
    OrderDate string `dynamodbav:"order_date"`  // "2024-01-01T00:00:00Z"
}

// ✅ Good: Composite sort key
type Message struct {
    ChatID    string `dynamodbav:"chat_id"`
    Timestamp string `dynamodbav:"timestamp"`  // "2024-01-01T00:00:00Z#msg-001"
    MessageID string `dynamodbav:"message_id"`
}

// ✅ Good: Hierarchical
type File struct {
    UserID   string `dynamodbav:"user_id"`
    FilePath string `dynamodbav:"file_path"`  // "folder1/subfolder/file.txt"
}
```

---

## Examples

### Example 1: User Profiles (Simple Key)

```go
type User struct {
    UserID   string `dynamodbav:"user_id"`  // Partition key
    Email    string `dynamodbav:"email"`
    Username string `dynamodbav:"username"`
    Created  string `dynamodbav:"created"`
}

// Access pattern: Get user by ID
func getUser(client *dynamodb.Client, userID string) (*User, error) {
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName: aws.String("Users"),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    // ...
}
```

### Example 2: User Orders (Composite Key)

```go
type Order struct {
    UserID    string  `dynamodbav:"user_id"`    // Partition key
    OrderID   string  `dynamodbav:"order_id"`   // Sort key
    OrderDate string  `dynamodbav:"order_date"`
    Status    string  `dynamodbav:"status"`
    Total    float64 `dynamodbav:"total"`
}

// Access pattern 1: Get specific order
func getOrder(client *dynamodb.Client, userID, orderID string) (*Order, error) {
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName: aws.String("Orders"),
        Key: map[string]types.AttributeValue{
            "user_id":  &types.AttributeValueMemberS{Value: userID},
            "order_id": &types.AttributeValueMemberS{Value: orderID},
        },
    })
    // ...
}

// Access pattern 2: Get all orders for user
func getUserOrders(client *dynamodb.Client, userID string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        KeyConditionExpression: aws.String("user_id = :user_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    // ...
}

// Access pattern 3: Get recent orders
func getRecentOrders(client *dynamodb.Client, userID string, sinceDate string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        KeyConditionExpression: aws.String("user_id = :user_id AND order_id >= :since"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
            ":since":   &types.AttributeValueMemberS{Value: sinceDate},
        },
    })
    // ...
}
```

### Example 3: Time-Series Data

```go
type Metric struct {
    MetricID  string  `dynamodbav:"metric_id"`  // Partition key: "server-001"
    Timestamp string  `dynamodbav:"timestamp"`  // Sort key: "2024-01-01T00:00:00Z"
    Value     float64 `dynamodbav:"value"`
    Tags      map[string]string `dynamodbav:"tags"`
}

// Access pattern: Get metrics for time range
func getMetrics(client *dynamodb.Client, metricID, startTime, endTime string) ([]Metric, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Metrics"),
        KeyConditionExpression: aws.String("metric_id = :id AND timestamp BETWEEN :start AND :end"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":id":    &types.AttributeValueMemberS{Value: metricID},
            ":start": &types.AttributeValueMemberS{Value: startTime},
            ":end":   &types.AttributeValueMemberS{Value: endTime},
        },
    })
    // ...
}
```

### Example 4: Avoiding Hot Partitions

```go
// ❌ Bad: Time-based partition key
type LogEntry struct {
    Timestamp string `dynamodbav:"timestamp"`  // All same hour → hot partition
    Message   string `dynamodbav:"message"`
}

// ✅ Good: Add shard to partition key
type LogEntry struct {
    DateShard string `dynamodbav:"date_shard"`  // "2024-01-01"
    LogID     string `dynamodbav:"log_id"`      // UUID (sort key)
    Timestamp string `dynamodbav:"timestamp"`
    Message   string `dynamodbav:"message"`
}

// Creates multiple partitions per day
// - 2024-01-01 → Partition 3
// - 2024-01-01 → Partition 7
// - 2024-01-01 → Partition 1
// Distributes load evenly
```

---

## Summary

**Key Takeaways:**

1. ✅ **Primary key** uniquely identifies each item
2. ✅ **Simple key**: Partition key only
3. ✅ **Composite key**: Partition key + sort key
4. ✅ **Partition key** determines data distribution
5. ✅ **Sort key** enables range queries and multiple items per partition
6. ✅ **Hot partitions** occur with poor key design
7. ✅ Choose keys based on access patterns

**Partition Key Guidelines:**
- High cardinality (many unique values)
- Even distribution
- Avoid sequential or time-based alone
- Match access patterns

**Sort Key Guidelines:**
- Support query patterns
- Logical ordering
- Can be composite values
- Enable range queries

**Next Steps:**

- **[Global Secondary Indexes](./04-global-secondary-indexes.md)** - Create alternative access patterns
- **[Local Secondary Indexes](./05-local-secondary-indexes.md)** - Alternative sort orders
- **[Querying and Scanning](./06-querying-and-scanning.md)** - Learn query operations

---

## Common Pitfalls

### Pitfall 1: Sequential Partition Keys

```go
// ❌ Bad: Sequential IDs cause hot partitions
type User struct {
    UserID int `dynamodbav:"user_id"`  // 1, 2, 3, 4...
}

// ✅ Good: Use UUID or random values
type User struct {
    UserID string `dynamodbav:"user_id"`  // UUID
}
```

### Pitfall 2: Time-Based Partition Keys

```go
// ❌ Bad: All items with same timestamp → same partition
type Event struct {
    Timestamp string `dynamodbav:"timestamp"`  // "2024-01-01T00:00:00Z"
}

// ✅ Good: Add shard or use composite key
type Event struct {
    DateShard string `dynamodbav:"date_shard"`  // "2024-01-01"
    EventID   string `dynamodbav:"event_id"`    // UUID
}
```

### Pitfall 3: Not Understanding Composite Keys

```go
// ❌ Bad: Trying to Query with simple key
// Table has simple key, but trying to query multiple items

// ✅ Good: Use composite key when you need to query
type Order struct {
    UserID  string `dynamodbav:"user_id"`   // Partition key
    OrderID string `dynamodbav:"order_id"`  // Sort key
}
```

---

## Exercises

1. **Design Keys**: Design primary keys for a blog application (posts, comments, users)
2. **Hot Partition**: Identify and fix hot partition issues in example schemas
3. **Composite Keys**: Create a table with composite key for user messages
4. **Time-Series**: Design a time-series table that avoids hot partitions
5. **Access Patterns**: Design keys based on specific access patterns


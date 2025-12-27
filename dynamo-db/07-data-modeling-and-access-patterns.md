# DynamoDB: Data Modeling and Access Patterns

## Table of Contents
- [Single-Table vs Multi-Table Design](#single-table-vs-multi-table-design)
- [Access Pattern First Design](#access-pattern-first-design)
- [Common Data Modeling Patterns](#common-data-modeling-patterns)
- [Real-World Examples](#real-world-examples)
- [Anti-Patterns to Avoid](#anti-patterns-to-avoid)
- [Summary](#summary)

---

## Single-Table vs Multi-Table Design

### Single-Table Design

Store multiple entity types in one table using different partition key patterns.

**Advantages:**
- Fewer round trips (can get related data in one query)
- Lower cost (fewer tables to manage)
- Better for complex relationships

**Disadvantages:**
- More complex to understand
- Harder to maintain
- Requires careful key design

### Multi-Table Design

Store each entity type in separate tables (more like SQL).

**Advantages:**
- Easier to understand
- Simpler queries
- Better separation of concerns

**Disadvantages:**
- More round trips for related data
- Higher costs
- Less efficient for complex relationships

### Example: Single-Table Design

```go
// Single table storing users, orders, and order items
type TableItem struct {
    PK          string  `dynamodbav:"pk"`           // Partition key
    SK          string  `dynamodbav:"sk"`           // Sort key
    EntityType  string  `dynamodbav:"entity_type"`  // USER, ORDER, ORDER_ITEM
    UserID      string  `dynamodbav:"user_id,omitempty"`
    Email       string  `dynamodbav:"email,omitempty"`
    OrderID     string  `dynamodbav:"order_id,omitempty"`
    OrderDate   string  `dynamodbav:"order_date,omitempty"`
    ProductID   string  `dynamodbav:"product_id,omitempty"`
    Quantity    int     `dynamodbav:"quantity,omitempty"`
    // ... other attributes
}

// Key patterns:
// User:        PK = "USER#user-123", SK = "PROFILE"
// Order:       PK = "USER#user-123", SK = "ORDER#order-456"
// Order Item:  PK = "ORDER#order-456", SK = "ITEM#product-789"
```

---

## Access Pattern First Design

Design your table structure based on how you'll access the data, not how you'll store it.

### Step 1: Identify Access Patterns

```go
// Example: E-commerce application
// Access patterns:
// 1. Get user by ID
// 2. Get user by email
// 3. Get all orders for user
// 4. Get order by ID
// 5. Get all products in category
// 6. Get orders by status
```

### Step 2: Design Keys for Access Patterns

```go
// Pattern 1: Get user by ID
// Table: Users
// Primary Key: user_id

// Pattern 2: Get user by email
// GSI: EmailIndex
// Partition Key: email

// Pattern 3: Get all orders for user
// Table: Orders
// Primary Key: user_id (partition) + order_id (sort)

// Pattern 4: Get order by ID
// Table: Orders
// Primary Key: user_id + order_id
// OR GSI: OrderIDIndex (if need to query by order_id alone)

// Pattern 5: Get products by category
// Table: Products
// Primary Key: category_id (partition) + product_id (sort)

// Pattern 6: Get orders by status
// GSI: StatusIndex
// Partition Key: status
// Sort Key: created_date
```

---

## Common Data Modeling Patterns

### 1. Adjacency List Pattern

Store relationships in the same table using composite keys.

```go
// Pattern: Store hierarchical data
type Item struct {
    PK        string `dynamodbav:"pk"`        // Partition key
    SK        string `dynamodbav:"sk"`        // Sort key
    ItemType  string `dynamodbav:"item_type"` // FOLDER, FILE
    Name      string `dynamodbav:"name"`
    ParentPK  string `dynamodbav:"parent_pk,omitempty"`
}

// Structure:
// Folder:  PK = "FOLDER#folder-1", SK = "METADATA"
// File:    PK = "FOLDER#folder-1", SK = "FILE#file-1"
// 
// Query all items in folder:
// Query PK = "FOLDER#folder-1"
```

### 2. Materialized Aggregations

Pre-compute and store aggregated values.

```go
// Pattern: Store pre-computed totals
type Order struct {
    UserID      string  `dynamodbav:"user_id"`
    OrderID     string  `dynamodbav:"order_id"`
    TotalAmount float64 `dynamodbav:"total_amount"`  // Pre-computed
    ItemCount   int     `dynamodbav:"item_count"`   // Pre-computed
}

// Update aggregation when items change
func updateOrderTotal(client *dynamodb.Client, orderID string, itemTotal float64) error {
    _, err := client.UpdateItem(context.TODO(), &dynamodb.UpdateItemInput{
        TableName: aws.String("Orders"),
        Key: map[string]types.AttributeValue{
            "order_id": &types.AttributeValueMemberS{Value: orderID},
        },
        UpdateExpression: aws.String("ADD total_amount :amount, item_count :count"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":amount": &types.AttributeValueMemberN{Value: fmt.Sprintf("%.2f", itemTotal)},
            ":count":  &types.AttributeValueMemberN{Value: "1"},
        },
    })
    return err
}
```

### 3. Sparse Indexes

Create indexes that only include items matching certain criteria.

```go
// Pattern: Index only active items
type User struct {
    UserID   string `dynamodbav:"user_id"`
    Email    string `dynamodbav:"email"`
    IsActive bool   `dynamodbav:"is_active"`
    // ...
}

// GSI: ActiveUsersIndex
// Partition Key: is_active
// Sort Key: user_id
// Only project items where is_active = true

// Query only active users
func getActiveUsers(client *dynamodb.Client) ([]User, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Users"),
        IndexName:               aws.String("ActiveUsersIndex"),
        KeyConditionExpression: aws.String("is_active = :active"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":active": &types.AttributeValueMemberBOOL{Value: true},
        },
    })
    // ...
}
```

### 4. Composite Sort Keys

Combine multiple attributes in sort key for flexible queries.

```go
// Pattern: Composite sort key for flexible queries
type Message struct {
    ChatID    string `dynamodbav:"chat_id"`     // Partition key
    MessageID string `dynamodbav:"message_id"`   // Sort key: "2024-01-01T00:00:00Z#msg-001"
    Timestamp string `dynamodbav:"timestamp"`
    Content   string `dynamodbav:"content"`
}

// Sort key format: timestamp#message_id
// Enables:
// - Query by date range
// - Sort by timestamp
// - Unique message IDs
```

### 5. Overloading GSI/LSI

Use same index for multiple access patterns.

```go
// Pattern: One GSI for multiple queries
type Order struct {
    UserID     string `dynamodbav:"user_id"`
    OrderID    string `dynamodbav:"order_id"`
    Status     string `dynamodbav:"status"`
    CreatedDate string `dynamodbav:"created_date"`
}

// GSI: StatusDateIndex
// Partition Key: status
// Sort Key: created_date
//
// Enables multiple queries:
// 1. All pending orders (status = "pending")
// 2. Pending orders in date range (status = "pending" AND created_date BETWEEN ...)
// 3. Orders by status sorted by date
```

---

## Real-World Examples

### Example 1: E-Commerce Application

```go
// Tables and access patterns

// Table 1: Users
type User struct {
    UserID   string `dynamodbav:"user_id"`  // Partition key
    Email    string `dynamodbav:"email"`
    Username string `dynamodbav:"username"`
}

// GSI: EmailIndex (partition key: email)

// Table 2: Products
type Product struct {
    ProductID   string  `dynamodbav:"product_id"`   // Partition key
    CategoryID  string  `dynamodbav:"category_id"`   // For GSI
    Name        string  `dynamodbav:"name"`
    Price       float64 `dynamodbav:"price"`
}

// GSI: CategoryIndex (partition key: category_id, sort key: price)

// Table 3: Orders
type Order struct {
    UserID      string  `dynamodbav:"user_id"`       // Partition key
    OrderID     string  `dynamodbav:"order_id"`      // Sort key
    OrderDate   string  `dynamodbav:"order_date"`
    Status      string  `dynamodbav:"status"`
    TotalAmount float64 `dynamodbav:"total_amount"`
}

// GSI: StatusIndex (partition key: status, sort key: order_date)

// Access patterns:
// 1. Get user by ID → Users table
// 2. Get user by email → Users table, EmailIndex
// 3. Get products by category → Products table, CategoryIndex
// 4. Get user orders → Orders table, Query by user_id
// 5. Get orders by status → Orders table, StatusIndex
```

### Example 2: Social Media Application

```go
// Single-table design for social media

type SocialItem struct {
    PK          string `dynamodbav:"pk"`           // Partition key
    SK          string `dynamodbav:"sk"`           // Sort key
    EntityType  string `dynamodbav:"entity_type"`  // USER, POST, FOLLOW
    UserID      string `dynamodbav:"user_id"`
    PostID      string `dynamodbav:"post_id,omitempty"`
    Content     string `dynamodbav:"content,omitempty"`
    FollowerID  string `dynamodbav:"follower_id,omitempty"`
    FolloweeID  string `dynamodbav:"followee_id,omitempty"`
    Timestamp   string `dynamodbav:"timestamp"`
}

// Key patterns:
// User profile:    PK = "USER#user-123", SK = "PROFILE"
// User post:       PK = "USER#user-123", SK = "POST#post-456"
// Follow:          PK = "USER#user-123", SK = "FOLLOW#user-789"
// 
// GSI: FollowersIndex
// Partition Key: followee_id (reversed)
// Sort Key: timestamp
//
// Access patterns:
// 1. Get user profile → Query PK = "USER#user-123", SK = "PROFILE"
// 2. Get user posts → Query PK = "USER#user-123", SK begins_with "POST#"
// 3. Get followers → Query GSI FollowersIndex, PK = "USER#user-123"
```

### Example 3: IoT Time-Series Data

```go
// Pattern: Time-series data with sharding

type Metric struct {
    DeviceID  string  `dynamodbav:"device_id"`   // Partition key: "device-001#shard-0"
    Timestamp string  `dynamodbav:"timestamp"`   // Sort key: "2024-01-01T00:00:00Z"
    Value     float64 `dynamodbav:"value"`
    Tags      map[string]string `dynamodbav:"tags"`
}

// Sharding strategy: Add shard to partition key
func getPartitionKey(deviceID string, timestamp time.Time) string {
    // Shard based on time period (e.g., daily shards)
    shard := timestamp.YearDay() % 10  // 10 shards
    return fmt.Sprintf("%s#shard-%d", deviceID, shard)
}

// Access patterns:
// 1. Get metrics for device in time range
//    Query: device_id = "device-001#shard-0", timestamp BETWEEN ...
// 2. Query multiple shards in parallel for full time range
```

---

## Anti-Patterns to Avoid

### Anti-Pattern 1: Normalized Data

```go
// ❌ Bad: Normalized like SQL
// Table: Users
// Table: UserAddresses (FK to Users)
// Table: UserOrders (FK to Users)
//
// Requires multiple queries to get user with addresses and orders

// ✅ Good: Denormalized
// Table: Users (with embedded addresses)
// Table: Orders (with user info)
```

### Anti-Pattern 2: Scanning for Queries

```go
// ❌ Bad: Scanning to find items
result, err := client.Scan(context.TODO(), &dynamodb.ScanInput{
    TableName:        aws.String("Users"),
    FilterExpression: aws.String("email = :email"),
    // ...
})

// ✅ Good: Use GSI and Query
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Users"),
    IndexName:               aws.String("EmailIndex"),
    KeyConditionExpression: aws.String("email = :email"),
    // ...
})
```

### Anti-Pattern 3: Too Many Tables

```go
// ❌ Bad: One table per entity type
// Users table
// UserProfiles table
// UserSettings table
// UserPreferences table
// Requires multiple queries

// ✅ Good: Combine related data
// Users table (with profile, settings, preferences)
```

### Anti-Pattern 4: Ignoring Access Patterns

```go
// ❌ Bad: Designing without considering queries
// Create table structure first, then figure out queries later

// ✅ Good: Design based on access patterns
// 1. List all access patterns
// 2. Design keys and indexes for patterns
// 3. Create table structure
```

---

## Summary

**Key Takeaways:**

1. ✅ **Design for access patterns**, not storage structure
2. ✅ **Single-table design** for complex relationships
3. ✅ **Multi-table design** for simpler, clearer structure
4. ✅ **Common patterns**: Adjacency list, aggregations, sparse indexes
5. ✅ **Composite sort keys** for flexible queries
6. ✅ **Denormalize** when it improves access patterns
7. ✅ **Avoid** normalization, excessive scanning, ignoring patterns

**Design Process:**

1. Identify all access patterns
2. Design primary keys for patterns
3. Create GSIs/LSIs for alternative patterns
4. Consider single-table vs multi-table
5. Test and optimize

**Next Steps:**

- **[Advanced Features](./08-advanced-features.md)** - Streams, transactions, TTL
- **[Best Practices](./09-best-practices-and-performance.md)** - Optimization strategies
- **[Real-World Examples](./10-real-world-examples.md)** - Complete applications

---

## Exercises

1. **Design Schema**: Design DynamoDB schema for a blog application
2. **Access Patterns**: Identify and design for access patterns
3. **Single-Table**: Design single-table schema for social media
4. **Patterns**: Implement adjacency list and aggregation patterns
5. **Optimization**: Optimize existing schema for better performance


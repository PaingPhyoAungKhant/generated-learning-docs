# DynamoDB: Global Secondary Indexes (GSI)

## Table of Contents
- [What are Global Secondary Indexes?](#what-are-global-secondary-indexes)
- [GSI vs Primary Key](#gsi-vs-primary-key)
- [GSI Projection Types](#gsi-projection-types)
- [Creating GSIs](#creating-gsis)
- [Querying GSIs](#querying-gsis)
- [GSI Limitations and Costs](#gsi-limitations-and-costs)
- [Use Cases](#use-cases)
- [Examples](#examples)
- [Summary](#summary)

---

## What are Global Secondary Indexes?

A **Global Secondary Index (GSI)** is an index with a partition key and optional sort key that can be different from the base table's primary key. GSIs enable alternative access patterns and can be queried independently of the base table.

### Key Characteristics

- **Different partition key**: Can use different attribute than base table
- **Different sort key**: Can use different sort key (or none)
- **Global**: Spans all partitions of the base table
- **Separate capacity**: Has its own read/write capacity units
- **Eventually consistent**: Reads are eventually consistent by default
- **Queryable**: Can be queried just like the base table

### Why Use GSIs?

```go
// Problem: Base table has user_id as partition key
// Need to query by email, but email is not the primary key

type User struct {
    UserID   string `dynamodbav:"user_id"`  // Primary key
    Email    string `dynamodbav:"email"`
    Username string `dynamodbav:"username"`
}

// ❌ Cannot query by email on base table
// ✅ Solution: Create GSI with email as partition key
```

---

## GSI vs Primary Key

### Base Table vs GSI

| Aspect | Base Table | GSI |
|--------|------------|-----|
| **Partition Key** | Required, fixed | Required, can be different |
| **Sort Key** | Optional | Optional, can be different |
| **Uniqueness** | Primary key must be unique | GSI key can have duplicates |
| **Capacity** | Base table capacity | Separate capacity units |
| **Consistency** | Strongly consistent reads | Eventually consistent (default) |
| **Query Scope** | All partitions | All partitions (global) |

### Example: Base Table and GSI

```go
// Base Table: Users
// Primary Key: user_id (Partition Key)
type User struct {
    UserID   string `dynamodbav:"user_id"`  // Primary key
    Email    string `dynamodbav:"email"`   // Used in GSI
    Username string `dynamodbav:"username"`
    Created  string `dynamodbav:"created"`
}

// GSI: EmailIndex
// Partition Key: email
// Sort Key: (none)
// 
// Enables querying users by email
```

### Access Patterns

```go
// Access Pattern 1: Get user by ID (base table)
func getUserByID(client *dynamodb.Client, userID string) (*User, error) {
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName: aws.String("Users"),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    // ...
}

// Access Pattern 2: Get user by email (GSI)
func getUserByEmail(client *dynamodb.Client, email string) (*User, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Users"),
        IndexName:               aws.String("EmailIndex"),  // Use GSI
        KeyConditionExpression: aws.String("email = :email"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":email": &types.AttributeValueMemberS{Value: email},
        },
    })
    // ...
}
```

---

## GSI Projection Types

GSI projection determines which attributes are copied from the base table to the GSI.

### 1. KEYS_ONLY

Only the index key attributes and the base table's primary key are projected.

```go
// GSI: EmailIndex
// Projection: KEYS_ONLY
// Attributes: email (GSI key), user_id (base table key)

// ✅ Good for: Reducing storage costs
// ❌ Bad for: Need other attributes (requires GetItem after Query)
```

### 2. INCLUDE

KEYS_ONLY plus specified non-key attributes.

```go
// GSI: EmailIndex
// Projection: INCLUDE
// Attributes: email, user_id, username, created

// ✅ Good for: Common query attributes
// ✅ Reduces GetItem calls
```

### 3. ALL

All attributes from the base table are projected.

```go
// GSI: EmailIndex
// Projection: ALL
// Attributes: All base table attributes

// ✅ Good for: Complete data in GSI
// ❌ Bad for: Higher storage costs
```

### Choosing Projection Type

```go
// Decision tree:
// 1. Do you need all attributes? → ALL
// 2. Do you need specific attributes? → INCLUDE
// 3. Do you only need to find items? → KEYS_ONLY

// Example: Email lookup
type User struct {
    UserID   string `dynamodbav:"user_id"`
    Email    string `dynamodbav:"email"`
    Username string `dynamodbav:"username"`
    Profile  Profile `dynamodbav:"profile"`  // Large nested object
}

// GSI: EmailIndex
// Projection: INCLUDE (username, created)
// Reason: Email lookup usually needs username, but not full profile
// Can GetItem if full profile needed
```

---

## Creating GSIs

### Creating GSI via AWS Console

1. Go to DynamoDB Console
2. Select your table
3. Click "Indexes" tab
4. Click "Create index"
5. Configure:
   - Index name
   - Partition key
   - Sort key (optional)
   - Projection type
   - Capacity settings

### Creating GSI via Go SDK

```go
func createGSI(client *dynamodb.Client, tableName string) error {
    _, err := client.UpdateTable(context.TODO(), &dynamodb.UpdateTableInput{
        TableName: aws.String(tableName),
        AttributeDefinitions: []types.AttributeDefinition{
            {
                AttributeName: aws.String("email"),
                AttributeType: types.ScalarAttributeTypeS,
            },
        },
        GlobalSecondaryIndexUpdates: []types.GlobalSecondaryIndexUpdate{
            {
                Create: &types.CreateGlobalSecondaryIndexAction{
                    IndexName: aws.String("EmailIndex"),
                    KeySchema: []types.KeySchemaElement{
                        {
                            AttributeName: aws.String("email"),
                            KeyType:       types.KeyTypeHash,
                        },
                    },
                    Projection: &types.Projection{
                        ProjectionType: types.ProjectionTypeAll,
                    },
                    ProvisionedThroughput: &types.ProvisionedThroughput{
                        ReadCapacityUnits:  aws.Int64(5),
                        WriteCapacityUnits: aws.Int64(5),
                    },
                },
            },
        },
    })
    
    return err
}
```

### Creating GSI with On-Demand Capacity

```go
func createGSIOnDemand(client *dynamodb.Client, tableName string) error {
    _, err := client.UpdateTable(context.TODO(), &dynamodb.UpdateTableInput{
        TableName: aws.String(tableName),
        AttributeDefinitions: []types.AttributeDefinition{
            {
                AttributeName: aws.String("email"),
                AttributeType: types.ScalarAttributeTypeS,
            },
        },
        GlobalSecondaryIndexUpdates: []types.GlobalSecondaryIndexUpdate{
            {
                Create: &types.CreateGlobalSecondaryIndexAction{
                    IndexName: aws.String("EmailIndex"),
                    KeySchema: []types.KeySchemaElement{
                        {
                            AttributeName: aws.String("email"),
                            KeyType:       types.KeyTypeHash,
                        },
                    },
                    Projection: &types.Projection{
                        ProjectionType: types.ProjectionTypeAll,
                    },
                    // No ProvisionedThroughput for on-demand
                },
            },
        },
        BillingMode: types.BillingModePayPerRequest,
    })
    
    return err
}
```

---

## Querying GSIs

### Basic GSI Query

```go
// Query GSI by partition key
func getUserByEmail(client *dynamodb.Client, email string) (*User, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Users"),
        IndexName:               aws.String("EmailIndex"),  // Specify GSI
        KeyConditionExpression: aws.String("email = :email"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":email": &types.AttributeValueMemberS{Value: email},
        },
    })
    
    if err != nil {
        return nil, err
    }
    
    if len(result.Items) == 0 {
        return nil, fmt.Errorf("user not found")
    }
    
    var user User
    err = attributevalue.UnmarshalMap(result.Items[0], &user)
    if err != nil {
        return nil, err
    }
    
    return &user, nil
}
```

### GSI Query with Sort Key

```go
// GSI with partition key and sort key
// GSI: StatusDateIndex
// Partition Key: status
// Sort Key: created_date

type Order struct {
    OrderID    string  `dynamodbav:"order_id"`
    UserID     string  `dynamodbav:"user_id"`
    Status     string  `dynamodbav:"status"`
    CreatedDate string `dynamodbav:"created_date"`
    Total      float64 `dynamodbav:"total"`
}

// Query orders by status and date range
func getOrdersByStatus(client *dynamodb.Client, status string, startDate, endDate string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        IndexName:               aws.String("StatusDateIndex"),
        KeyConditionExpression: aws.String("status = :status AND created_date BETWEEN :start AND :end"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":status": &types.AttributeValueMemberS{Value: status},
            ":start":  &types.AttributeValueMemberS{Value: startDate},
            ":end":    &types.AttributeValueMemberS{Value: endDate},
        },
    })
    
    if err != nil {
        return nil, err
    }
    
    var orders []Order
    for _, item := range result.Items {
        var order Order
        err := attributevalue.UnmarshalMap(item, &order)
        if err != nil {
            return nil, err
        }
        orders = append(orders, order)
    }
    
    return orders, nil
}
```

### GSI Query with Filter Expression

```go
// Query GSI and filter results
func getActiveUsersByDomain(client *dynamodb.Client, domain string) ([]User, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Users"),
        IndexName:               aws.String("EmailIndex"),
        KeyConditionExpression: aws.String("begins_with(email, :domain)"),
        FilterExpression:       aws.String("is_active = :active"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":domain": &types.AttributeValueMemberS{Value: domain},
            ":active": &types.AttributeValueMemberBOOL{Value: true},
        },
    })
    
    // Note: FilterExpression is applied after Query, so you still pay for filtered items
    // ...
}
```

---

## GSI Limitations and Costs

### Limitations

1. **Eventually Consistent**: Default consistency is eventually consistent
2. **Separate Capacity**: Must provision capacity separately
3. **Write Costs**: Writes to base table also write to GSI
4. **Storage Costs**: Projected attributes consume storage
5. **Limit**: Maximum 20 GSIs per table

### Consistency Options

```go
// Eventually consistent (default, cheaper)
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Users"),
    IndexName:               aws.String("EmailIndex"),
    KeyConditionExpression: aws.String("email = :email"),
    // ConsistentRead defaults to false
})

// Strongly consistent (more expensive, 2x RCU cost)
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    TableName:              aws.String("Users"),
    IndexName:               aws.String("EmailIndex"),
    KeyConditionExpression: aws.String("email = :email"),
    ConsistentRead:         aws.Bool(true),  // Strongly consistent
})
```

### Cost Considerations

```go
// Cost factors:
// 1. Storage: Projected attributes consume storage
// 2. Write Units: Each base table write also writes to GSI
// 3. Read Units: GSI queries consume GSI capacity, not base table

// Example costs:
// Base table write: 1 WCU
// GSI write (ALL projection): 1 WCU
// Total write cost: 2 WCU per item

// Base table read: 1 RCU
// GSI read: 1 RCU (eventually consistent) or 2 RCU (strongly consistent)
```

### Best Practices

```go
// ✅ Good: Use KEYS_ONLY when possible
// Reduces storage and write costs

// ✅ Good: Use eventually consistent reads
// Cheaper and usually sufficient

// ✅ Good: Monitor GSI capacity separately
// GSI can throttle independently of base table

// ❌ Bad: Creating too many GSIs
// Each GSI adds write costs and complexity

// ❌ Bad: Projecting large attributes unnecessarily
// Increases storage and write costs
```

---

## Use Cases

### Use Case 1: Query by Alternative Key

```go
// Base table: Users (partition key: user_id)
// Need: Query by email

type User struct {
    UserID   string `dynamodbav:"user_id"`
    Email    string `dynamodbav:"email"`
    Username string `dynamodbav:"username"`
}

// GSI: EmailIndex
// Partition Key: email

func getUserByEmail(client *dynamodb.Client, email string) (*User, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Users"),
        IndexName:               aws.String("EmailIndex"),
        KeyConditionExpression: aws.String("email = :email"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":email": &types.AttributeValueMemberS{Value: email},
        },
    })
    // ...
}
```

### Use Case 2: Query by Status

```go
// Base table: Orders (partition key: user_id, sort key: order_id)
// Need: Query all pending orders

type Order struct {
    UserID  string `dynamodbav:"user_id"`
    OrderID string `dynamodbav:"order_id"`
    Status  string `dynamodbav:"status"`
    Total   float64 `dynamodbav:"total"`
}

// GSI: StatusIndex
// Partition Key: status
// Sort Key: created_date

func getPendingOrders(client *dynamodb.Client) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        IndexName:               aws.String("StatusIndex"),
        KeyConditionExpression: aws.String("status = :status"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":status": &types.AttributeValueMemberS{Value: "pending"},
        },
    })
    // ...
}
```

### Use Case 3: Reverse Lookup

```go
// Base table: Follows (partition key: follower_id, sort key: followee_id)
// Need: Find all followers of a user

type Follow struct {
    FollowerID string `dynamodbav:"follower_id"`
    FolloweeID string `dynamodbav:"followee_id"`
    Created    string `dynamodbav:"created"`
}

// GSI: FollowersIndex
// Partition Key: followee_id (reversed!)
// Sort Key: created

func getFollowers(client *dynamodb.Client, userID string) ([]Follow, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Follows"),
        IndexName:               aws.String("FollowersIndex"),
        KeyConditionExpression: aws.String("followee_id = :user_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    // ...
}
```

---

## Examples

### Example 1: User Lookup by Email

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

type User struct {
    UserID   string `dynamodbav:"user_id"`
    Email    string `dynamodbav:"email"`
    Username string `dynamodbav:"username"`
}

func main() {
    cfg, err := config.LoadDefaultConfig(context.TODO())
    if err != nil {
        log.Fatalf("unable to load SDK config, %v", err)
    }

    client := dynamodb.NewFromConfig(cfg)

    // Query by email using GSI
    email := "john@example.com"
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Users"),
        IndexName:               aws.String("EmailIndex"),
        KeyConditionExpression: aws.String("email = :email"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":email": &types.AttributeValueMemberS{Value: email},
        },
    })
    
    if err != nil {
        log.Fatalf("failed to query, %v", err)
    }

    if len(result.Items) == 0 {
        fmt.Println("User not found")
        return
    }

    var user User
    err = attributevalue.UnmarshalMap(result.Items[0], &user)
    if err != nil {
        log.Fatalf("failed to unmarshal, %v", err)
    }

    fmt.Printf("Found user: %+v\n", user)
}
```

### Example 2: Orders by Status and Date

```go
type Order struct {
    OrderID     string  `dynamodbav:"order_id"`
    UserID      string  `dynamodbav:"user_id"`
    Status      string  `dynamodbav:"status"`
    CreatedDate string  `dynamodbav:"created_date"`
    Total       float64 `dynamodbav:"total"`
}

func getOrdersByStatusAndDate(client *dynamodb.Client, status, startDate, endDate string) ([]Order, error) {
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Orders"),
        IndexName:               aws.String("StatusDateIndex"),
        KeyConditionExpression: aws.String("status = :status AND created_date BETWEEN :start AND :end"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":status": &types.AttributeValueMemberS{Value: status},
            ":start":  &types.AttributeValueMemberS{Value: startDate},
            ":end":    &types.AttributeValueMemberS{Value: endDate},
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

---

## Summary

**Key Takeaways:**

1. ✅ **GSI** enables alternative access patterns
2. ✅ **Different partition key** than base table
3. ✅ **Separate capacity** units required
4. ✅ **Eventually consistent** by default (can use strongly consistent)
5. ✅ **Projection types**: KEYS_ONLY, INCLUDE, ALL
6. ✅ **Queryable** just like base table
7. ✅ **Write costs**: Each base table write also writes to GSI
8. ✅ **Maximum 20 GSIs** per table

**When to Use GSI:**
- Need to query by different attribute
- Need alternative sort order
- Need reverse lookup patterns
- Access pattern doesn't match primary key

**Cost Considerations:**
- Storage for projected attributes
- Write units for GSI updates
- Read units for GSI queries
- Use KEYS_ONLY when possible

**Next Steps:**

- **[Local Secondary Indexes](./05-local-secondary-indexes.md)** - Alternative sort keys with same partition
- **[Querying and Scanning](./06-querying-and-scanning.md)** - Advanced query patterns
- **[Data Modeling](./07-data-modeling-and-access-patterns.md)** - Design patterns using GSIs

---

## Common Pitfalls

### Pitfall 1: Not Understanding Consistency

```go
// ❌ Bad: Assuming strongly consistent reads
// GSI reads are eventually consistent by default

// ✅ Good: Use ConsistentRead when needed
result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
    ConsistentRead: aws.Bool(true),  // Explicitly request consistency
})
```

### Pitfall 2: Ignoring GSI Capacity

```go
// ❌ Bad: Not provisioning GSI capacity
// GSI can throttle even if base table has capacity

// ✅ Good: Monitor and provision GSI capacity separately
// Use auto-scaling for GSIs
```

### Pitfall 3: Over-Projecting Attributes

```go
// ❌ Bad: Projecting all attributes when not needed
// Increases storage and write costs

// ✅ Good: Use INCLUDE or KEYS_ONLY when possible
Projection: &types.Projection{
    ProjectionType: types.ProjectionTypeInclude,
    NonKeyAttributes: []string{"username", "created"},  // Only needed attributes
}
```

---

## Exercises

1. **Create GSI**: Create a GSI for querying users by email
2. **Query GSI**: Write functions to query using different GSIs
3. **Projection Types**: Experiment with different projection types
4. **Cost Analysis**: Calculate costs for different GSI configurations
5. **Access Patterns**: Design GSIs for specific access patterns


# DynamoDB: Introduction

## Table of Contents
- [What is DynamoDB?](#what-is-dynamodb)
- [Key Characteristics](#key-characteristics)
- [Comparison with Relational Databases](#comparison-with-relational-databases)
- [When to Use DynamoDB](#when-to-use-dynamodb)
- [Use Cases](#use-cases)
- [Architecture Overview](#architecture-overview)
- [Pricing Model](#pricing-model)
- [Getting Started with Go](#getting-started-with-go)
- [Summary](#summary)

---

## What is DynamoDB?

**Amazon DynamoDB** is a fully managed NoSQL database service provided by AWS. It offers fast and predictable performance with seamless scalability, making it ideal for applications that need consistent, single-digit millisecond latency at any scale.

### Key Characteristics

- **NoSQL Database**: Key-value and document database
- **Fully Managed**: AWS handles provisioning, patching, and backups
- **Serverless**: No servers to manage, scales automatically
- **Fast Performance**: Single-digit millisecond latency
- **Scalable**: Handles millions of requests per second
- **Durable**: Built-in replication across multiple Availability Zones
- **Secure**: Encryption at rest and in transit, IAM integration

### Simple Example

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
    // Load AWS configuration
    cfg, err := config.LoadDefaultConfig(context.TODO())
    if err != nil {
        log.Fatalf("unable to load SDK config, %v", err)
    }

    // Create DynamoDB client
    client := dynamodb.NewFromConfig(cfg)

    // Create a user item
    user := User{
        UserID:   "user123",
        Email:    "john@example.com",
        Username: "johndoe",
    }

    // Convert Go struct to DynamoDB attribute values
    item, err := attributevalue.MarshalMap(user)
    if err != nil {
        log.Fatalf("failed to marshal user, %v", err)
    }

    // Put item into DynamoDB table
    _, err = client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName: aws.String("Users"),
        Item:      item,
    })
    if err != nil {
        log.Fatalf("failed to put item, %v", err)
    }

    fmt.Println("User created successfully!")
}
```

---

## Key Characteristics

### 1. Fully Managed Service

DynamoDB is a fully managed service, meaning AWS handles:
- **Provisioning**: Automatic capacity management
- **Scaling**: Automatic scaling based on traffic
- **Backups**: Automated backups and point-in-time recovery
- **Patching**: Automatic software updates
- **Monitoring**: Built-in CloudWatch integration

### 2. NoSQL Database

DynamoDB is a NoSQL database, which means:
- **No Fixed Schema**: Flexible data model
- **Key-Value Store**: Access data by primary key
- **Document Store**: Store JSON-like documents
- **No Joins**: Denormalized data design
- **Horizontal Scaling**: Scales across multiple partitions

### 3. Performance Characteristics

```go
// DynamoDB provides consistent performance
// - Single-digit millisecond latency
// - Predictable performance at any scale
// - No performance degradation as data grows

func getItemPerformance() {
    // GetItem operation
    // - Typically < 10ms for items < 1KB
    // - Consistent regardless of table size
    // - No query planning needed
}
```

### 4. Scalability

```go
// DynamoDB scales automatically
// - On-demand: Pay per request, no capacity planning
// - Provisioned: Set read/write capacity units
// - Auto-scaling: Automatically adjusts capacity

// Example: Handle traffic spikes
func handleTrafficSpike() {
    // DynamoDB automatically scales to handle:
    // - Black Friday traffic
    // - Viral content
    // - Seasonal spikes
    // No manual intervention needed
}
```

---

## Comparison with Relational Databases

### DynamoDB vs RDS (Relational Database)

| Aspect | DynamoDB | RDS (PostgreSQL/MySQL) |
|--------|----------|---------------------------|
| **Data Model** | NoSQL (key-value, document) | SQL (relational) |
| **Schema** | Flexible, no fixed schema | Fixed schema required |
| **Scaling** | Automatic, horizontal | Manual, vertical (or read replicas) |
| **Joins** | Not supported | Supported with SQL |
| **Transactions** | Limited (single table or multi-item) | Full ACID transactions |
| **Query Language** | API-based | SQL |
| **Performance** | Consistent, predictable | Varies with query complexity |
| **Management** | Fully managed | Managed but requires tuning |
| **Cost Model** | Pay per request or capacity | Pay for instance size |

### When to Choose DynamoDB

**Choose DynamoDB when:**
- ✅ Need consistent, low-latency performance
- ✅ Application requires horizontal scaling
- ✅ Simple access patterns (key-based lookups)
- ✅ Want fully managed service
- ✅ Working with serverless applications
- ✅ Need automatic scaling

**Choose RDS when:**
- ✅ Complex queries with joins
- ✅ Need ACID transactions across multiple tables
- ✅ Existing SQL-based application
- ✅ Complex reporting and analytics
- ✅ Need full SQL features

### Migration Considerations

```go
// Example: Moving from SQL to DynamoDB

// SQL Query (RDS)
// SELECT * FROM users WHERE email = 'john@example.com'

// DynamoDB Equivalent
func getUserByEmail(client *dynamodb.Client, email string) (*User, error) {
    // Requires GSI on email attribute
    result, err := client.Query(context.TODO(), &dynamodb.QueryInput{
        TableName:              aws.String("Users"),
        IndexName:              aws.String("EmailIndex"),
        KeyConditionExpression: aws.String("email = :email"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":email": &types.AttributeValueMemberS{Value: email},
        },
    })
    // ... handle result
}
```

---

## When to Use DynamoDB

### Ideal Use Cases

1. **Web Applications**
   - User sessions
   - Shopping carts
   - User profiles
   - Product catalogs

2. **Mobile Applications**
   - User data
   - Offline sync
   - Real-time features
   - Push notifications

3. **Gaming Applications**
   - Player profiles
   - Leaderboards
   - Game state
   - Player inventory

4. **IoT Applications**
   - Device data
   - Time-series data
   - Sensor readings
   - Device state

5. **Serverless Applications**
   - Lambda function data
   - API Gateway backends
   - Event-driven architectures
   - Microservices

### Anti-Patterns (When NOT to Use DynamoDB)

❌ **Complex Joins**: DynamoDB doesn't support joins
❌ **Complex Analytics**: Not designed for analytical queries
❌ **Large Item Updates**: Frequent updates to large items
❌ **Unpredictable Access Patterns**: Need to know access patterns upfront
❌ **Small Applications**: May be overkill for simple apps

---

## Use Cases

### Use Case 1: E-Commerce Application

```go
// Product catalog
type Product struct {
    ProductID   string  `dynamodbav:"product_id"`
    Name        string  `dynamodbav:"name"`
    Price       float64 `dynamodbav:"price"`
    Category    string  `dynamodbav:"category"`
    Description string  `dynamodbav:"description"`
}

// Shopping cart
type Cart struct {
    UserID  string             `dynamodbav:"user_id"`
    CartID  string             `dynamodbav:"cart_id"`
    Items   []CartItem         `dynamodbav:"items"`
    Total   float64            `dynamodbav:"total"`
    Expires int64              `dynamodbav:"expires"` // TTL
}

// Order tracking
type Order struct {
    OrderID     string    `dynamodbav:"order_id"`
    UserID      string    `dynamodbav:"user_id"`
    OrderDate   string    `dynamodbav:"order_date"` // Sort key
    Status      string    `dynamodbav:"status"`
    Items       []OrderItem `dynamodbav:"items"`
    TotalAmount float64   `dynamodbav:"total_amount"`
}
```

### Use Case 2: Social Media Application

```go
// User profiles
type UserProfile struct {
    UserID    string   `dynamodbav:"user_id"`
    Username  string   `dynamodbav:"username"`
    Email     string   `dynamodbav:"email"`
    Bio       string   `dynamodbav:"bio"`
    Followers int      `dynamodbav:"followers"`
}

// Posts
type Post struct {
    PostID    string `dynamodbav:"post_id"`
    UserID    string `dynamodbav:"user_id"`
    Timestamp string `dynamodbav:"timestamp"` // Sort key
    Content   string `dynamodbav:"content"`
    Likes     int    `dynamodbav:"likes"`
}

// Follow relationships
type Follow struct {
    FollowerID string `dynamodbav:"follower_id"` // Partition key
    FolloweeID string `dynamodbav:"followee_id"` // Sort key
    CreatedAt  string `dynamodbav:"created_at"`
}
```

### Use Case 3: Real-Time Analytics

```go
// Time-series data
type Metric struct {
    MetricID   string `dynamodbav:"metric_id"`   // Partition key
    Timestamp  string `dynamodbav:"timestamp"`   // Sort key
    Value      float64 `dynamodbav:"value"`
    Tags       map[string]string `dynamodbav:"tags"`
}

// Example: Store metrics with composite key
func storeMetric(client *dynamodb.Client, metric Metric) error {
    item, err := attributevalue.MarshalMap(metric)
    if err != nil {
        return err
    }

    _, err = client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName: aws.String("Metrics"),
        Item:       item,
    })
    return err
}
```

---

## Architecture Overview

### DynamoDB Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    DynamoDB Service                      │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │   Partition  │  │   Partition  │  │   Partition  │  │
│  │      1       │  │      2       │  │      3       │  │
│  │              │  │              │  │              │  │
│  │ ┌──────────┐ │  │ ┌──────────┐ │  │ ┌──────────┐ │  │
│  │ │  Item 1  │ │  │ │  Item 4  │ │  │ │  Item 7  │ │  │
│  │ │  Item 2  │ │  │ │  Item 5  │ │  │ │  Item 8  │ │  │
│  │ │  Item 3  │ │  │ │  Item 6  │ │  │ │  Item 9  │ │  │
│  │ └──────────┘ │  │ └──────────┘ │  │ └──────────┘ │  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
│                                                           │
│  ┌──────────────────────────────────────────────────┐  │
│  │         Global Secondary Indexes (GSI)            │  │
│  └──────────────────────────────────────────────────┘  │
│                                                           │
│  ┌──────────────────────────────────────────────────┐  │
│  │         Local Secondary Indexes (LSI)             │  │
│  └──────────────────────────────────────────────────┘  │
│                                                           │
└─────────────────────────────────────────────────────────┘
         │                    │                    │
         ▼                    ▼                    ▼
    Availability Zone 1  Availability Zone 2  Availability Zone 3
```

### Key Components

1. **Tables**: Container for items
2. **Items**: Collection of attributes (like rows)
3. **Attributes**: Key-value pairs (like columns)
4. **Primary Key**: Uniquely identifies each item
5. **Partitions**: Data is distributed across partitions
6. **Indexes**: GSIs and LSIs for alternative access patterns

### Data Flow

```go
// 1. Application sends request
func putItem(client *dynamodb.Client, item map[string]types.AttributeValue) error {
    // 2. DynamoDB determines partition based on partition key
    // 3. Item is stored in appropriate partition
    // 4. Data is replicated across Availability Zones
    // 5. Response is returned to application
    
    _, err := client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName: aws.String("MyTable"),
        Item:       item,
    })
    return err
}
```

---

## Pricing Model

### On-Demand Pricing

**Pay per request** - No capacity planning needed

```go
// On-demand pricing example
// - $1.25 per million write request units
// - $0.25 per million read request units
// - Storage: $0.25 per GB-month

// Example costs:
// 1 million writes/day = $1.25/day = ~$37.50/month
// 10 million reads/day = $2.50/day = ~$75/month
// 100 GB storage = $25/month
// Total: ~$137.50/month
```

### Provisioned Capacity

**Set read/write capacity units** - Predictable costs

```go
// Provisioned capacity example
// - Write capacity unit (WCU): 1 KB write/second
// - Read capacity unit (RCU): 4 KB strongly consistent or 8 KB eventually consistent read/second
// - Can use auto-scaling

// Example:
// 100 WCU = $0.00065/hour = ~$0.47/day = ~$14/month
// 200 RCU = $0.00013/hour = ~$0.09/day = ~$2.70/month
```

### Cost Optimization Tips

1. **Use On-Demand for unpredictable traffic**
2. **Use Provisioned for predictable, steady traffic**
3. **Enable auto-scaling for variable traffic**
4. **Use TTL to automatically delete old data**
5. **Optimize item sizes (smaller = cheaper)**
6. **Use eventually consistent reads when possible**

---

## Getting Started with Go

### Prerequisites

```bash
# Install AWS SDK for Go v2
go get github.com/aws/aws-sdk-go-v2/config
go get github.com/aws/aws-sdk-go-v2/service/dynamodb
go get github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue
```

### Basic Setup

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
    // Load AWS configuration
    // Automatically loads from:
    // 1. Environment variables (AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)
    // 2. AWS credentials file (~/.aws/credentials)
    // 3. IAM role (if running on EC2/Lambda)
    cfg, err := config.LoadDefaultConfig(context.TODO())
    if err != nil {
        log.Fatalf("unable to load SDK config, %v", err)
    }

    // Create DynamoDB client
    client := dynamodb.NewFromConfig(cfg)

    // List tables
    result, err := client.ListTables(context.TODO(), &dynamodb.ListTablesInput{})
    if err != nil {
        log.Fatalf("failed to list tables, %v", err)
    }

    fmt.Println("Tables:")
    for _, tableName := range result.TableNames {
        fmt.Printf("  - %s\n", tableName)
    }
}
```

### Configuration Options

```go
// Custom configuration
cfg, err := config.LoadDefaultConfig(context.TODO(),
    config.WithRegion("us-east-1"),
    config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
        "ACCESS_KEY",
        "SECRET_KEY",
        "",
    )),
)

// For local DynamoDB (DynamoDB Local)
cfg, err := config.LoadDefaultConfig(context.TODO(),
    config.WithRegion("us-east-1"),
    config.WithEndpointResolver(aws.EndpointResolverFunc(
        func(service, region string) (aws.Endpoint, error) {
            return aws.Endpoint{
                URL: "http://localhost:8000",
            }, nil
        },
    )),
    config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
        "dummy",
        "dummy",
        "",
    )),
)
```

### Hello World Example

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

type Message struct {
    ID      string `dynamodbav:"id"`
    Content string `dynamodbav:"content"`
}

func main() {
    // Load configuration
    cfg, err := config.LoadDefaultConfig(context.TODO())
    if err != nil {
        log.Fatalf("unable to load SDK config, %v", err)
    }

    client := dynamodb.NewFromConfig(cfg)

    // Create a message
    message := Message{
        ID:      "msg-001",
        Content: "Hello, DynamoDB!",
    }

    // Marshal to DynamoDB format
    item, err := attributevalue.MarshalMap(message)
    if err != nil {
        log.Fatalf("failed to marshal message, %v", err)
    }

    // Put item
    _, err = client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName: aws.String("Messages"),
        Item:       item,
    })
    if err != nil {
        log.Fatalf("failed to put item, %v", err)
    }

    fmt.Println("Message stored successfully!")

    // Get item back
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName: aws.String("Messages"),
        Key: map[string]types.AttributeValue{
            "id": &types.AttributeValueMemberS{Value: "msg-001"},
        },
    })
    if err != nil {
        log.Fatalf("failed to get item, %v", err)
    }

    // Unmarshal from DynamoDB format
    var retrievedMessage Message
    err = attributevalue.UnmarshalMap(result.Item, &retrievedMessage)
    if err != nil {
        log.Fatalf("failed to unmarshal message, %v", err)
    }

    fmt.Printf("Retrieved: %+v\n", retrievedMessage)
}
```

---

## Summary

**Key Takeaways:**

1. ✅ DynamoDB is a fully managed NoSQL database service
2. ✅ Provides consistent, single-digit millisecond latency
3. ✅ Automatically scales to handle any amount of traffic
4. ✅ Ideal for serverless applications and microservices
5. ✅ Pay-per-use pricing model (on-demand or provisioned)
6. ✅ No servers to manage, AWS handles everything
7. ✅ Built-in security, backup, and monitoring

**When to Use DynamoDB:**
- Applications requiring consistent low latency
- Serverless and microservices architectures
- Applications with predictable access patterns
- Need for automatic scaling
- Simple key-based data access

**When NOT to Use DynamoDB:**
- Complex queries with multiple joins
- Heavy analytical workloads
- Applications requiring complex transactions
- Unpredictable or ad-hoc query patterns

**Next Steps:**

- **[Core Concepts](./02-core-concepts.md)** - Learn about tables, items, attributes, and data types
- **[Primary Keys](./03-primary-keys.md)** - Understand partition keys and sort keys
- **[Querying and Scanning](./06-querying-and-scanning.md)** - Learn how to retrieve data

---

## Common Pitfalls

### Pitfall 1: Treating DynamoDB Like SQL

```go
// ❌ Bad: Trying to do SQL-like operations
// SELECT * FROM users WHERE age > 25 AND city = 'NYC'
// This won't work directly in DynamoDB

// ✅ Good: Design for DynamoDB access patterns
// Use GSI on city, then filter by age in application
```

### Pitfall 2: Ignoring Access Patterns

```go
// ❌ Bad: Creating table without thinking about queries
// Will need to scan entire table for simple queries

// ✅ Good: Design table based on access patterns
// Know your queries before creating table structure
```

### Pitfall 3: Not Understanding Costs

```go
// ❌ Bad: Scanning large tables frequently
// Can get expensive quickly

// ✅ Good: Use Query instead of Scan
// Query uses indexes and is much more efficient
```

---

## Exercises

1. **Setup**: Install AWS SDK for Go v2 and configure credentials
2. **Create Table**: Use AWS Console or CLI to create a simple table
3. **Hello World**: Write a Go program that puts and gets an item
4. **List Tables**: Write a program to list all your DynamoDB tables
5. **Experiment**: Try creating items with different data types


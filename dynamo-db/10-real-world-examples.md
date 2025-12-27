# DynamoDB: Real-World Examples

## Table of Contents
- [User Authentication System](#user-authentication-system)
- [E-Commerce Order Management](#e-commerce-order-management)
- [Real-Time Analytics Dashboard](#real-time-analytics-dashboard)
- [Multi-Tenant SaaS Application](#multi-tenant-saas-application)
- [Integration with Go Microservices](#integration-with-go-microservices)
- [Testing Strategies](#testing-strategies)
- [Migration Patterns](#migration-patterns)
- [Common Pitfalls and Solutions](#common-pitfalls-and-solutions)
- [Summary](#summary)

---

## User Authentication System

### Schema Design

```go
// Table: Users
type User struct {
    UserID       string    `dynamodbav:"user_id"`        // Partition key
    Email        string    `dynamodbav:"email"`
    Username     string    `dynamodbav:"username"`
    PasswordHash string    `dynamodbav:"password_hash"`
    CreatedAt    time.Time `dynamodbav:"created_at"`
    LastLogin    time.Time `dynamodbav:"last_login,omitempty"`
    IsActive     bool      `dynamodbav:"is_active"`
}

// GSI: EmailIndex
// Partition Key: email

// Table: Sessions
type Session struct {
    SessionID string    `dynamodbav:"session_id"`  // Partition key
    UserID    string    `dynamodbav:"user_id"`
    TTL       int64     `dynamodbav:"ttl"`         // 24 hours
    CreatedAt time.Time `dynamodbav:"created_at"`
    IPAddress string    `dynamodbav:"ip_address"`
}
```

### Implementation

```go
package auth

import (
    "context"
    "crypto/rand"
    "encoding/hex"
    "time"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
    "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
    "golang.org/x/crypto/bcrypt"
)

type AuthService struct {
    client    *dynamodb.Client
    userTable string
    sessionTable string
}

func NewAuthService(client *dynamodb.Client) *AuthService {
    return &AuthService{
        client:       client,
        userTable:    "Users",
        sessionTable: "Sessions",
    }
}

// Register new user
func (s *AuthService) Register(ctx context.Context, email, username, password string) (*User, error) {
    // Check if user exists
    existing, _ := s.GetUserByEmail(ctx, email)
    if existing != nil {
        return nil, fmt.Errorf("user already exists")
    }

    // Hash password
    hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }

    // Create user
    user := User{
        UserID:       generateUUID(),
        Email:        email,
        Username:     username,
        PasswordHash: string(hash),
        CreatedAt:    time.Now(),
        IsActive:     true,
    }

    item, _ := attributevalue.MarshalMap(user)
    _, err = s.client.PutItem(ctx, &dynamodb.PutItemInput{
        TableName:           aws.String(s.userTable),
        Item:                 item,
        ConditionExpression: aws.String("attribute_not_exists(user_id)"),
    })

    if err != nil {
        return nil, err
    }

    return &user, nil
}

// Login user
func (s *AuthService) Login(ctx context.Context, email, password string) (*Session, error) {
    // Get user by email
    user, err := s.GetUserByEmail(ctx, email)
    if err != nil {
        return nil, fmt.Errorf("invalid credentials")
    }

    // Verify password
    err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
    if err != nil {
        return nil, fmt.Errorf("invalid credentials")
    }

    // Create session
    sessionID := generateSessionID()
    session := Session{
        SessionID: sessionID,
        UserID:    user.UserID,
        TTL:       time.Now().Add(24 * time.Hour).Unix(),
        CreatedAt: time.Now(),
    }

    item, _ := attributevalue.MarshalMap(session)
    _, err = s.client.PutItem(ctx, &dynamodb.PutItemInput{
        TableName: aws.String(s.sessionTable),
        Item:       item,
    })

    if err != nil {
        return nil, err
    }

    // Update last login
    s.updateLastLogin(ctx, user.UserID)

    return &session, nil
}

// Get user by email (using GSI)
func (s *AuthService) GetUserByEmail(ctx context.Context, email string) (*User, error) {
    result, err := s.client.Query(ctx, &dynamodb.QueryInput{
        TableName:              aws.String(s.userTable),
        IndexName:               aws.String("EmailIndex"),
        KeyConditionExpression: aws.String("email = :email"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":email": &types.AttributeValueMemberS{Value: email},
        },
        Limit: aws.Int32(1),
    })

    if err != nil {
        return nil, err
    }

    if len(result.Items) == 0 {
        return nil, fmt.Errorf("user not found")
    }

    var user User
    attributevalue.UnmarshalMap(result.Items[0], &user)
    return &user, nil
}

func generateSessionID() string {
    bytes := make([]byte, 32)
    rand.Read(bytes)
    return hex.EncodeToString(bytes)
}

func generateUUID() string {
    // Use proper UUID library in production
    bytes := make([]byte, 16)
    rand.Read(bytes)
    return hex.EncodeToString(bytes)
}
```

---

## E-Commerce Order Management

### Schema Design

```go
// Table: Orders
type Order struct {
    UserID      string    `dynamodbav:"user_id"`       // Partition key
    OrderID     string    `dynamodbav:"order_id"`      // Sort key
    OrderDate   string    `dynamodbav:"order_date"`    // ISO format
    Status      string    `dynamodbav:"status"`       // pending, processing, shipped, delivered
    TotalAmount float64   `dynamodbav:"total_amount"`
    Items       []OrderItem `dynamodbav:"items"`
    ShippingAddress Address `dynamodbav:"shipping_address"`
}

type OrderItem struct {
    ProductID string  `dynamodbav:"product_id"`
    Quantity  int     `dynamodbav:"quantity"`
    Price     float64 `dynamodbav:"price"`
}

// GSI: StatusIndex
// Partition Key: status
// Sort Key: order_date

// Table: OrderItems (alternative: store in Orders table)
type OrderItemEntity struct {
    OrderID   string `dynamodbav:"order_id"`   // Partition key
    ItemID    string `dynamodbav:"item_id"`    // Sort key
    ProductID string `dynamodbav:"product_id"`
    Quantity  int     `dynamodbav:"quantity"`
    Price     float64 `dynamodbav:"price"`
}
```

### Implementation

```go
type OrderService struct {
    client    *dynamodb.Client
    orderTable string
}

func (s *OrderService) CreateOrder(ctx context.Context, userID string, items []OrderItem, address Address) (*Order, error) {
    orderID := generateOrderID()
    orderDate := time.Now().Format(time.RFC3339)
    
    // Calculate total
    total := 0.0
    for _, item := range items {
        total += item.Price * float64(item.Quantity)
    }

    order := Order{
        UserID:        userID,
        OrderID:       orderID,
        OrderDate:     orderDate,
        Status:        "pending",
        TotalAmount:   total,
        Items:         items,
        ShippingAddress: address,
    }

    item, _ := attributevalue.MarshalMap(order)
    _, err := s.client.PutItem(ctx, &dynamodb.PutItemInput{
        TableName: aws.String(s.orderTable),
        Item:       item,
    })

    if err != nil {
        return nil, err
    }

    return &order, nil
}

func (s *OrderService) GetUserOrders(ctx context.Context, userID string) ([]Order, error) {
    result, err := s.client.Query(ctx, &dynamodb.QueryInput{
        TableName:              aws.String(s.orderTable),
        KeyConditionExpression: aws.String("user_id = :user_id"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":user_id": &types.AttributeValueMemberS{Value: userID},
        },
        ScanIndexForward: aws.Bool(false), // Newest first
    })

    if err != nil {
        return nil, err
    }

    var orders []Order
    for _, item := range result.Items {
        var order Order
        attributevalue.UnmarshalMap(item, &order)
        orders = append(orders, order)
    }

    return orders, nil
}

func (s *OrderService) GetOrdersByStatus(ctx context.Context, status string) ([]Order, error) {
    result, err := s.client.Query(ctx, &dynamodb.QueryInput{
        TableName:              aws.String(s.orderTable),
        IndexName:               aws.String("StatusIndex"),
        KeyConditionExpression: aws.String("status = :status"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":status": &types.AttributeValueMemberS{Value: status},
        },
    })

    // ...
}
```

---

## Real-Time Analytics Dashboard

### Schema Design

```go
// Table: Metrics
type Metric struct {
    MetricID   string  `dynamodbav:"metric_id"`   // Partition key: "metric#date#shard"
    Timestamp  string  `dynamodbav:"timestamp"`   // Sort key: ISO format
    Value      float64 `dynamodbav:"value"`
    Tags       map[string]string `dynamodbav:"tags"`
}

// Sharding strategy to avoid hot partitions
func getMetricPartitionKey(metricName string, date time.Time) string {
    shard := date.YearDay() % 10  // 10 shards
    dateStr := date.Format("2006-01-02")
    return fmt.Sprintf("%s#%s#shard-%d", metricName, dateStr, shard)
}
```

### Implementation

```go
type AnalyticsService struct {
    client    *dynamodb.Client
    metricTable string
}

func (s *AnalyticsService) RecordMetric(ctx context.Context, metricName string, value float64, tags map[string]string) error {
    now := time.Now()
    partitionKey := getMetricPartitionKey(metricName, now)
    timestamp := now.Format(time.RFC3339)

    metric := Metric{
        MetricID:  partitionKey,
        Timestamp: timestamp,
        Value:     value,
        Tags:      tags,
    }

    item, _ := attributevalue.MarshalMap(metric)
    _, err := s.client.PutItem(ctx, &dynamodb.PutItemInput{
        TableName: aws.String(s.metricTable),
        Item:       item,
    })

    return err
}

func (s *AnalyticsService) GetMetrics(ctx context.Context, metricName string, startTime, endTime time.Time) ([]Metric, error) {
    // Query all shards in parallel
    var allMetrics []Metric
    var wg sync.WaitGroup
    var mu sync.Mutex

    for shard := 0; shard < 10; shard++ {
        wg.Add(1)
        go func(s int) {
            defer wg.Done()
            
            dateStr := startTime.Format("2006-01-02")
            partitionKey := fmt.Sprintf("%s#%s#shard-%d", metricName, dateStr, s)
            
            result, err := s.client.Query(ctx, &dynamodb.QueryInput{
                TableName:              aws.String(s.metricTable),
                KeyConditionExpression: aws.String("metric_id = :id AND timestamp BETWEEN :start AND :end"),
                ExpressionAttributeValues: map[string]types.AttributeValue{
                    ":id":    &types.AttributeValueMemberS{Value: partitionKey},
                    ":start": &types.AttributeValueMemberS{Value: startTime.Format(time.RFC3339)},
                    ":end":   &types.AttributeValueMemberS{Value: endTime.Format(time.RFC3339)},
                },
            })

            if err != nil {
                return
            }

            mu.Lock()
            for _, item := range result.Items {
                var metric Metric
                if err := attributevalue.UnmarshalMap(item, &metric); err == nil {
                    allMetrics = append(allMetrics, metric)
                }
            }
            mu.Unlock()
        }(shard)
    }

    wg.Wait()
    return allMetrics, nil
}
```

---

## Multi-Tenant SaaS Application

### Schema Design

```go
// Single-table design for multi-tenant
type TenantItem struct {
    PK          string `dynamodbav:"pk"`           // Partition key
    SK          string `dynamodbav:"sk"`           // Sort key
    EntityType  string `dynamodbav:"entity_type"`  // TENANT, USER, RESOURCE
    TenantID    string `dynamodbav:"tenant_id"`
    UserID      string `dynamodbav:"user_id,omitempty"`
    ResourceID  string `dynamodbav:"resource_id,omitempty"`
    Data        map[string]interface{} `dynamodbav:"data"`
}

// Key patterns:
// Tenant:     PK = "TENANT#tenant-123", SK = "METADATA"
// User:       PK = "TENANT#tenant-123", SK = "USER#user-456"
// Resource:   PK = "TENANT#tenant-123", SK = "RESOURCE#resource-789"
```

### Implementation

```go
type TenantService struct {
    client    *dynamodb.Client
    tableName string
}

func (s *TenantService) GetTenantUsers(ctx context.Context, tenantID string) ([]User, error) {
    result, err := s.client.Query(ctx, &dynamodb.QueryInput{
        TableName:              aws.String(s.tableName),
        KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :prefix)"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":pk":     &types.AttributeValueMemberS{Value: fmt.Sprintf("TENANT#%s", tenantID)},
            ":prefix": &types.AttributeValueMemberS{Value: "USER#"},
        },
    })

    // ...
}
```

---

## Integration with Go Microservices

### Service Structure

```go
// Internal structure
type DynamoDBRepository struct {
    client    *dynamodb.Client
    tableName string
}

func NewDynamoDBRepository(cfg aws.Config, tableName string) *DynamoDBRepository {
    return &DynamoDBRepository{
        client:    dynamodb.NewFromConfig(cfg),
        tableName: tableName,
    }
}

// HTTP Handler integration
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
    userID := r.URL.Query().Get("id")
    
    user, err := h.repo.GetUser(r.Context(), userID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusNotFound)
        return
    }

    json.NewEncoder(w).Encode(user)
}
```

---

## Testing Strategies

### DynamoDB Local

```go
// Use DynamoDB Local for testing
func setupTestClient() *dynamodb.Client {
    cfg, _ := config.LoadDefaultConfig(context.TODO(),
        config.WithRegion("us-east-1"),
        config.WithEndpointResolver(aws.EndpointResolverFunc(
            func(service, region string) (aws.Endpoint, error) {
                return aws.Endpoint{
                    URL: "http://localhost:8000",
                }, nil
            },
        )),
        config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
            "dummy", "dummy", "",
        )),
    )

    return dynamodb.NewFromConfig(cfg)
}

// Create test table
func createTestTable(client *dynamodb.Client) error {
    _, err := client.CreateTable(context.TODO(), &dynamodb.CreateTableInput{
        TableName: aws.String("TestUsers"),
        KeySchema: []types.KeySchemaElement{
            {AttributeName: aws.String("user_id"), KeyType: types.KeyTypeHash},
        },
        AttributeDefinitions: []types.AttributeDefinition{
            {AttributeName: aws.String("user_id"), AttributeType: types.ScalarAttributeTypeS},
        },
        BillingMode: types.BillingModePayPerRequest,
    })
    return err
}
```

---

## Migration Patterns

### From SQL to DynamoDB

```go
// SQL Table:
// CREATE TABLE users (
//     id SERIAL PRIMARY KEY,
//     email VARCHAR(255) UNIQUE,
//     username VARCHAR(50),
//     created_at TIMESTAMP
// );

// DynamoDB equivalent:
type User struct {
    UserID   string    `dynamodbav:"user_id"`   // Partition key (replaces id)
    Email    string    `dynamodbav:"email"`     // GSI for unique lookup
    Username string    `dynamodbav:"username"`
    CreatedAt time.Time `dynamodbav:"created_at"`
}

// Migration steps:
// 1. Export SQL data
// 2. Transform to DynamoDB format
// 3. Import to DynamoDB
// 4. Update application code
// 5. Test thoroughly
// 6. Switch traffic
```

---

## Common Pitfalls and Solutions

### Pitfall 1: Hot Partitions

```go
// ❌ Problem: All items in same partition
// Solution: Add sharding to partition key

// Bad
partitionKey := "metric-001"

// Good
partitionKey := fmt.Sprintf("metric-001#shard-%d", shard)
```

### Pitfall 2: Item Size Limits

```go
// ❌ Problem: Item exceeds 400KB
// Solution: Store large data in S3, reference in DynamoDB

type Document struct {
    DocumentID string `dynamodbav:"document_id"`
    S3URL      string `dynamodbav:"s3_url"`  // Store in S3
    Metadata   map[string]string `dynamodbav:"metadata"`
}
```

### Pitfall 3: Too Many Scans

```go
// ❌ Problem: Using Scan for queries
// Solution: Create GSI and use Query

// Bad
result, _ := client.Scan(ctx, &dynamodb.ScanInput{
    FilterExpression: aws.String("email = :email"),
})

// Good
result, _ := client.Query(ctx, &dynamodb.QueryInput{
    IndexName: aws.String("EmailIndex"),
    KeyConditionExpression: aws.String("email = :email"),
})
```

---

## Summary

**Key Takeaways:**

1. ✅ **Design for access patterns** first
2. ✅ **Use single-table design** for complex relationships
3. ✅ **Shard partition keys** to avoid hot partitions
4. ✅ **Use GSIs** for alternative access patterns
5. ✅ **Test with DynamoDB Local**
6. ✅ **Handle errors** and implement retries
7. ✅ **Monitor performance** and costs

**Best Practices:**

- Design keys based on queries
- Use TTL for temporary data
- Batch operations when possible
- Use eventually consistent reads
- Monitor CloudWatch metrics
- Implement proper error handling

**Next Steps:**

- Review your use case
- Design schema based on access patterns
- Implement and test
- Monitor and optimize

---

## Exercises

1. **Build Auth System**: Implement complete authentication system
2. **E-Commerce**: Build order management system
3. **Analytics**: Create real-time metrics dashboard
4. **Multi-Tenant**: Design multi-tenant application
5. **Testing**: Set up DynamoDB Local and write tests


# DynamoDB: Core Concepts

## Table of Contents
- [Tables, Items, and Attributes](#tables-items-and-attributes)
- [DynamoDB Data Types](#dynamodb-data-types)
- [Attribute Names and Values](#attribute-names-and-values)
- [Item Size Limits](#item-size-limits)
- [Basic Operations](#basic-operations)
- [Go SDK Setup](#go-sdk-setup)
- [Code Examples](#code-examples)
- [Summary](#summary)

---

## Tables, Items, and Attributes

### Tables

A **table** is a collection of items. Think of it like a table in a relational database, but without a fixed schema.

```go
// Table structure
// Table Name: Users
// Primary Key: user_id (String)

type User struct {
    UserID   string `dynamodbav:"user_id"`   // Primary key
    Email    string `dynamodbav:"email"`
    Username string `dynamodbav:"username"`
    Age      int    `dynamodbav:"age"`
}
```

### Items

An **item** is a collection of attributes. Each item is uniquely identified by its primary key. Think of items as rows in a relational database.

```go
// Example item
user := User{
    UserID:   "user-123",
    Email:    "john@example.com",
    Username: "johndoe",
    Age:      30,
}
```

### Attributes

An **attribute** is a fundamental data element. Each attribute has a name and a value. Think of attributes as columns in a relational database.

```go
// Item with multiple attributes
item := map[string]types.AttributeValue{
    "user_id":  &types.AttributeValueMemberS{Value: "user-123"},
    "email":    &types.AttributeValueMemberS{Value: "john@example.com"},
    "username": &types.AttributeValueMemberS{Value: "johndoe"},
    "age":      &types.AttributeValueMemberN{Value: "30"},
}
```

### Table Structure Visualization

```
Table: Users
┌──────────┬──────────────┬──────────┬─────┐
│ user_id  │ email        │ username │ age │
├──────────┼──────────────┼──────────┼─────┤
│ user-123 │ john@...     │ johndoe  │ 30  │
│ user-456 │ jane@...     │ janedoe  │ 25  │
│ user-789 │ bob@...      │ bobsmith │ 35  │
└──────────┴──────────────┴──────────┴─────┘
```

---

## DynamoDB Data Types

DynamoDB supports the following data types:

### Scalar Types

#### 1. String (S)

```go
// String attribute
"name": &types.AttributeValueMemberS{Value: "John Doe"}

// In Go struct
type Person struct {
    Name string `dynamodbav:"name"`
}
```

#### 2. Number (N)

```go
// Number attribute (stored as string)
"age": &types.AttributeValueMemberN{Value: "30"}

// In Go struct
type Person struct {
    Age int `dynamodbav:"age"`
}

// Float example
type Product struct {
    Price float64 `dynamodbav:"price"`
}
```

#### 3. Binary (B)

```go
// Binary attribute
"image": &types.AttributeValueMemberB{Value: []byte{0x89, 0x50, 0x4E, 0x47}}

// In Go struct
type Document struct {
    ImageData []byte `dynamodbav:"image"`
}
```

#### 4. Boolean (BOOL)

```go
// Boolean attribute
"is_active": &types.AttributeValueMemberBOOL{Value: true}

// In Go struct
type User struct {
    IsActive bool `dynamodbav:"is_active"`
}
```

#### 5. Null (NULL)

```go
// Null attribute
"optional_field": &types.AttributeValueMemberNULL{Value: true}

// In Go struct (use pointer for optional fields)
type User struct {
    OptionalField *string `dynamodbav:"optional_field,omitempty"`
}
```

### Document Types

#### 6. List (L)

```go
// List attribute
"tags": &types.AttributeValueMemberL{
    Value: []types.AttributeValue{
        &types.AttributeValueMemberS{Value: "golang"},
        &types.AttributeValueMemberS{Value: "aws"},
        &types.AttributeValueMemberS{Value: "dynamodb"},
    },
}

// In Go struct
type Article struct {
    Tags []string `dynamodbav:"tags"`
}

// List of complex objects
type Order struct {
    Items []OrderItem `dynamodbav:"items"`
}

type OrderItem struct {
    ProductID string  `dynamodbav:"product_id"`
    Quantity  int     `dynamodbav:"quantity"`
    Price     float64 `dynamodbav:"price"`
}
```

#### 7. Map (M)

```go
// Map attribute
"address": &types.AttributeValueMemberM{
    Value: map[string]types.AttributeValue{
        "street":  &types.AttributeValueMemberS{Value: "123 Main St"},
        "city":    &types.AttributeValueMemberS{Value: "New York"},
        "zipcode": &types.AttributeValueMemberS{Value: "10001"},
    },
}

// In Go struct
type User struct {
    Address Address `dynamodbav:"address"`
}

type Address struct {
    Street  string `dynamodbav:"street"`
    City    string `dynamodbav:"city"`
    ZipCode string `dynamodbav:"zipcode"`
}
```

### Set Types

#### 8. String Set (SS)

```go
// String set attribute (unique strings)
"skills": &types.AttributeValueMemberSS{
    Value: []string{"golang", "python", "javascript"},
}

// In Go struct
type Developer struct {
    Skills []string `dynamodbav:"skills"`
}
```

#### 9. Number Set (NS)

```go
// Number set attribute (unique numbers)
"scores": &types.AttributeValueMemberNS{
    Value: []string{"95", "87", "92"},
}

// In Go struct
type Student struct {
    Scores []int `dynamodbav:"scores"`
}
```

#### 10. Binary Set (BS)

```go
// Binary set attribute (unique binary values)
"fingerprints": &types.AttributeValueMemberBS{
    Value: [][]byte{
        []byte{0x01, 0x02, 0x03},
        []byte{0x04, 0x05, 0x06},
    },
}
```

### Complete Example

```go
package main

import (
    "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type UserProfile struct {
    // Scalar types
    UserID    string  `dynamodbav:"user_id"`
    Email     string  `dynamodbav:"email"`
    Age       int     `dynamodbav:"age"`
    Balance   float64 `dynamodbav:"balance"`
    IsActive  bool    `dynamodbav:"is_active"`
    Avatar    []byte  `dynamodbav:"avatar"`
    Bio       *string `dynamodbav:"bio,omitempty"` // Optional field
    
    // Document types
    Address   Address `dynamodbav:"address"`       // Map
    Tags      []string `dynamodbav:"tags"`        // List
    Skills    []string `dynamodbav:"skills"`       // String Set
    Scores    []int    `dynamodbav:"scores"`      // Number Set
    
    // Nested structures
    Preferences Preferences `dynamodbav:"preferences"`
}

type Address struct {
    Street  string `dynamodbav:"street"`
    City    string `dynamodbav:"city"`
    ZipCode string `dynamodbav:"zipcode"`
}

type Preferences struct {
    Theme        string   `dynamodbav:"theme"`
    Notifications []string `dynamodbav:"notifications"`
}
```

---

## Attribute Names and Values

### Attribute Names

- **Case-sensitive**: `user_id` ≠ `User_ID`
- **Can contain**: Letters, numbers, underscores, dots, hyphens
- **Best practice**: Use lowercase with underscores (snake_case)

```go
// ✅ Good attribute names
type User struct {
    UserID      string `dynamodbav:"user_id"`
    Email       string `dynamodbav:"email"`
    CreatedAt  string `dynamodbav:"created_at"`
    IsActive    bool   `dynamodbav:"is_active"`
}

// ❌ Avoid
type User struct {
    UserID string `dynamodbav:"UserId"`      // Inconsistent
    Email  string `dynamodbav:"e-mail"`      // Hyphen can be confusing
}
```

### Attribute Values

- **Must match data type**: String values for String type
- **Size limits**: See item size limits below
- **Encoding**: UTF-8 for strings

```go
// Valid attribute values
item := map[string]types.AttributeValue{
    "name":    &types.AttributeValueMemberS{Value: "John Doe"},           // ✅
    "age":     &types.AttributeValueMemberN{Value: "30"},                  // ✅
    "active":  &types.AttributeValueMemberBOOL{Value: true},              // ✅
    "tags":    &types.AttributeValueMemberSS{Value: []string{"tag1"}},     // ✅
}

// Invalid (will cause errors)
item := map[string]types.AttributeValue{
    "age": &types.AttributeValueMemberN{Value: 30},  // ❌ Must be string "30"
    "tags": &types.AttributeValueMemberSS{Value: []string{}}, // ❌ Empty set
}
```

---

## Item Size Limits

### Size Constraints

1. **Item size**: Maximum 400 KB
2. **Attribute name**: No explicit limit, but counts toward item size
3. **Attribute value**: Counts toward 400 KB limit
4. **Number of attributes**: No explicit limit, but counts toward item size

### Calculating Item Size

```go
// Item size calculation
// - Attribute names: UTF-8 encoded bytes
// - Attribute values: Actual data size
// - Overhead: ~100 bytes per item

func calculateItemSize(item map[string]types.AttributeValue) int {
    size := 0
    
    for name, value := range item {
        // Attribute name size
        size += len(name)
        
        // Attribute value size
        switch v := value.(type) {
        case *types.AttributeValueMemberS:
            size += len(v.Value)
        case *types.AttributeValueMemberN:
            size += len(v.Value)
        case *types.AttributeValueMemberB:
            size += len(v.Value)
        // ... handle other types
        }
    }
    
    return size
}
```

### Best Practices

```go
// ✅ Good: Keep items small
type User struct {
    UserID   string `dynamodbav:"user_id"`
    Email    string `dynamodbav:"email"`
    Username string `dynamodbav:"username"`
}

// ❌ Bad: Large items
type User struct {
    UserID      string `dynamodbav:"user_id"`
    Email       string `dynamodbav:"email"`
    LargeData   string `dynamodbav:"large_data"` // 500KB string - exceeds limit!
}

// ✅ Good: Store large data elsewhere
type User struct {
    UserID    string `dynamodbav:"user_id"`
    Email     string `dynamodbav:"email"`
    AvatarURL string `dynamodbav:"avatar_url"` // Store in S3, reference URL
}
```

---

## Basic Operations

### 1. PutItem - Create or Replace Item

```go
func putItem(client *dynamodb.Client, tableName string, user User) error {
    item, err := attributevalue.MarshalMap(user)
    if err != nil {
        return fmt.Errorf("failed to marshal user: %w", err)
    }

    _, err = client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName: aws.String(tableName),
        Item:      item,
    })
    
    if err != nil {
        return fmt.Errorf("failed to put item: %w", err)
    }
    
    return nil
}
```

### 2. GetItem - Retrieve Item by Primary Key

```go
func getItem(client *dynamodb.Client, tableName string, userID string) (*User, error) {
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName: aws.String(tableName),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    
    if err != nil {
        return nil, fmt.Errorf("failed to get item: %w", err)
    }
    
    if result.Item == nil {
        return nil, fmt.Errorf("user not found")
    }
    
    var user User
    err = attributevalue.UnmarshalMap(result.Item, &user)
    if err != nil {
        return nil, fmt.Errorf("failed to unmarshal user: %w", err)
    }
    
    return &user, nil
}
```

### 3. UpdateItem - Modify Existing Item

```go
func updateItem(client *dynamodb.Client, tableName string, userID string, updates map[string]interface{}) error {
    // Build update expression
    updateExpr := "SET "
    exprAttrNames := make(map[string]string)
    exprAttrValues := make(map[string]types.AttributeValue)
    
    i := 0
    for key, value := range updates {
        placeholder := fmt.Sprintf("#attr%d", i)
        valuePlaceholder := fmt.Sprintf(":val%d", i)
        
        updateExpr += fmt.Sprintf("%s = %s, ", placeholder, valuePlaceholder)
        exprAttrNames[placeholder] = key
        
        // Convert value to AttributeValue
        switch v := value.(type) {
        case string:
            exprAttrValues[valuePlaceholder] = &types.AttributeValueMemberS{Value: v}
        case int:
            exprAttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", v)}
        case bool:
            exprAttrValues[valuePlaceholder] = &types.AttributeValueMemberBOOL{Value: v}
        }
        i++
    }
    
    // Remove trailing comma
    updateExpr = strings.TrimSuffix(updateExpr, ", ")
    
    _, err := client.UpdateItem(context.TODO(), &dynamodb.UpdateItemInput{
        TableName: aws.String(tableName),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: userID},
        },
        UpdateExpression:          aws.String(updateExpr),
        ExpressionAttributeNames:  exprAttrNames,
        ExpressionAttributeValues: exprAttrValues,
    })
    
    return err
}
```

### 4. DeleteItem - Remove Item

```go
func deleteItem(client *dynamodb.Client, tableName string, userID string) error {
    _, err := client.DeleteItem(context.TODO(), &dynamodb.DeleteItemInput{
        TableName: aws.String(tableName),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: userID},
        },
    })
    
    return err
}
```

---

## Go SDK Setup

### Installation

```bash
go get github.com/aws/aws-sdk-go-v2/config
go get github.com/aws/aws-sdk-go-v2/service/dynamodb
go get github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue
```

### Basic Client Setup

```go
package main

import (
    "context"
    "log"

    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
    // Load AWS configuration
    cfg, err := config.LoadDefaultConfig(context.TODO())
    if err != nil {
        log.Fatalf("unable to load SDK config, %v", err)
    }

    // Create DynamoDB client
    client := dynamodb.NewFromConfig(cfg)
    
    // Use client for operations
    // ...
}
```

### Configuration Options

```go
// Custom region
cfg, err := config.LoadDefaultConfig(context.TODO(),
    config.WithRegion("us-west-2"),
)

// Custom credentials
cfg, err := config.LoadDefaultConfig(context.TODO(),
    config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
        "ACCESS_KEY",
        "SECRET_KEY",
        "",
    )),
)

// Local DynamoDB
cfg, err := config.LoadDefaultConfig(context.TODO(),
    config.WithRegion("us-east-1"),
    config.WithEndpointResolver(aws.EndpointResolverFunc(
        func(service, region string) (aws.Endpoint, error) {
            return aws.Endpoint{URL: "http://localhost:8000"}, nil
        },
    )),
    config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
        "dummy", "dummy", "",
    )),
)
```

---

## Code Examples

### Complete CRUD Example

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
    Age      int    `dynamodbav:"age"`
}

func main() {
    cfg, err := config.LoadDefaultConfig(context.TODO())
    if err != nil {
        log.Fatalf("unable to load SDK config, %v", err)
    }

    client := dynamodb.NewFromConfig(cfg)
    tableName := "Users"

    // Create user
    user := User{
        UserID:   "user-123",
        Email:    "john@example.com",
        Username: "johndoe",
        Age:      30,
    }

    // PutItem - Create
    item, _ := attributevalue.MarshalMap(user)
    _, err = client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName: aws.String(tableName),
        Item:       item,
    })
    if err != nil {
        log.Fatalf("failed to put item, %v", err)
    }
    fmt.Println("User created")

    // GetItem - Read
    result, err := client.GetItem(context.TODO(), &dynamodb.GetItemInput{
        TableName: aws.String(tableName),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: "user-123"},
        },
    })
    if err != nil {
        log.Fatalf("failed to get item, %v", err)
    }

    var retrievedUser User
    attributevalue.UnmarshalMap(result.Item, &retrievedUser)
    fmt.Printf("Retrieved user: %+v\n", retrievedUser)

    // UpdateItem - Update
    _, err = client.UpdateItem(context.TODO(), &dynamodb.UpdateItemInput{
        TableName: aws.String(tableName),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: "user-123"},
        },
        UpdateExpression: aws.String("SET age = :age"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":age": &types.AttributeValueMemberN{Value: "31"},
        },
    })
    if err != nil {
        log.Fatalf("failed to update item, %v", err)
    }
    fmt.Println("User updated")

    // DeleteItem - Delete
    _, err = client.DeleteItem(context.TODO(), &dynamodb.DeleteItemInput{
        TableName: aws.String(tableName),
        Key: map[string]types.AttributeValue{
            "user_id": &types.AttributeValueMemberS{Value: "user-123"},
        },
    })
    if err != nil {
        log.Fatalf("failed to delete item, %v", err)
    }
    fmt.Println("User deleted")
}
```

### Working with Complex Types

```go
type Product struct {
    ProductID string            `dynamodbav:"product_id"`
    Name      string            `dynamodbav:"name"`
    Price     float64           `dynamodbav:"price"`
    Tags      []string          `dynamodbav:"tags"`           // List
    Metadata  map[string]string `dynamodbav:"metadata"`        // Map
    Reviews   []Review           `dynamodbav:"reviews"`         // List of maps
}

type Review struct {
    UserID  string  `dynamodbav:"user_id"`
    Rating  int     `dynamodbav:"rating"`
    Comment string  `dynamodbav:"comment"`
    Date    string  `dynamodbav:"date"`
}

func createProduct(client *dynamodb.Client, product Product) error {
    item, err := attributevalue.MarshalMap(product)
    if err != nil {
        return err
    }

    _, err = client.PutItem(context.TODO(), &dynamodb.PutItemInput{
        TableName: aws.String("Products"),
        Item:       item,
    })
    
    return err
}
```

---

## Summary

**Key Takeaways:**

1. ✅ **Tables** contain **items**, which contain **attributes**
2. ✅ DynamoDB supports 10 data types (scalar, document, set)
3. ✅ Items have a maximum size of 400 KB
4. ✅ Basic operations: PutItem, GetItem, UpdateItem, DeleteItem
5. ✅ Use `attributevalue` package for Go struct conversion
6. ✅ Attribute names are case-sensitive
7. ✅ Numbers are stored as strings in DynamoDB

**Data Type Summary:**

| Type | Go Type | DynamoDB Type |
|------|---------|---------------|
| String | `string` | S |
| Number | `int`, `float64` | N |
| Binary | `[]byte` | B |
| Boolean | `bool` | BOOL |
| Null | `*T` (pointer) | NULL |
| List | `[]T` | L |
| Map | `struct` | M |
| String Set | `[]string` | SS |
| Number Set | `[]int` | NS |
| Binary Set | `[][]byte` | BS |

**Next Steps:**

- **[Primary Keys](./03-primary-keys.md)** - Learn about partition keys and sort keys
- **[Querying and Scanning](./06-querying-and-scanning.md)** - Learn how to query data
- **[Global Secondary Indexes](./04-global-secondary-indexes.md)** - Create alternative access patterns

---

## Common Pitfalls

### Pitfall 1: Number Type Confusion

```go
// ❌ Bad: Passing number directly
item["age"] = 30  // Wrong type

// ✅ Good: Use AttributeValueMemberN with string
item["age"] = &types.AttributeValueMemberN{Value: "30"}

// ✅ Better: Use attributevalue.MarshalMap
type User struct {
    Age int `dynamodbav:"age"`
}
item, _ := attributevalue.MarshalMap(user)
```

### Pitfall 2: Empty Sets

```go
// ❌ Bad: Empty set causes error
tags := []string{}  // Empty set not allowed

// ✅ Good: Use nil or omit empty sets
var tags []string  // nil is fine
// Or use omitempty tag
type User struct {
    Tags []string `dynamodbav:"tags,omitempty"`
}
```

### Pitfall 3: Item Size Limits

```go
// ❌ Bad: Large item exceeds 400KB limit
type Document struct {
    Content string `dynamodbav:"content"` // 500KB string
}

// ✅ Good: Store large data elsewhere
type Document struct {
    DocumentID string `dynamodbav:"document_id"`
    S3URL      string `dynamodbav:"s3_url"` // Store in S3
}
```

---

## Exercises

1. **Create Struct**: Define a struct with all DynamoDB data types
2. **PutItem**: Write a function to create items with different data types
3. **GetItem**: Write a function to retrieve and unmarshal items
4. **UpdateItem**: Practice updating nested attributes (maps, lists)
5. **Error Handling**: Add proper error handling to all operations


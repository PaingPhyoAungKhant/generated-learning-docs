# Channels: Introduction

## Table of Contents
- [What are Channels?](#what-are-channels)
- [Creating Channels](#creating-channels)
- [Sending and Receiving](#sending-and-receiving)
- [Channel Types](#channel-types)
- [Channel Directions](#channel-directions)
- [Closing Channels](#closing-channels)
- [Basic Examples](#basic-examples)

---

## What are Channels?

A **channel** is a typed conduit through which you can send and receive values with the channel operator `<-`. Channels allow goroutines to communicate and synchronize.

### Key Characteristics

- **Type-safe**: Channels are typed (e.g., `chan int`)
- **Synchronous**: Unbuffered channels block until sender/receiver ready
- **Thread-safe**: Safe for concurrent use
- **First-class**: Can be passed as arguments, returned, stored

### Simple Example

```go
package main

import "fmt"

func main() {
    // Create a channel
    ch := make(chan string)
    
    // Send in goroutine
    go func() {
        ch <- "Hello, World!"
    }()
    
    // Receive in main goroutine
    message := <-ch
    fmt.Println(message)
    
    // Output: Hello, World!
}
```

### Why Channels?

**Problem without channels:**
```go
// ❌ How to get result from goroutine?
func calculate() {
    result := 42
    // How to return this?
}

func main() {
    go calculate()
    // How to get the result?
}
```

**Solution with channels:**
```go
// ✅ Use channel to return result
func calculate(resultChan chan int) {
    result := 42
    resultChan <- result
}

func main() {
    resultChan := make(chan int)
    go calculate(resultChan)
    result := <-resultChan
    fmt.Println(result) // 42
}
```

---

## Creating Channels

### Syntax

```go
// Create channel
ch := make(chan Type)

// Create buffered channel
ch := make(chan Type, capacity)

// Examples
ch1 := make(chan int)           // Unbuffered
ch2 := make(chan string, 10)    // Buffered (capacity 10)
ch3 := make(chan []byte, 100)   // Buffered (capacity 100)
```

### Example: Creating Channels

```go
package main

import "fmt"

func main() {
    // Unbuffered channel
    ch1 := make(chan int)
    fmt.Printf("Channel type: %T\n", ch1)
    
    // Buffered channel
    ch2 := make(chan string, 5)
    fmt.Printf("Buffered channel type: %T\n", ch2)
    
    // Channel of channels
    ch3 := make(chan chan int)
    fmt.Printf("Channel of channels: %T\n", ch3)
}
```

---

## Sending and Receiving

### Channel Operations

```go
// Send value to channel
ch <- value

// Receive value from channel
value := <-ch

// Receive and check if channel is closed
value, ok := <-ch
```

### Basic Send/Receive

```go
package main

import (
    "fmt"
    "time"
)

func sender(ch chan string) {
    ch <- "Message 1"
    ch <- "Message 2"
    ch <- "Message 3"
    close(ch) // Close channel when done
}

func main() {
    ch := make(chan string)
    
    go sender(ch)
    
    // Receive messages
    for msg := range ch {
        fmt.Println("Received:", msg)
    }
    
    // Output:
    // Received: Message 1
    // Received: Message 2
    // Received: Message 3
}
```

### Blocking Behavior

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    ch := make(chan int) // Unbuffered
    
    // This will block until receiver is ready
    go func() {
        fmt.Println("Sending...")
        ch <- 42
        fmt.Println("Sent!")
    }()
    
    time.Sleep(1 * time.Second)
    fmt.Println("Receiving...")
    value := <-ch
    fmt.Printf("Received: %d\n", value)
    
    // Output:
    // Sending...
    // (waits 1 second)
    // Receiving...
    // Received: 42
    // Sent!
}
```

---

## Channel Types

### Unbuffered Channels

**Unbuffered channels** have no capacity. Sending blocks until receiver is ready.

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    ch := make(chan int) // Unbuffered
    
    go func() {
        fmt.Println("Goroutine: About to send")
        ch <- 1
        fmt.Println("Goroutine: Sent")
    }()
    
    time.Sleep(2 * time.Second)
    fmt.Println("Main: About to receive")
    value := <-ch
    fmt.Printf("Main: Received %d\n", value)
    
    // Output:
    // Goroutine: About to send
    // (blocks for 2 seconds)
    // Main: About to receive
    // Main: Received 1
    // Goroutine: Sent
}
```

**Characteristics:**
- Synchronous communication
- Sender blocks until receiver ready
- Receiver blocks until sender ready
- Guarantees delivery

### Buffered Channels

**Buffered channels** have capacity. Sending only blocks when buffer is full.

```go
package main

import "fmt"

func main() {
    ch := make(chan int, 3) // Buffered (capacity 3)
    
    // Can send 3 values without blocking
    ch <- 1
    ch <- 2
    ch <- 3
    fmt.Println("Sent 3 values")
    
    // This would block (buffer full)
    // ch <- 4  // Would block!
    
    // Receive values
    fmt.Println(<-ch) // 1
    fmt.Println(<-ch) // 2
    fmt.Println(<-ch) // 3
    
    // Output:
    // Sent 3 values
    // 1
    // 2
    // 3
}
```

**Characteristics:**
- Asynchronous up to buffer capacity
- Sender blocks only when buffer full
- Receiver blocks only when buffer empty
- Faster for bursty traffic

### Comparison

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    // Unbuffered
    unbuffered := make(chan int)
    go func() {
        unbuffered <- 1
        fmt.Println("Unbuffered: Sent")
    }()
    time.Sleep(100 * time.Millisecond)
    <-unbuffered
    fmt.Println("Unbuffered: Received")
    
    // Buffered
    buffered := make(chan int, 1)
    buffered <- 1
    fmt.Println("Buffered: Sent (no blocking)")
    <-buffered
    fmt.Println("Buffered: Received")
}
```

---

## Channel Directions

### Send-Only Channel (`chan<-`)

```go
package main

import "fmt"

func sendOnly(ch chan<- int) {
    ch <- 1
    ch <- 2
    // Cannot receive: <-ch  // Compile error!
}

func main() {
    ch := make(chan int, 2)
    sendOnly(ch)
    
    fmt.Println(<-ch) // 1
    fmt.Println(<-ch) // 2
}
```

### Receive-Only Channel (`<-chan`)

```go
package main

import "fmt"

func receiveOnly(ch <-chan int) {
    value := <-ch
    fmt.Println("Received:", value)
    // Cannot send: ch <- 1  // Compile error!
}

func main() {
    ch := make(chan int, 1)
    ch <- 42
    receiveOnly(ch)
}
```

### Bidirectional Channel (`chan`)

```go
package main

import "fmt"

func bidirectional(ch chan int) {
    ch <- 1        // Can send
    value := <-ch  // Can receive
    fmt.Println("Received:", value)
}

func main() {
    ch := make(chan int, 1)
    bidirectional(ch)
    fmt.Println(<-ch) // Receive what was sent
}
```

### Why Use Directional Channels?

```go
// ✅ Good: Clear intent, prevents mistakes
func producer(ch chan<- int) {
    // Can only send, compiler prevents receiving
}

func consumer(ch <-chan int) {
    // Can only receive, compiler prevents sending
}

// ❌ Bad: Can do anything, easy to make mistakes
func both(ch chan int) {
    // Can send and receive, but should it?
}
```

---

## Closing Channels

### Closing a Channel

```go
package main

import "fmt"

func main() {
    ch := make(chan int, 3)
    
    ch <- 1
    ch <- 2
    ch <- 3
    
    close(ch) // Close channel
    
    // Can still receive buffered values
    fmt.Println(<-ch) // 1
    fmt.Println(<-ch) // 2
    fmt.Println(<-ch) // 3
    
    // Receiving from closed channel returns zero value
    value, ok := <-ch
    fmt.Printf("Value: %d, OK: %v\n", value, ok)
    // Output: Value: 0, OK: false
}
```

### Checking if Channel is Closed

```go
package main

import "fmt"

func main() {
    ch := make(chan int, 2)
    
    ch <- 1
    ch <- 2
    close(ch)
    
    // Method 1: Check ok
    value, ok := <-ch
    if ok {
        fmt.Println("Channel open, value:", value)
    } else {
        fmt.Println("Channel closed")
    }
    
    // Method 2: Range loop (automatically stops when closed)
    for value := range ch {
        fmt.Println("Value:", value)
    }
    fmt.Println("Loop ended (channel closed)")
}
```

### Important Rules

```go
// ✅ Only sender should close channel
func sender(ch chan<- int) {
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch) // Sender closes
}

// ❌ Don't close twice
ch := make(chan int)
close(ch)
close(ch) // Panic!

// ❌ Don't send to closed channel
ch := make(chan int)
close(ch)
ch <- 1 // Panic!

// ✅ Can receive from closed channel
ch := make(chan int, 1)
ch <- 1
close(ch)
value := <-ch // OK, gets 1
value, ok := <-ch // OK, gets zero value, ok = false
```

### Range Over Channel

```go
package main

import "fmt"

func producer(ch chan<- int) {
    for i := 1; i <= 5; i++ {
        ch <- i
    }
    close(ch) // Must close for range to work
}

func main() {
    ch := make(chan int, 5)
    
    go producer(ch)
    
    // Range automatically stops when channel is closed
    for value := range ch {
        fmt.Printf("Received: %d\n", value)
    }
    fmt.Println("Done receiving")
    
    // Output:
    // Received: 1
    // Received: 2
    // Received: 3
    // Received: 4
    // Received: 5
    // Done receiving
}
```

---

## Basic Examples

### Example 1: Simple Communication

```go
package main

import (
    "fmt"
    "time"
)

func worker(ch chan string) {
    time.Sleep(1 * time.Second)
    ch <- "Work done!"
}

func main() {
    ch := make(chan string)
    
    go worker(ch)
    
    fmt.Println("Waiting for worker...")
    result := <-ch
    fmt.Println("Result:", result)
    
    // Output:
    // Waiting for worker...
    // (waits 1 second)
    // Result: Work done!
}
```

### Example 2: Multiple Values

```go
package main

import "fmt"

func numbers(ch chan int) {
    for i := 1; i <= 5; i++ {
        ch <- i
    }
    close(ch)
}

func main() {
    ch := make(chan int)
    
    go numbers(ch)
    
    for num := range ch {
        fmt.Printf("Number: %d\n", num)
    }
    
    // Output:
    // Number: 1
    // Number: 2
    // Number: 3
    // Number: 4
    // Number: 5
}
```

### Example 3: Request-Response

```go
package main

import (
    "fmt"
    "time"
)

type Request struct {
    Data  string
    Reply chan string
}

func server(requests <-chan Request) {
    for req := range requests {
        // Process request
        time.Sleep(100 * time.Millisecond)
        response := fmt.Sprintf("Processed: %s", req.Data)
        req.Reply <- response
    }
}

func main() {
    requests := make(chan Request)
    
    // Start server
    go server(requests)
    
    // Send request
    reply := make(chan string)
    requests <- Request{Data: "Hello", Reply: reply}
    
    // Wait for response
    response := <-reply
    fmt.Println("Response:", response)
    
    close(requests)
}
```

### Example 4: Producer-Consumer

```go
package main

import (
    "fmt"
    "time"
)

func producer(items chan<- int) {
    for i := 1; i <= 5; i++ {
        fmt.Printf("Producing: %d\n", i)
        items <- i
        time.Sleep(200 * time.Millisecond)
    }
    close(items)
}

func consumer(items <-chan int) {
    for item := range items {
        fmt.Printf("Consuming: %d\n", item)
        time.Sleep(300 * time.Millisecond)
    }
}

func main() {
    items := make(chan int, 2) // Buffered
    
    go producer(items)
    consumer(items)
    
    // Output:
    // Producing: 1
    // Producing: 2
    // Consuming: 1
    // Producing: 3
    // Consuming: 2
    // ...
}
```

---

## Channel Operations Summary

| Operation | Syntax | Behavior |
|-----------|--------|----------|
| **Create** | `make(chan Type)` | Creates unbuffered channel |
| **Create Buffered** | `make(chan Type, n)` | Creates buffered channel |
| **Send** | `ch <- value` | Sends value (blocks if unbuffered) |
| **Receive** | `value := <-ch` | Receives value (blocks if empty) |
| **Receive with Check** | `value, ok := <-ch` | Receives and checks if closed |
| **Close** | `close(ch)` | Closes channel |
| **Range** | `for v := range ch` | Iterates until closed |

---

## Summary

**Key Concepts:**

1. ✅ Channels enable communication between goroutines
2. ✅ Unbuffered channels are synchronous
3. ✅ Buffered channels allow asynchronous communication
4. ✅ Directional channels provide type safety
5. ✅ Only sender should close channel
6. ✅ Range loop automatically handles closed channels

**Channel Types:**

- **Unbuffered**: Synchronous, guaranteed delivery
- **Buffered**: Asynchronous up to capacity
- **Send-only**: `chan<- Type`
- **Receive-only**: `<-chan Type`

**Next Steps:**

- **[Channel Patterns](./05-channels-patterns.md)** - Advanced channel usage
- **[Select Statement](./06-select-statement.md)** - Working with multiple channels
- **[Advanced Channels](./07-channels-advanced.md)** - Complex patterns


# Select Statement

## Table of Contents
- [Select Basics](#select-basics)
- [Multiple Channel Operations](#multiple-channel-operations)
- [Default Case](#default-case)
- [Timeout Patterns](#timeout-patterns)
- [Non-Blocking Operations](#non-blocking-operations)
- [Select with Context](#select-with-context)
- [Common Patterns](#common-patterns)

---

## Select Basics

### What is Select?

The `select` statement lets a goroutine wait on multiple channel operations. It blocks until one of its cases can proceed.

### Basic Syntax

```go
select {
case <-ch1:
    // Handle ch1
case <-ch2:
    // Handle ch2
case ch3 <- value:
    // Send to ch3
default:
    // Non-blocking (optional)
}
```

### Simple Example

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)
    
    go func() {
        time.Sleep(1 * time.Second)
        ch1 <- "Message from ch1"
    }()
    
    go func() {
        time.Sleep(2 * time.Second)
        ch2 <- "Message from ch2"
    }()
    
    select {
    case msg1 := <-ch1:
        fmt.Println("Received from ch1:", msg1)
    case msg2 := <-ch2:
        fmt.Println("Received from ch2:", msg2)
    }
    
    // Output: Received from ch1: Message from ch1
    // (ch1 arrives first, so that case is selected)
}
```

### How Select Works

```mermaid
graph TB
    A[Select Statement] --> B{Check Cases}
    B -->|ch1 ready| C[Execute ch1 case]
    B -->|ch2 ready| D[Execute ch2 case]
    B -->|ch3 ready| E[Execute ch3 case]
    B -->|None ready| F[Block or Default]
    
    style A fill:#e1f5ff
```

---

## Multiple Channel Operations

### Pattern 1: Multiple Receivers

```go
package main

import (
    "fmt"
    "time"
)

func source(name string, ch chan<- string) {
    for i := 1; i <= 3; i++ {
        ch <- fmt.Sprintf("%s: %d", name, i)
        time.Sleep(200 * time.Millisecond)
    }
    close(ch)
}

func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)
    ch3 := make(chan string)
    
    go source("Source1", ch1)
    go source("Source2", ch2)
    go source("Source3", ch3)
    
    // Receive from whichever channel has data
    for i := 0; i < 9; i++ {
        select {
        case msg, ok := <-ch1:
            if ok {
                fmt.Println("From ch1:", msg)
            }
        case msg, ok := <-ch2:
            if ok {
                fmt.Println("From ch2:", msg)
            }
        case msg, ok := <-ch3:
            if ok {
                fmt.Println("From ch3:", msg)
            }
        }
    }
}
```

### Pattern 2: Send and Receive

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    input := make(chan int)
    output := make(chan int)
    
    go func() {
        for i := 1; i <= 5; i++ {
            input <- i
            time.Sleep(200 * time.Millisecond)
        }
        close(input)
    }()
    
    go func() {
        for {
            select {
            case value, ok := <-input:
                if !ok {
                    close(output)
                    return
                }
                output <- value * 2
            }
        }
    }()
    
    for result := range output {
        fmt.Printf("Result: %d\n", result)
    }
}
```

### Pattern 3: Handling Multiple Channels

```go
package main

import (
    "fmt"
    "time"
)

func worker(id int, jobs <-chan int, results chan<- int, done chan<- bool) {
    for job := range jobs {
        fmt.Printf("Worker %d: Processing %d\n", id, job)
        time.Sleep(500 * time.Millisecond)
        results <- job * 2
    }
    done <- true
}

func main() {
    jobs := make(chan int, 5)
    results := make(chan int, 5)
    done := make(chan bool, 3)
    
    // Start workers
    for i := 1; i <= 3; i++ {
        go worker(i, jobs, results, done)
    }
    
    // Send jobs
    for j := 1; j <= 5; j++ {
        jobs <- j
    }
    close(jobs)
    
    // Collect results and wait for completion
    completed := 0
    for completed < 3 {
        select {
        case result := <-results:
            fmt.Printf("Result: %d\n", result)
        case <-done:
            completed++
            fmt.Printf("Worker completed (%d/3)\n", completed)
        }
    }
    
    close(results)
}
```

---

## Default Case

### Non-Blocking Select

The `default` case makes select non-blocking. If no case is ready, the default case executes immediately.

```go
package main

import "fmt"

func main() {
    ch := make(chan int)
    
    select {
    case value := <-ch:
        fmt.Println("Received:", value)
    default:
        fmt.Println("No value available, not blocking")
    }
    
    // Output: No value available, not blocking
}
```

### Checking Channel Status

```go
package main

import "fmt"

func main() {
    ch := make(chan int, 1)
    ch <- 1
    
    // Check if value available
    select {
    case value := <-ch:
        fmt.Printf("Got value: %d\n", value)
    default:
        fmt.Println("No value available")
    }
    
    // Check again (should be empty now)
    select {
    case value := <-ch:
        fmt.Printf("Got value: %d\n", value)
    default:
        fmt.Println("No value available")
    }
    
    // Output:
    // Got value: 1
    // No value available
}
```

### Try-Send Pattern

```go
package main

import "fmt"

func trySend(ch chan<- int, value int) bool {
    select {
    case ch <- value:
        return true
    default:
        return false
    }
}

func main() {
    ch := make(chan int, 2)
    
    // Try to send (will succeed, buffer has space)
    if trySend(ch, 1) {
        fmt.Println("Sent 1")
    }
    
    // Try to send (will succeed, buffer has space)
    if trySend(ch, 2) {
        fmt.Println("Sent 2")
    }
    
    // Try to send (will fail, buffer full)
    if trySend(ch, 3) {
        fmt.Println("Sent 3")
    } else {
        fmt.Println("Failed to send 3 (buffer full)")
    }
}
```

---

## Timeout Patterns

### Pattern 1: Timeout with time.After

```go
package main

import (
    "fmt"
    "time"
)

func slowOperation() string {
    time.Sleep(3 * time.Second)
    return "Operation completed"
}

func main() {
    resultChan := make(chan string, 1)
    
    go func() {
        resultChan <- slowOperation()
    }()
    
    select {
    case result := <-resultChan:
        fmt.Println("Success:", result)
    case <-time.After(2 * time.Second):
        fmt.Println("Timeout: Operation took too long")
    }
    
    // Output: Timeout: Operation took too long
}
```

### Pattern 2: Timeout with Context

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func operation(ctx context.Context) (string, error) {
    select {
    case <-time.After(3 * time.Second):
        return "Operation completed", nil
    case <-ctx.Done():
        return "", ctx.Err()
    }
}

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    
    result, err := operation(ctx)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    } else {
        fmt.Println("Success:", result)
    }
}
```

### Pattern 3: Multiple Operations with Timeout

```go
package main

import (
    "fmt"
    "time"
)

func fetchData(id int, resultChan chan<- string) {
    time.Sleep(time.Duration(id) * time.Second)
    resultChan <- fmt.Sprintf("Data %d", id)
}

func main() {
    resultChan := make(chan string, 3)
    
    // Start multiple operations
    go fetchData(1, resultChan)
    go fetchData(2, resultChan)
    go fetchData(3, resultChan)
    
    timeout := time.After(2 * time.Second)
    received := 0
    
    for received < 3 {
        select {
        case result := <-resultChan:
            fmt.Printf("Received: %s\n", result)
            received++
        case <-timeout:
            fmt.Printf("Timeout! Only received %d/3 results\n", received)
            return
        }
    }
    
    fmt.Println("All results received!")
}
```

---

## Non-Blocking Operations

### Non-Blocking Receive

```go
package main

import "fmt"

func main() {
    ch := make(chan int, 1)
    ch <- 42
    
    // Non-blocking receive
    select {
    case value := <-ch:
        fmt.Printf("Received: %d\n", value)
    default:
        fmt.Println("No value available")
    }
    
    // Try again (should be empty)
    select {
    case value := <-ch:
        fmt.Printf("Received: %d\n", value)
    default:
        fmt.Println("No value available")
    }
}
```

### Non-Blocking Send

```go
package main

import "fmt"

func main() {
    ch := make(chan int, 1)
    
    // Non-blocking send (succeeds, buffer has space)
    select {
    case ch <- 1:
        fmt.Println("Sent 1")
    default:
        fmt.Println("Failed to send")
    }
    
    // Non-blocking send (fails, buffer full)
    select {
    case ch <- 2:
        fmt.Println("Sent 2")
    default:
        fmt.Println("Failed to send (buffer full)")
    }
}
```

### Checking Multiple Channels Non-Blocking

```go
package main

import "fmt"

func main() {
    ch1 := make(chan int, 1)
    ch2 := make(chan int, 1)
    ch1 <- 1
    
    // Check all channels without blocking
    select {
    case value := <-ch1:
        fmt.Printf("ch1: %d\n", value)
    case value := <-ch2:
        fmt.Printf("ch2: %d\n", value)
    default:
        fmt.Println("No channels ready")
    }
}
```

---

## Select with Context

### Cancellation Pattern

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func worker(ctx context.Context, id int) {
    for {
        select {
        case <-ctx.Done():
            fmt.Printf("Worker %d: Cancelled\n", id)
            return
        default:
            fmt.Printf("Worker %d: Working...\n", id)
            time.Sleep(500 * time.Millisecond)
        }
    }
}

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    
    for i := 1; i <= 3; i++ {
        go worker(ctx, i)
    }
    
    time.Sleep(2 * time.Second)
    cancel()
    
    time.Sleep(500 * time.Millisecond)
}
```

### Timeout Pattern

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func operation(ctx context.Context) error {
    for i := 0; i < 10; i++ {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
            fmt.Printf("Operation: Step %d\n", i)
            time.Sleep(200 * time.Millisecond)
        }
    }
    return nil
}

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
    defer cancel()
    
    if err := operation(ctx); err != nil {
        fmt.Printf("Error: %v\n", err)
    }
}
```

### Deadline Pattern

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func main() {
    deadline := time.Now().Add(2 * time.Second)
    ctx, cancel := context.WithDeadline(context.Background(), deadline)
    defer cancel()
    
    for {
        select {
        case <-ctx.Done():
            fmt.Println("Deadline reached")
            return
        default:
            fmt.Println("Working...")
            time.Sleep(500 * time.Millisecond)
        }
    }
}
```

---

## Common Patterns

### Pattern 1: Loop with Select

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    ticker := time.NewTicker(500 * time.Millisecond)
    done := make(chan bool)
    
    go func() {
        time.Sleep(3 * time.Second)
        done <- true
    }()
    
    for {
        select {
        case <-ticker.C:
            fmt.Println("Tick")
        case <-done:
            fmt.Println("Done!")
            ticker.Stop()
            return
        }
    }
}
```

### Pattern 2: Handling Closed Channels

```go
package main

import "fmt"

func main() {
    ch1 := make(chan int)
    ch2 := make(chan int)
    
    go func() {
        ch1 <- 1
        close(ch1)
    }()
    
    go func() {
        ch2 <- 2
        close(ch2)
    }()
    
    ch1Closed := false
    ch2Closed := false
    
    for !ch1Closed || !ch2Closed {
        select {
        case value, ok := <-ch1:
            if !ok {
                ch1Closed = true
                ch1 = nil // Disable this case
            } else {
                fmt.Printf("ch1: %d\n", value)
            }
        case value, ok := <-ch2:
            if !ok {
                ch2Closed = true
                ch2 = nil // Disable this case
            } else {
                fmt.Printf("ch2: %d\n", value)
            }
        }
    }
    
    fmt.Println("All channels closed")
}
```

### Pattern 3: Priority Select

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    highPriority := make(chan string, 1)
    lowPriority := make(chan string, 1)
    
    go func() {
        time.Sleep(1 * time.Second)
        lowPriority <- "Low priority message"
    }()
    
    go func() {
        time.Sleep(500 * time.Millisecond)
        highPriority <- "High priority message"
    }()
    
    // Check high priority first
    select {
    case msg := <-highPriority:
        fmt.Println("High priority:", msg)
    case msg := <-lowPriority:
        fmt.Println("Low priority:", msg)
    }
    
    // Output: High priority: High priority message
    // (Even though low priority arrived first, high priority is checked first)
}
```

### Pattern 4: Multiplexing with Select

```go
package main

import (
    "fmt"
    "time"
)

func source(name string, ch chan<- string) {
    for i := 1; i <= 3; i++ {
        ch <- fmt.Sprintf("%s: %d", name, i)
        time.Sleep(200 * time.Millisecond)
    }
    close(ch)
}

func multiplex(output chan<- string, inputs ...<-chan string) {
    var activeInputs []<-chan string
    activeInputs = append(activeInputs, inputs...)
    
    for len(activeInputs) > 0 {
        for i, input := range activeInputs {
            select {
            case msg, ok := <-input:
                if !ok {
                    // Remove closed channel
                    activeInputs = append(activeInputs[:i], activeInputs[i+1:]...)
                } else {
                    output <- msg
                }
            default:
                // Skip if not ready
            }
        }
    }
    close(output)
}

func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)
    ch3 := make(chan string)
    output := make(chan string)
    
    go source("Source1", ch1)
    go source("Source2", ch2)
    go source("Source3", ch3)
    go multiplex(output, ch1, ch2, ch3)
    
    for msg := range output {
        fmt.Println(msg)
    }
}
```

---

## Important Notes

### Random Selection

If multiple cases are ready, select chooses one **randomly**:

```go
// If both ch1 and ch2 have values ready,
// select will randomly choose one
select {
case <-ch1:
    // Might execute
case <-ch2:
    // Might execute
}
```

### Disabling Cases

Set channel to `nil` to disable a case:

```go
ch1 := make(chan int)
ch2 := make(chan int)

// After ch1 is closed
ch1 = nil

select {
case <-ch1: // This case is now disabled
case <-ch2: // Only this case can execute
}
```

### Select in Loops

```go
// ✅ Good: Select in loop
for {
    select {
    case <-done:
        return
    case value := <-ch:
        process(value)
    }
}

// ❌ Bad: Infinite loop without way to exit
for {
    select {
    case value := <-ch:
        process(value)
    // No way to exit!
    }
}
```

---

## Summary

**Key Concepts:**

1. ✅ Select waits on multiple channel operations
2. ✅ Executes first ready case (random if multiple ready)
3. ✅ Default case makes select non-blocking
4. ✅ Can combine with timeouts and context
5. ✅ Set channel to nil to disable case

**Common Patterns:**

- **Timeout**: `case <-time.After(duration):`
- **Cancellation**: `case <-ctx.Done():`
- **Non-blocking**: Use `default` case
- **Multiplexing**: Multiple channels in one select

**Next Steps:**

- **[Advanced Channels](./07-channels-advanced.md)** - Complex channel patterns
- **[Practical Examples](./08-practical-examples.md)** - Real-world applications


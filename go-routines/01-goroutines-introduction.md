# Goroutines: Introduction

## Table of Contents
- [What are Goroutines?](#what-are-goroutines)
- [How Goroutines Work](#how-goroutines-work)
- [Creating Goroutines](#creating-goroutines)
- [Goroutine Lifecycle](#goroutine-lifecycle)
- [Basic Examples](#basic-examples)
- [Comparison with Threads](#comparison-with-threads)
- [Key Concepts](#key-concepts)

---

## What are Goroutines?

A **goroutine** is a lightweight thread managed by the Go runtime. Goroutines are functions that run concurrently with other functions, enabling concurrent execution in Go programs.

### Key Characteristics

- **Lightweight**: Start with just 2KB stack (grows as needed)
- **Cheap**: Can create millions of goroutines
- **Concurrent**: Multiple goroutines run simultaneously
- **Managed**: Go runtime handles scheduling
- **Simple**: Created with just the `go` keyword

### Simple Example

```go
package main

import (
    "fmt"
    "time"
)

func sayHello(name string) {
    for i := 0; i < 3; i++ {
        fmt.Printf("Hello, %s! (%d)\n", name, i)
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    // Run in main goroutine (sequential)
    sayHello("Alice")
    sayHello("Bob")
    
    // Output:
    // Hello, Alice! (0)
    // Hello, Alice! (1)
    // Hello, Alice! (2)
    // Hello, Bob! (0)
    // Hello, Bob! (1)
    // Hello, Bob! (2)
}
```

```go
package main

import (
    "fmt"
    "time"
)

func sayHello(name string) {
    for i := 0; i < 3; i++ {
        fmt.Printf("Hello, %s! (%d)\n", name, i)
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    // Run in separate goroutines (concurrent)
    go sayHello("Alice")
    go sayHello("Bob")
    
    // Wait for goroutines to finish
    time.Sleep(500 * time.Millisecond)
    
    // Output (may vary):
    // Hello, Alice! (0)
    // Hello, Bob! (0)
    // Hello, Alice! (1)
    // Hello, Bob! (1)
    // Hello, Alice! (2)
    // Hello, Bob! (2)
}
```

---

## How Goroutines Work

### Go Runtime Scheduler

Go uses an M:N scheduler:
- **M**: OS threads (managed by OS)
- **N**: Goroutines (managed by Go runtime)
- Multiple goroutines can run on a single OS thread

```mermaid
graph TB
    subgraph OS["Operating System"]
        T1[OS Thread 1]
        T2[OS Thread 2]
        T3[OS Thread 3]
    end
    
    subgraph GoRuntime["Go Runtime Scheduler"]
        T1 --> G1[Goroutine 1]
        T1 --> G2[Goroutine 2]
        T2 --> G3[Goroutine 3]
        T2 --> G4[Goroutine 4]
        T3 --> G5[Goroutine 5]
    end
    
    style GoRuntime fill:#e1f5ff
```

### Scheduling Model

1. **Goroutines are multiplexed onto OS threads**
   - Few OS threads, many goroutines
   - Efficient resource usage

2. **Cooperative scheduling**
   - Goroutines yield control at specific points
   - Function calls, channel operations, I/O operations

3. **Preemptive scheduling**
   - Go 1.14+ uses preemption
   - Long-running goroutines can be preempted

### Stack Management

```go
// Goroutine stack starts small (2KB)
// Grows automatically as needed (up to 1GB on 64-bit systems)

func recursiveFunction(depth int) {
    if depth > 0 {
        recursiveFunction(depth - 1) // Stack grows
    }
}

func main() {
    go recursiveFunction(1000) // Stack grows automatically
}
```

---

## Creating Goroutines

### Basic Syntax

```go
// Syntax: go function()
go functionName()

// Or with anonymous function
go func() {
    // code here
}()

// Or with function that takes parameters
go functionName(arg1, arg2)
```

### Example 1: Named Function

```go
package main

import (
    "fmt"
    "time"
)

func printNumbers() {
    for i := 1; i <= 5; i++ {
        fmt.Printf("%d ", i)
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    go printNumbers()
    
    // Main goroutine continues immediately
    fmt.Println("Main goroutine continues...")
    time.Sleep(1 * time.Second)
    
    // Output:
    // Main goroutine continues...
    // 1 2 3 4 5
}
```

### Example 2: Anonymous Function

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    // Anonymous function in goroutine
    go func() {
        for i := 1; i <= 5; i++ {
            fmt.Printf("%d ", i)
            time.Sleep(100 * time.Millisecond)
        }
    }()
    
    fmt.Println("Main goroutine continues...")
    time.Sleep(1 * time.Second)
}
```

### Example 3: Function with Parameters

```go
package main

import (
    "fmt"
    "time"
)

func greet(name string, times int) {
    for i := 0; i < times; i++ {
        fmt.Printf("Hello, %s! (%d)\n", name, i+1)
        time.Sleep(200 * time.Millisecond)
    }
}

func main() {
    // Pass parameters to goroutine
    go greet("Alice", 3)
    go greet("Bob", 3)
    
    time.Sleep(1 * time.Second)
    
    // Output (may vary):
    // Hello, Alice! (1)
    // Hello, Bob! (1)
    // Hello, Alice! (2)
    // Hello, Bob! (2)
    // Hello, Alice! (3)
    // Hello, Bob! (3)
}
```

### Example 4: Multiple Goroutines

```go
package main

import (
    "fmt"
    "time"
)

func worker(id int) {
    fmt.Printf("Worker %d: Starting\n", id)
    time.Sleep(time.Second)
    fmt.Printf("Worker %d: Done\n", id)
}

func main() {
    // Create multiple goroutines
    for i := 1; i <= 5; i++ {
        go worker(i)
    }
    
    // Wait for all workers
    time.Sleep(2 * time.Second)
    
    // Output (order may vary):
    // Worker 1: Starting
    // Worker 2: Starting
    // Worker 3: Starting
    // Worker 4: Starting
    // Worker 5: Starting
    // Worker 3: Done
    // Worker 1: Done
    // Worker 5: Done
    // Worker 2: Done
    // Worker 4: Done
}
```

---

## Goroutine Lifecycle

### Lifecycle Stages

```mermaid
stateDiagram-v2
    [*] --> Created: go function()
    Created --> Runnable: Scheduled
    Runnable --> Running: Executing
    Running --> Runnable: Yield/Preempt
    Running --> Blocked: Channel op/I/O
    Blocked --> Runnable: Unblocked
    Running --> [*]: Complete
```

### Example: Observing Lifecycle

```go
package main

import (
    "fmt"
    "runtime"
    "time"
)

func worker(id int) {
    fmt.Printf("Worker %d: Starting (Goroutine ID: %d)\n", id, getGoroutineID())
    time.Sleep(100 * time.Millisecond)
    fmt.Printf("Worker %d: Working...\n", id)
    time.Sleep(100 * time.Millisecond)
    fmt.Printf("Worker %d: Done\n", id)
}

func getGoroutineID() int {
    var buf [64]byte
    n := runtime.Stack(buf[:], false)
    var id int
    fmt.Sscanf(string(buf[:n]), "goroutine %d", &id)
    return id
}

func main() {
    fmt.Printf("Main goroutine: Starting\n")
    
    for i := 1; i <= 3; i++ {
        go worker(i)
    }
    
    time.Sleep(500 * time.Millisecond)
    fmt.Printf("Main goroutine: Done\n")
}
```

### Important: Main Goroutine

```go
package main

import (
    "fmt"
    "time"
)

func backgroundTask() {
    for i := 0; i < 5; i++ {
        fmt.Printf("Background: %d\n", i)
        time.Sleep(200 * time.Millisecond)
    }
}

func main() {
    go backgroundTask()
    
    // ⚠️ Problem: Main goroutine exits immediately
    // Background goroutine may not finish!
    
    // Solution: Wait for goroutine
    time.Sleep(2 * time.Second)
    
    // Better solution: Use sync.WaitGroup (covered in next file)
}
```

---

## Basic Examples

### Example 1: Concurrent Downloads

```go
package main

import (
    "fmt"
    "time"
)

func downloadFile(url string) {
    fmt.Printf("Downloading %s...\n", url)
    time.Sleep(2 * time.Second) // Simulate download
    fmt.Printf("Downloaded %s\n", url)
}

func main() {
    urls := []string{
        "https://example.com/file1.txt",
        "https://example.com/file2.txt",
        "https://example.com/file3.txt",
    }
    
    start := time.Now()
    
    // Sequential (slow)
    for _, url := range urls {
        downloadFile(url)
    }
    fmt.Printf("Sequential: %v\n", time.Since(start))
    
    // Concurrent (fast)
    start = time.Now()
    for _, url := range urls {
        go downloadFile(url)
    }
    time.Sleep(3 * time.Second) // Wait for downloads
    fmt.Printf("Concurrent: %v\n", time.Since(start))
    
    // Output:
    // Sequential: ~6 seconds
    // Concurrent: ~2 seconds (3 files in parallel)
}
```

### Example 2: Concurrent Calculations

```go
package main

import (
    "fmt"
    "time"
)

func calculateSquare(n int, resultChan chan int) {
    result := n * n
    time.Sleep(100 * time.Millisecond) // Simulate work
    resultChan <- result
}

func main() {
    numbers := []int{1, 2, 3, 4, 5}
    resultChan := make(chan int, len(numbers))
    
    // Start calculations concurrently
    for _, n := range numbers {
        go calculateSquare(n, resultChan)
    }
    
    // Collect results
    for i := 0; i < len(numbers); i++ {
        result := <-resultChan
        fmt.Printf("Result: %d\n", result)
    }
    
    // Output:
    // Result: 1
    // Result: 4
    // Result: 9
    // Result: 16
    // Result: 25
}
```

### Example 3: Producer-Consumer Pattern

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
    items := make(chan int)
    
    go producer(items)
    go consumer(items)
    
    time.Sleep(3 * time.Second)
    
    // Output:
    // Producing: 1
    // Consuming: 1
    // Producing: 2
    // Consuming: 2
    // ...
}
```

---

## Comparison with Threads

### Goroutines vs OS Threads

| Aspect | Goroutines | OS Threads |
|--------|-----------|------------|
| **Stack Size** | 2KB (grows) | 1-8MB (fixed) |
| **Creation Cost** | Very low | High |
| **Scheduling** | Go runtime | OS kernel |
| **Context Switch** | Fast | Slower |
| **Max Count** | Millions | Thousands |
| **Memory** | Shared | Separate |

### Performance Comparison

```go
package main

import (
    "fmt"
    "runtime"
    "time"
)

func main() {
    // Create 100,000 goroutines
    start := time.Now()
    for i := 0; i < 100000; i++ {
        go func(id int) {
            time.Sleep(1 * time.Millisecond)
        }(i)
    }
    
    // Wait a bit
    time.Sleep(2 * time.Second)
    
    fmt.Printf("Created 100,000 goroutines in %v\n", time.Since(start))
    fmt.Printf("Number of goroutines: %d\n", runtime.NumGoroutine())
    
    // Try this with OS threads - it would be much slower!
}
```

### Why Goroutines are Efficient

1. **Small Stack**: Start with 2KB, grow as needed
2. **Fast Creation**: No system calls needed
3. **Efficient Scheduling**: Go runtime is optimized
4. **Shared Memory**: No need to copy data between threads

---

## Key Concepts

### 1. Goroutines are Concurrent, Not Parallel

**Concurrent**: Multiple tasks making progress (may not run simultaneously)
**Parallel**: Multiple tasks running simultaneously (requires multiple CPUs)

```go
// Single CPU: Concurrent (time-slicing)
// Multiple CPUs: Concurrent AND Parallel

func main() {
    runtime.GOMAXPROCS(1) // Single CPU
    // Goroutines run concurrently (time-sliced)
    
    runtime.GOMAXPROCS(4) // 4 CPUs
    // Goroutines can run in parallel
}
```

### 2. Goroutines Share Memory

```go
package main

import (
    "fmt"
    "time"
)

var counter int

func increment() {
    for i := 0; i < 1000; i++ {
        counter++ // ⚠️ Race condition!
    }
}

func main() {
    go increment()
    go increment()
    
    time.Sleep(1 * time.Second)
    fmt.Printf("Counter: %d (expected: 2000)\n", counter)
    // May not be 2000 due to race condition!
    // Solution: Use mutex or channels (covered later)
}
```

### 3. No Guaranteed Order

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    for i := 1; i <= 5; i++ {
        go func(n int) {
            fmt.Printf("%d ", n)
        }(i)
    }
    
    time.Sleep(100 * time.Millisecond)
    // Output order is not guaranteed:
    // Could be: 1 2 3 4 5
    // Or: 3 1 5 2 4
    // Or any other order
}
```

### 4. Main Goroutine Exits = Program Exits

```go
package main

import "fmt"

func backgroundTask() {
    for i := 0; i < 10; i++ {
        fmt.Printf("Background: %d\n", i)
    }
}

func main() {
    go backgroundTask()
    
    // Main exits immediately
    // Background goroutine may not finish!
    // Solution: Use sync.WaitGroup or channels
}
```

---

## Common Patterns

### Pattern 1: Fire and Forget

```go
func logAsync(message string) {
    go func() {
        // Log in background
        fmt.Printf("[LOG] %s\n", message)
    }()
}

func main() {
    logAsync("User logged in")
    logAsync("Data saved")
    // Continue without waiting
}
```

### Pattern 2: Background Worker

```go
func backgroundWorker() {
    for {
        // Do work
        time.Sleep(1 * time.Second)
    }
}

func main() {
    go backgroundWorker()
    // Main continues
}
```

### Pattern 3: Concurrent Processing

```go
func processItems(items []Item) {
    for _, item := range items {
        go processItem(item) // Process concurrently
    }
}
```

---

## Summary

**Key Takeaways:**

1. ✅ Goroutines are lightweight threads
2. ✅ Created with `go` keyword
3. ✅ Managed by Go runtime scheduler
4. ✅ Very cheap to create (millions possible)
5. ✅ Share memory (need synchronization)
6. ✅ No guaranteed execution order
7. ✅ Main goroutine exit = program exit

**Next Steps:**

- **[Synchronization](./02-goroutines-synchronization.md)** - Learn how to coordinate goroutines
- **[Patterns](./03-goroutines-patterns.md)** - Common goroutine patterns
- **[Channels](./04-channels-introduction.md)** - Communication between goroutines

---

## Exercises

1. Create 10 goroutines that each print a number
2. Create a goroutine that counts from 1 to 10
3. Create multiple goroutines that process a list of items
4. Experiment with `runtime.GOMAXPROCS()` to see the difference


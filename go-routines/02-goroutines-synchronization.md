# Goroutines: Synchronization

## Table of Contents
- [The Problem: Race Conditions](#the-problem-race-conditions)
- [WaitGroups](#waitgroups)
- [Mutex and RWMutex](#mutex-and-rwmutex)
- [Atomic Operations](#atomic-operations)
- [Once (sync.Once)](#once-synconce)
- [Context for Cancellation](#context-for-cancellation)
- [Best Practices](#best-practices)

---

## The Problem: Race Conditions

### What is a Race Condition?

A **race condition** occurs when multiple goroutines access shared data concurrently, and at least one of them modifies it. The outcome depends on the timing of execution.

### Example: Race Condition

```go
package main

import (
    "fmt"
    "time"
)

var counter int

func increment() {
    for i := 0; i < 1000; i++ {
        counter++ // Not atomic! Race condition!
    }
}

func main() {
    go increment()
    go increment()
    
    time.Sleep(1 * time.Second)
    fmt.Printf("Counter: %d (expected: 2000)\n", counter)
    // Output: May be less than 2000!
    // Could be: 1234, 1567, 1890, etc.
}
```

**What happens:**
```
Goroutine 1: Read counter (value: 100)
Goroutine 2: Read counter (value: 100)  // Same value!
Goroutine 1: Increment to 101
Goroutine 2: Increment to 101  // Lost one increment!
```

### Detecting Race Conditions

```bash
# Run with race detector
go run -race main.go

# Build with race detector
go build -race
```

```go
package main

import (
    "fmt"
    "time"
)

var counter int

func increment() {
    for i := 0; i < 1000; i++ {
        counter++
    }
}

func main() {
    go increment()
    go increment()
    
    time.Sleep(1 * time.Second)
    fmt.Printf("Counter: %d\n", counter)
}

// Run: go run -race main.go
// Output will show race condition warnings
```

---

## WaitGroups

### Problem: Waiting for Goroutines

```go
// ❌ Bad: Using time.Sleep
func main() {
    go doWork()
    time.Sleep(1 * time.Second) // How long to wait?
}
```

### Solution: sync.WaitGroup

`sync.WaitGroup` waits for a collection of goroutines to finish.

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func worker(id int, wg *sync.WaitGroup) {
    defer wg.Done() // Decrement counter when done
    
    fmt.Printf("Worker %d: Starting\n", id)
    time.Sleep(time.Second)
    fmt.Printf("Worker %d: Done\n", id)
}

func main() {
    var wg sync.WaitGroup
    
    // Start 5 workers
    for i := 1; i <= 5; i++ {
        wg.Add(1) // Increment counter
        go worker(i, &wg)
    }
    
    wg.Wait() // Wait for all workers to finish
    fmt.Println("All workers done!")
    
    // Output:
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
    // All workers done!
}
```

### WaitGroup Methods

```go
var wg sync.WaitGroup

// Add(n): Increment counter by n
wg.Add(1)  // Add 1
wg.Add(3)  // Add 3

// Done(): Decrement counter by 1
wg.Done()  // Equivalent to wg.Add(-1)

// Wait(): Block until counter is 0
wg.Wait()  // Wait for all goroutines
```

### Complete Example

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func downloadFile(url string, wg *sync.WaitGroup) {
    defer wg.Done()
    
    fmt.Printf("Downloading %s...\n", url)
    time.Sleep(2 * time.Second) // Simulate download
    fmt.Printf("Downloaded %s\n", url)
}

func main() {
    var wg sync.WaitGroup
    urls := []string{
        "https://example.com/file1.txt",
        "https://example.com/file2.txt",
        "https://example.com/file3.txt",
    }
    
    start := time.Now()
    
    for _, url := range urls {
        wg.Add(1)
        go downloadFile(url, &wg)
    }
    
    wg.Wait() // Wait for all downloads
    fmt.Printf("All downloads completed in %v\n", time.Since(start))
    
    // Output:
    // Downloading https://example.com/file1.txt...
    // Downloading https://example.com/file2.txt...
    // Downloading https://example.com/file3.txt...
    // Downloaded https://example.com/file1.txt
    // Downloaded https://example.com/file2.txt
    // Downloaded https://example.com/file3.txt
    // All downloads completed in ~2s (concurrent)
}
```

### Common Mistake: Passing by Value

```go
// ❌ Wrong: Passing WaitGroup by value
func worker(wg sync.WaitGroup) {
    defer wg.Done()
    // ...
}

func main() {
    var wg sync.WaitGroup
    wg.Add(1)
    go worker(wg) // Copy! Won't work!
    wg.Wait()
}

// ✅ Correct: Pass pointer
func worker(wg *sync.WaitGroup) {
    defer wg.Done()
    // ...
}

func main() {
    var wg sync.WaitGroup
    wg.Add(1)
    go worker(&wg) // Pointer! Works!
    wg.Wait()
}
```

---

## Mutex and RWMutex

### Mutex (Mutual Exclusion)

A **mutex** ensures only one goroutine can access shared data at a time.

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

var (
    counter int
    mutex   sync.Mutex
)

func increment(wg *sync.WaitGroup) {
    defer wg.Done()
    
    for i := 0; i < 1000; i++ {
        mutex.Lock()   // Lock before access
        counter++      // Critical section
        mutex.Unlock() // Unlock after access
    }
}

func main() {
    var wg sync.WaitGroup
    
    wg.Add(2)
    go increment(&wg)
    go increment(&wg)
    
    wg.Wait()
    fmt.Printf("Counter: %d (expected: 2000)\n", counter)
    // Output: Counter: 2000 ✅
}
```

### Using defer for Safety

```go
// ✅ Good: Use defer to ensure unlock
func increment(wg *sync.WaitGroup) {
    defer wg.Done()
    
    for i := 0; i < 1000; i++ {
        mutex.Lock()
        defer mutex.Unlock() // ❌ Wrong! Defer in loop
        
        counter++
    }
}

// ✅ Correct: Lock/unlock in loop
func increment(wg *sync.WaitGroup) {
    defer wg.Done()
    
    for i := 0; i < 1000; i++ {
        mutex.Lock()
        counter++
        mutex.Unlock()
    }
}

// ✅ Better: Lock once for entire function
func increment(wg *sync.WaitGroup) {
    defer wg.Done()
    
    mutex.Lock()
    defer mutex.Unlock() // ✅ Correct: Lock once
    
    for i := 0; i < 1000; i++ {
        counter++
    }
}
```

### RWMutex (Read-Write Mutex)

`RWMutex` allows multiple readers OR one writer, but not both.

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

var (
    data  map[string]int
    rwMutex sync.RWMutex
)

func reader(id int, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for i := 0; i < 5; i++ {
        rwMutex.RLock() // Read lock (multiple allowed)
        value := data["key"]
        rwMutex.RUnlock()
        
        fmt.Printf("Reader %d: Read %d\n", id, value)
        time.Sleep(100 * time.Millisecond)
    }
}

func writer(wg *sync.WaitGroup) {
    defer wg.Done()
    
    for i := 0; i < 3; i++ {
        rwMutex.Lock() // Write lock (exclusive)
        data["key"] = i
        rwMutex.Unlock()
        
        fmt.Printf("Writer: Wrote %d\n", i)
        time.Sleep(200 * time.Millisecond)
    }
}

func main() {
    data = make(map[string]int)
    data["key"] = 0
    
    var wg sync.WaitGroup
    
    // Multiple readers
    for i := 1; i <= 3; i++ {
        wg.Add(1)
        go reader(i, &wg)
    }
    
    // One writer
    wg.Add(1)
    go writer(&wg)
    
    wg.Wait()
}
```

**When to use RWMutex:**
- Many readers, few writers
- Read operations are frequent
- Write operations are infrequent

**When to use Mutex:**
- Read and write operations are equally frequent
- Simpler code is preferred

### Example: Thread-Safe Counter

```go
package main

import (
    "fmt"
    "sync"
)

type SafeCounter struct {
    value int
    mutex sync.Mutex
}

func (c *SafeCounter) Increment() {
    c.mutex.Lock()
    defer c.mutex.Unlock()
    c.value++
}

func (c *SafeCounter) Decrement() {
    c.mutex.Lock()
    defer c.mutex.Unlock()
    c.value--
}

func (c *SafeCounter) Get() int {
    c.mutex.Lock()
    defer c.mutex.Unlock()
    return c.value
}

func main() {
    counter := &SafeCounter{}
    var wg sync.WaitGroup
    
    // Increment
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter.Increment()
        }()
    }
    
    // Decrement
    for i := 0; i < 500; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter.Decrement()
        }()
    }
    
    wg.Wait()
    fmt.Printf("Final value: %d (expected: 500)\n", counter.Get())
    // Output: Final value: 500 ✅
}
```

---

## Atomic Operations

### sync/atomic Package

For simple operations, atomic operations are faster than mutexes.

```go
package main

import (
    "fmt"
    "sync"
    "sync/atomic"
)

var counter int64

func increment(wg *sync.WaitGroup) {
    defer wg.Done()
    
    for i := 0; i < 1000; i++ {
        atomic.AddInt64(&counter, 1)
    }
}

func main() {
    var wg sync.WaitGroup
    
    wg.Add(2)
    go increment(&wg)
    go increment(&wg)
    
    wg.Wait()
    fmt.Printf("Counter: %d (expected: 2000)\n", atomic.LoadInt64(&counter))
    // Output: Counter: 2000 ✅
}
```

### Atomic Operations Available

```go
// Add
atomic.AddInt64(&counter, 1)
atomic.AddUint32(&value, 5)

// Load
value := atomic.LoadInt64(&counter)

// Store
atomic.StoreInt64(&counter, 100)

// Swap
old := atomic.SwapInt64(&counter, 50)

// Compare and Swap (CAS)
swapped := atomic.CompareAndSwapInt64(&counter, old, new)
```

### Example: Atomic Counter

```go
package main

import (
    "fmt"
    "sync"
    "sync/atomic"
)

type AtomicCounter struct {
    value int64
}

func (c *AtomicCounter) Increment() {
    atomic.AddInt64(&c.value, 1)
}

func (c *AtomicCounter) Decrement() {
    atomic.AddInt64(&c.value, -1)
}

func (c *AtomicCounter) Get() int64 {
    return atomic.LoadInt64(&c.value)
}

func main() {
    counter := &AtomicCounter{}
    var wg sync.WaitGroup
    
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter.Increment()
        }()
    }
    
    wg.Wait()
    fmt.Printf("Counter: %d\n", counter.Get())
}
```

### Mutex vs Atomic

| Operation | Mutex | Atomic |
|-----------|-------|--------|
| **Simple increment** | Slower | Faster |
| **Complex operations** | Better | Limited |
| **Read-Modify-Write** | Flexible | Specific ops only |
| **Memory overhead** | Higher | Lower |

**Use Atomic when:**
- Simple operations (increment, decrement, swap)
- Performance is critical
- Single variable operations

**Use Mutex when:**
- Complex operations
- Multiple variables
- Need to protect code blocks

---

## Once (sync.Once)

### Problem: Initialization

```go
// ❌ Bad: Multiple initializations
var initialized bool
var mutex sync.Mutex

func init() {
    mutex.Lock()
    if !initialized {
        // Initialize
        initialized = true
    }
    mutex.Unlock()
}
```

### Solution: sync.Once

`sync.Once` ensures a function is executed only once, even if called from multiple goroutines.

```go
package main

import (
    "fmt"
    "sync"
)

var (
    instance *Database
    once     sync.Once
)

type Database struct {
    connection string
}

func getDatabase() *Database {
    once.Do(func() {
        fmt.Println("Initializing database...")
        instance = &Database{connection: "postgres://localhost"}
    })
    return instance
}

func main() {
    var wg sync.WaitGroup
    
    // Multiple goroutines trying to initialize
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            db := getDatabase()
            fmt.Printf("Goroutine %d: Got database\n", id)
        }(i)
    }
    
    wg.Wait()
    
    // Output:
    // Initializing database... (only once!)
    // Goroutine 0: Got database
    // Goroutine 1: Got database
    // ...
}
```

### Example: Singleton Pattern

```go
package main

import (
    "fmt"
    "sync"
)

type Logger struct {
    level string
}

var (
    loggerInstance *Logger
    once           sync.Once
)

func GetLogger() *Logger {
    once.Do(func() {
        loggerInstance = &Logger{level: "INFO"}
        fmt.Println("Logger initialized")
    })
    return loggerInstance
}

func main() {
    var wg sync.WaitGroup
    
    for i := 0; i < 5; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            logger := GetLogger()
            fmt.Printf("Using logger: %+v\n", logger)
        }()
    }
    
    wg.Wait()
}
```

---

## Context for Cancellation

### Problem: Cancelling Goroutines

```go
// ❌ Bad: No way to cancel
func worker() {
    for {
        // Do work
        time.Sleep(1 * time.Second)
    }
}

func main() {
    go worker()
    // How to stop it?
}
```

### Solution: context.Context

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
    
    // Start workers
    for i := 1; i <= 3; i++ {
        go worker(ctx, i)
    }
    
    // Cancel after 2 seconds
    time.Sleep(2 * time.Second)
    cancel()
    
    time.Sleep(500 * time.Millisecond)
    fmt.Println("Main: Done")
}
```

### Context with Timeout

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
            fmt.Printf("Worker %d: Timeout/Cancelled\n", id)
            return
        default:
            fmt.Printf("Worker %d: Working...\n", id)
            time.Sleep(500 * time.Millisecond)
        }
    }
}

func main() {
    // Cancel after 2 seconds
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    
    for i := 1; i <= 3; i++ {
        go worker(ctx, i)
    }
    
    time.Sleep(3 * time.Second)
}
```

### Context with Deadline

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func main() {
    // Cancel at specific time
    deadline := time.Now().Add(2 * time.Second)
    ctx, cancel := context.WithDeadline(context.Background(), deadline)
    defer cancel()
    
    go func() {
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
    }()
    
    time.Sleep(3 * time.Second)
}
```

### Passing Context Through Functions

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func processData(ctx context.Context, data string) error {
    // Check if cancelled
    if ctx.Err() != nil {
        return ctx.Err()
    }
    
    // Simulate work
    select {
    case <-time.After(1 * time.Second):
        fmt.Printf("Processed: %s\n", data)
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}

func worker(ctx context.Context, items []string) {
    for _, item := range items {
        if err := processData(ctx, item); err != nil {
            fmt.Printf("Error: %v\n", err)
            return
        }
    }
}

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    
    items := []string{"item1", "item2", "item3", "item4"}
    go worker(ctx, items)
    
    time.Sleep(5 * time.Second)
}
```

---

## Best Practices

### 1. Always Use defer with Mutex

```go
// ✅ Good
mutex.Lock()
defer mutex.Unlock()
// ... code ...

// ❌ Bad (forgot to unlock)
mutex.Lock()
// ... code ...
// Forgot unlock!
```

### 2. Keep Critical Sections Small

```go
// ❌ Bad: Large critical section
mutex.Lock()
// Lots of code here
// Slow operations
// Network calls
mutex.Unlock()

// ✅ Good: Small critical section
// Do slow operations outside lock
result := slowOperation()
mutex.Lock()
// Only update shared data
sharedData = result
mutex.Unlock()
```

### 3. Avoid Nested Locks

```go
// ❌ Bad: Deadlock risk
mutex1.Lock()
mutex2.Lock()
// ...
mutex2.Unlock()
mutex1.Unlock()

// ✅ Good: Always lock in same order
mutex1.Lock()
mutex2.Lock()
// ...
mutex2.Unlock()
mutex1.Unlock()
```

### 4. Use RWMutex for Read-Heavy Workloads

```go
// ✅ Good: Many readers
rwMutex.RLock()
value := readData()
rwMutex.RUnlock()

// ✅ Good: Few writers
rwMutex.Lock()
writeData()
rwMutex.Unlock()
```

### 5. Pass WaitGroup by Pointer

```go
// ✅ Good
func worker(wg *sync.WaitGroup) {
    defer wg.Done()
}

// ❌ Bad
func worker(wg sync.WaitGroup) {
    defer wg.Done() // Copy, won't work!
}
```

### 6. Use Context for Cancellation

```go
// ✅ Good: Can cancel
func worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            // Work
        }
    }
}

// ❌ Bad: No cancellation
func worker() {
    for {
        // Work (can't stop)
    }
}
```

---

## Summary

**Key Synchronization Primitives:**

1. **WaitGroup**: Wait for goroutines to finish
2. **Mutex**: Protect shared data (one at a time)
3. **RWMutex**: Multiple readers or one writer
4. **Atomic**: Fast operations on single variables
5. **Once**: Execute function only once
6. **Context**: Cancellation and timeouts

**Best Practices:**

- ✅ Always use `defer` with mutexes
- ✅ Keep critical sections small
- ✅ Pass WaitGroup by pointer
- ✅ Use Context for cancellation
- ✅ Detect race conditions with `-race` flag

**Next Steps:**

- **[Goroutine Patterns](./03-goroutines-patterns.md)** - Common patterns and use cases
- **[Channels Introduction](./04-channels-introduction.md)** - Communication between goroutines


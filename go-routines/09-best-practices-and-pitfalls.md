# Best Practices and Pitfalls

## Table of Contents
- [Best Practices](#best-practices)
- [Common Pitfalls](#common-pitfalls)
- [Deadlock Prevention](#deadlock-prevention)
- [Goroutine Leaks](#goroutine-leaks)
- [Memory Management](#memory-management)
- [Performance Tips](#performance-tips)
- [Debugging Techniques](#debugging-techniques)
- [Anti-Patterns to Avoid](#anti-patterns-to-avoid)

---

## Best Practices

### 1. Always Use defer with Mutexes

```go
// ✅ Good
func (c *Counter) Increment() {
    c.mutex.Lock()
    defer c.mutex.Unlock()
    c.value++
}

// ❌ Bad
func (c *Counter) Increment() {
    c.mutex.Lock()
    c.value++
    c.mutex.Unlock() // What if panic occurs?
}
```

### 2. Keep Critical Sections Small

```go
// ❌ Bad: Large critical section
func process() {
    mutex.Lock()
    // Slow network call
    data := fetchFromNetwork()
    // Slow database query
    result := queryDatabase()
    // Update shared data
    sharedData = processData(data, result)
    mutex.Unlock()
}

// ✅ Good: Small critical section
func process() {
    // Do slow operations outside lock
    data := fetchFromNetwork()
    result := queryDatabase()
    processed := processData(data, result)
    
    // Only lock for shared data update
    mutex.Lock()
    sharedData = processed
    mutex.Unlock()
}
```

### 3. Pass WaitGroup by Pointer

```go
// ✅ Good
func worker(wg *sync.WaitGroup) {
    defer wg.Done()
}

// ❌ Bad
func worker(wg sync.WaitGroup) {
    defer wg.Done() // Copy! Won't work!
}
```

### 4. Use Context for Cancellation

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

### 5. Close Channels from Sender

```go
// ✅ Good: Sender closes
func producer(ch chan<- int) {
    for i := 0; i < 10; i++ {
        ch <- i
    }
    close(ch)
}

// ❌ Bad: Receiver closes
func consumer(ch <-chan int) {
    for value := range ch {
        // Process
    }
    close(ch) // Panic! Receiver can't close
}
```

### 6. Use Buffered Channels for Throughput

```go
// ✅ Good: Buffered for bursty traffic
ch := make(chan int, 100)

// ❌ Bad: Unbuffered for high throughput
ch := make(chan int) // May cause blocking
```

### 7. Always Check Channel Closure

```go
// ✅ Good: Check if closed
value, ok := <-ch
if !ok {
    // Channel closed
    return
}

// ❌ Bad: Don't check
value := <-ch // May get zero value from closed channel
```

### 8. Use Select with Default for Non-Blocking

```go
// ✅ Good: Non-blocking
select {
case value := <-ch:
    // Process value
default:
    // Not ready, continue
}

// ❌ Bad: Blocking
value := <-ch // Blocks forever if no sender
```

---

## Common Pitfalls

### Pitfall 1: Goroutine Leak

```go
// ❌ Bad: Goroutine leak
func main() {
    ch := make(chan int)
    go func() {
        ch <- 42
    }()
    // Forgot to receive!
    // Goroutine blocked forever
}

// ✅ Good: Always receive or use buffered channel
func main() {
    ch := make(chan int, 1) // Buffered
    go func() {
        ch <- 42
    }()
    // Can receive later or goroutine completes
}
```

### Pitfall 2: Race Condition

```go
// ❌ Bad: Race condition
var counter int

func increment() {
    counter++ // Not atomic!
}

func main() {
    go increment()
    go increment()
    // counter may not be 2!
}

// ✅ Good: Use mutex or atomic
var counter int64
var mutex sync.Mutex

func increment() {
    mutex.Lock()
    counter++
    mutex.Unlock()
}
```

### Pitfall 3: Closing Closed Channel

```go
// ❌ Bad: Close twice
ch := make(chan int)
close(ch)
close(ch) // Panic!

// ✅ Good: Only close once
ch := make(chan int)
close(ch)
// Don't close again
```

### Pitfall 4: Sending to Closed Channel

```go
// ❌ Bad: Send to closed channel
ch := make(chan int)
close(ch)
ch <- 1 // Panic!

// ✅ Good: Only sender closes
func producer(ch chan<- int) {
    for i := 0; i < 10; i++ {
        ch <- i
    }
    close(ch) // Sender closes
}
```

### Pitfall 5: Forgetting to Wait

```go
// ❌ Bad: Main exits before goroutines finish
func main() {
    go worker()
    // Main exits immediately!
}

// ✅ Good: Wait for goroutines
func main() {
    var wg sync.WaitGroup
    wg.Add(1)
    go func() {
        defer wg.Done()
        worker()
    }()
    wg.Wait()
}
```

### Pitfall 6: Loop Variable Capture

```go
// ❌ Bad: All goroutines use same variable
for i := 0; i < 10; i++ {
    go func() {
        fmt.Println(i) // All print 10!
    }()
}

// ✅ Good: Pass as parameter
for i := 0; i < 10; i++ {
    go func(n int) {
        fmt.Println(n) // Prints 0-9
    }(i)
}
```

### Pitfall 7: Blocking Forever

```go
// ❌ Bad: No way to exit
for {
    select {
    case value := <-ch:
        process(value)
    // No default, no done channel!
    }
}

// ✅ Good: Always have exit condition
for {
    select {
    case <-done:
        return
    case value := <-ch:
        process(value)
    }
}
```

---

## Deadlock Prevention

### What is a Deadlock?

A **deadlock** occurs when goroutines are waiting for each other, and none can proceed.

### Common Deadlock Scenarios

#### Scenario 1: Circular Wait

```go
// ❌ Bad: Deadlock
var mutex1, mutex2 sync.Mutex

func goroutine1() {
    mutex1.Lock()
    mutex2.Lock() // Wait for mutex2
    // ...
    mutex2.Unlock()
    mutex1.Unlock()
}

func goroutine2() {
    mutex2.Lock()
    mutex1.Lock() // Wait for mutex1
    // ...
    mutex1.Unlock()
    mutex2.Unlock()
}

// Both goroutines wait forever!

// ✅ Good: Always lock in same order
func goroutine1() {
    mutex1.Lock()
    mutex2.Lock()
    // ...
    mutex2.Unlock()
    mutex1.Unlock()
}

func goroutine2() {
    mutex1.Lock() // Same order!
    mutex2.Lock()
    // ...
    mutex2.Unlock()
    mutex1.Unlock()
}
```

#### Scenario 2: Unbuffered Channel Deadlock

```go
// ❌ Bad: Deadlock
func main() {
    ch := make(chan int) // Unbuffered
    
    ch <- 1 // Blocks waiting for receiver
    value := <-ch // Never reached!
}

// ✅ Good: Use goroutine or buffered channel
func main() {
    ch := make(chan int)
    
    go func() {
        ch <- 1
    }()
    
    value := <-ch
}
```

#### Scenario 3: Select with All Blocking

```go
// ❌ Bad: All cases block
select {
case <-ch1: // No sender
case <-ch2: // No sender
// Deadlock!
}

// ✅ Good: Add default or ensure senders
select {
case <-ch1:
case <-ch2:
default:
    // Non-blocking
}
```

### Detecting Deadlocks

```bash
# Run with race detector
go run -race main.go

# Use timeout
timeout 5s go run main.go
```

---

## Goroutine Leaks

### What is a Goroutine Leak?

A **goroutine leak** occurs when goroutines are created but never terminate, consuming memory and resources.

### Common Leak Scenarios

#### Leak 1: Blocked on Channel

```go
// ❌ Bad: Goroutine leak
func main() {
    ch := make(chan int)
    go func() {
        ch <- 42
    }()
    // Forgot to receive
    // Goroutine blocked forever
}

// ✅ Good: Always receive or use context
func main() {
    ch := make(chan int, 1) // Buffered
    go func() {
        ch <- 42
    }()
    // Or use context for cancellation
}
```

#### Leak 2: Infinite Loop

```go
// ❌ Bad: No way to stop
func worker() {
    for {
        // Work forever
    }
}

// ✅ Good: Use done channel or context
func worker(done <-chan bool) {
    for {
        select {
        case <-done:
            return
        default:
            // Work
        }
    }
}
```

#### Leak 3: Waiting for WaitGroup

```go
// ❌ Bad: WaitGroup never Done
func worker(wg *sync.WaitGroup) {
    // Forgot wg.Done()
    // WaitGroup waits forever
}

// ✅ Good: Always defer Done
func worker(wg *sync.WaitGroup) {
    defer wg.Done()
    // Work
}
```

### Detecting Leaks

```go
package main

import (
    "fmt"
    "runtime"
    "time"
)

func monitorGoroutines() {
    ticker := time.NewTicker(1 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        num := runtime.NumGoroutine()
        fmt.Printf("Goroutines: %d\n", num)
    }
}

func main() {
    go monitorGoroutines()
    
    // Your code here
    // If goroutine count keeps increasing, you have a leak!
}
```

---

## Memory Management

### Best Practices

#### 1. Limit Goroutine Count

```go
// ❌ Bad: Unlimited goroutines
for _, item := range items {
    go process(item) // Could create millions!
}

// ✅ Good: Use worker pool
const maxWorkers = 10
semaphore := make(chan struct{}, maxWorkers)

for _, item := range items {
    semaphore <- struct{}{}
    go func(i Item) {
        defer func() { <-semaphore }()
        process(i)
    }(item)
}
```

#### 2. Use Buffered Channels Appropriately

```go
// ❌ Bad: Huge buffer
ch := make(chan int, 1000000) // Uses lots of memory

// ✅ Good: Reasonable buffer
ch := make(chan int, 100) // Enough for burst
```

#### 3. Close Channels When Done

```go
// ✅ Good: Close to free resources
func producer(ch chan<- int) {
    defer close(ch)
    for i := 0; i < 10; i++ {
        ch <- i
    }
}
```

### Memory Profiling

```bash
# Build with profiling
go build -o app

# Run with memory profiling
GODEBUG=gctrace=1 ./app

# Or use pprof
import _ "net/http/pprof"
go tool pprof http://localhost:6060/debug/pprof/heap
```

---

## Performance Tips

### 1. Use Atomic for Simple Operations

```go
// ✅ Good: Atomic is faster for simple ops
var counter int64
atomic.AddInt64(&counter, 1)

// ⚠️ Use mutex for complex operations
mutex.Lock()
// Complex logic
mutex.Unlock()
```

### 2. Batch Operations

```go
// ❌ Bad: Many small operations
for _, item := range items {
    go process(item) // Many goroutines
}

// ✅ Good: Batch processing
const batchSize = 100
for i := 0; i < len(items); i += batchSize {
    batch := items[i:min(i+batchSize, len(items))]
    go processBatch(batch)
}
```

### 3. Use Worker Pools

```go
// ✅ Good: Limit concurrency
const numWorkers = 10
jobs := make(chan Job, 100)

for i := 0; i < numWorkers; i++ {
    go worker(jobs)
}
```

### 4. Avoid Unnecessary Channels

```go
// ❌ Bad: Channel for simple operation
result := make(chan int)
go func() {
    result <- calculate()
}()
value := <-result

// ✅ Good: Direct call if no concurrency needed
value := calculate()
```

---

## Debugging Techniques

### 1. Use Race Detector

```bash
# Build with race detector
go build -race

# Run with race detector
go run -race main.go
```

### 2. Add Logging

```go
func worker(id int, jobs <-chan int) {
    log.Printf("Worker %d: Starting", id)
    defer log.Printf("Worker %d: Done", id)
    
    for job := range jobs {
        log.Printf("Worker %d: Processing %d", id, job)
        // Work
    }
}
```

### 3. Use pprof

```go
import _ "net/http/pprof"

func main() {
    go func() {
        log.Println(http.ListenAndServe("localhost:6060", nil))
    }()
    
    // Your code
}

// Then visit http://localhost:6060/debug/pprof/
```

### 4. Print Goroutine Stack

```go
import (
    "runtime"
    "runtime/debug"
)

func printGoroutines() {
    buf := make([]byte, 1<<20)
    stackLen := runtime.Stack(buf, true)
    fmt.Printf("%s\n", buf[:stackLen])
}
```

### 5. Use Delve Debugger

```bash
# Install delve
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug
dlv debug main.go
```

---

## Anti-Patterns to Avoid

### Anti-Pattern 1: Too Many Goroutines

```go
// ❌ Bad: Creating too many goroutines
for i := 0; i < 1000000; i++ {
    go process(i) // System overload!
}

// ✅ Good: Use worker pool
const workers = 100
jobs := make(chan int, 1000)

for i := 0; i < workers; i++ {
    go worker(jobs)
}

for i := 0; i < 1000000; i++ {
    jobs <- i
}
```

### Anti-Pattern 2: Sharing by Communicating

```go
// ❌ Bad: Sharing memory
var sharedData int
var mutex sync.Mutex

func worker1() {
    mutex.Lock()
    sharedData++
    mutex.Unlock()
}

// ✅ Good: Communicate through channels
func worker1(data chan<- int) {
    data <- 1
}
```

### Anti-Pattern 3: Ignoring Errors

```go
// ❌ Bad: Ignore errors
go func() {
    process() // Error ignored!
}()

// ✅ Good: Handle errors
go func() {
    if err := process(); err != nil {
        log.Printf("Error: %v", err)
    }
}()
```

### Anti-Pattern 4: No Timeout

```go
// ❌ Bad: No timeout
result := <-ch // Blocks forever

// ✅ Good: Use timeout
select {
case result := <-ch:
    // Process
case <-time.After(5 * time.Second):
    // Timeout
}
```

### Anti-Pattern 5: Premature Optimization

```go
// ❌ Bad: Over-optimize too early
// Complex channel patterns when simple would work

// ✅ Good: Start simple, optimize when needed
// Use simple patterns first
```

---

## Summary

**Best Practices:**

1. ✅ Always use `defer` with mutexes
2. ✅ Keep critical sections small
3. ✅ Pass WaitGroup by pointer
4. ✅ Use Context for cancellation
5. ✅ Close channels from sender
6. ✅ Check channel closure
7. ✅ Use select with default for non-blocking

**Common Pitfalls:**

1. ❌ Goroutine leaks
2. ❌ Race conditions
3. ❌ Closing closed channels
4. ❌ Sending to closed channels
5. ❌ Forgetting to wait
6. ❌ Loop variable capture
7. ❌ Blocking forever

**Prevention:**

- Use race detector (`-race`)
- Monitor goroutine count
- Use timeouts
- Always have exit conditions
- Test concurrent code thoroughly

**Remember:**

> "Don't communicate by sharing memory; share memory by communicating." - Go Proverb

---

## Quick Reference

### Do's ✅

- Use channels for communication
- Use mutexes for shared data protection
- Always use defer with locks
- Use Context for cancellation
- Close channels from sender
- Use worker pools for concurrency control

### Don'ts ❌

- Don't share memory directly
- Don't close channels twice
- Don't send to closed channels
- Don't forget to wait for goroutines
- Don't create unlimited goroutines
- Don't ignore errors

---

## Resources

- [Go Memory Model](https://go.dev/ref/mem)
- [Effective Go - Concurrency](https://go.dev/doc/effective_go#concurrency)
- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [Race Detector](https://go.dev/blog/race-detector)

---

**You've completed the Go Routines and Channels guide!**

Review the previous files for detailed explanations:
- [Goroutines Introduction](./01-goroutines-introduction.md)
- [Synchronization](./02-goroutines-synchronization.md)
- [Patterns](./03-goroutines-patterns.md)
- [Channels Introduction](./04-channels-introduction.md)
- [Channel Patterns](./05-channels-patterns.md)
- [Select Statement](./06-select-statement.md)
- [Advanced Channels](./07-channels-advanced.md)
- [Practical Examples](./08-practical-examples.md)


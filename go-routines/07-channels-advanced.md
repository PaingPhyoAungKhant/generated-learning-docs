# Channels: Advanced Patterns

## Table of Contents
- [Channel Pipelines](#channel-pipelines)
- [Generator Pattern](#generator-pattern)
- [Multiplexing (Fan-In)](#multiplexing-fan-in)
- [Demultiplexing (Fan-Out)](#demultiplexing-fan-out)
- [Rate Limiting with Channels](#rate-limiting-with-channels)
- [Ticker and Timer Channels](#ticker-and-timer-channels)
- [Error Propagation Patterns](#error-propagation-patterns)

---

## Channel Pipelines

### What is a Pipeline?

A **pipeline** is a series of stages connected by channels, where each stage is a group of goroutines running the same function.

### Basic Pipeline

```go
package main

import "fmt"

// Stage 1: Generate numbers
func generateNumbers(count int) <-chan int {
    out := make(chan int)
    go func() {
        for i := 1; i <= count; i++ {
            out <- i
        }
        close(out)
    }()
    return out
}

// Stage 2: Square numbers
func squareNumbers(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for num := range in {
            out <- num * num
        }
        close(out)
    }()
    return out
}

// Stage 3: Filter even numbers
func filterEven(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for num := range in {
            if num%2 == 0 {
                out <- num
            }
        }
        close(out)
    }()
    return out
}

func main() {
    // Create pipeline
    numbers := generateNumbers(10)
    squares := squareNumbers(numbers)
    evens := filterEven(squares)
    
    // Process final output
    for value := range evens {
        fmt.Printf("Even square: %d\n", value)
    }
    
    // Output:
    // Even square: 4
    // Even square: 16
    // Even square: 36
    // Even square: 64
    // Even square: 100
}
```

### Pipeline with Error Handling

```go
package main

import (
    "errors"
    "fmt"
)

type Result struct {
    Value int
    Error error
}

func generateNumbers(count int) <-chan Result {
    out := make(chan Result)
    go func() {
        for i := 1; i <= count; i++ {
            out <- Result{Value: i, Error: nil}
        }
        close(out)
    }()
    return out
}

func squareNumbers(in <-chan Result) <-chan Result {
    out := make(chan Result)
    go func() {
        for result := range in {
            if result.Error != nil {
                out <- result
                continue
            }
            out <- Result{Value: result.Value * result.Value, Error: nil}
        }
        close(out)
    }()
    return out
}

func validatePositive(in <-chan Result) <-chan Result {
    out := make(chan Result)
    go func() {
        for result := range in {
            if result.Error != nil {
                out <- result
                continue
            }
            if result.Value < 0 {
                out <- Result{Error: errors.New("negative value")}
            } else {
                out <- result
            }
        }
        close(out)
    }()
    return out
}

func main() {
    numbers := generateNumbers(5)
    squares := squareNumbers(numbers)
    validated := validatePositive(squares)
    
    for result := range validated {
        if result.Error != nil {
            fmt.Printf("Error: %v\n", result.Error)
        } else {
            fmt.Printf("Result: %d\n", result.Value)
        }
    }
}
```

### Pipeline Pattern Benefits

- **Modularity**: Each stage is independent
- **Reusability**: Stages can be composed differently
- **Concurrency**: Stages run in parallel
- **Testability**: Each stage can be tested independently

---

## Generator Pattern

### What is a Generator?

A **generator** is a function that returns a channel and produces values on demand.

### Basic Generator

```go
package main

import (
    "fmt"
    "time"
)

func numberGenerator(start, end int) <-chan int {
    ch := make(chan int)
    go func() {
        for i := start; i <= end; i++ {
            ch <- i
            time.Sleep(100 * time.Millisecond)
        }
        close(ch)
    }()
    return ch
}

func main() {
    for num := range numberGenerator(1, 5) {
        fmt.Printf("Number: %d\n", num)
    }
}
```

### Fibonacci Generator

```go
package main

import "fmt"

func fibonacci(limit int) <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)
        a, b := 0, 1
        for i := 0; i < limit; i++ {
            ch <- a
            a, b = b, a+b
        }
    }()
    return ch
}

func main() {
    for num := range fibonacci(10) {
        fmt.Printf("%d ", num)
    }
    // Output: 0 1 1 2 3 5 8 13 21 34
}
```

### Prime Number Generator

```go
package main

import "fmt"

func isPrime(n int) bool {
    if n < 2 {
        return false
    }
    for i := 2; i*i <= n; i++ {
        if n%i == 0 {
            return false
        }
    }
    return true
}

func primeGenerator() <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)
        for i := 2; ; i++ {
            if isPrime(i) {
                ch <- i
            }
        }
    }()
    return ch
}

func main() {
    primes := primeGenerator()
    for i := 0; i < 10; i++ {
        fmt.Printf("%d ", <-primes)
    }
    // Output: 2 3 5 7 11 13 17 19 23 29
}
```

### Generator with Cancellation

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func numberGenerator(ctx context.Context) <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)
        for i := 1; ; i++ {
            select {
            case <-ctx.Done():
                return
            case ch <- i:
                time.Sleep(100 * time.Millisecond)
            }
        }
    }()
    return ch
}

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
    defer cancel()
    
    for num := range numberGenerator(ctx) {
        fmt.Printf("%d ", num)
    }
    fmt.Println("\nGenerator stopped")
}
```

---

## Multiplexing (Fan-In)

### What is Fan-In?

**Fan-in** combines multiple input channels into a single output channel.

### Basic Fan-In

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func source(name string) <-chan string {
    ch := make(chan string)
    go func() {
        defer close(ch)
        for i := 1; i <= 3; i++ {
            ch <- fmt.Sprintf("%s: %d", name, i)
            time.Sleep(200 * time.Millisecond)
        }
    }()
    return ch
}

func fanIn(inputs ...<-chan string) <-chan string {
    output := make(chan string)
    var wg sync.WaitGroup
    
    // Start goroutine for each input
    for _, input := range inputs {
        wg.Add(1)
        go func(ch <-chan string) {
            defer wg.Done()
            for value := range ch {
                output <- value
            }
        }(input)
    }
    
    // Close output when all inputs are done
    go func() {
        wg.Wait()
        close(output)
    }()
    
    return output
}

func main() {
    ch1 := source("Source1")
    ch2 := source("Source2")
    ch3 := source("Source3")
    
    combined := fanIn(ch1, ch2, ch3)
    
    for value := range combined {
        fmt.Println(value)
    }
}
```

### Fan-In with Select

```go
package main

import (
    "fmt"
    "time"
)

func source(name string, delay time.Duration) <-chan string {
    ch := make(chan string)
    go func() {
        defer close(ch)
        for i := 1; i <= 3; i++ {
            ch <- fmt.Sprintf("%s: %d", name, i)
            time.Sleep(delay)
        }
    }()
    return ch
}

func fanInSelect(inputs ...<-chan string) <-chan string {
    output := make(chan string)
    
    go func() {
        defer close(output)
        
        // Create a slice to track active channels
        activeInputs := make([]<-chan string, len(inputs))
        copy(activeInputs, inputs)
        
        for len(activeInputs) > 0 {
            for i, input := range activeInputs {
                select {
                case value, ok := <-input:
                    if !ok {
                        // Remove closed channel
                        activeInputs = append(activeInputs[:i], activeInputs[i+1:]...)
                    } else {
                        output <- value
                    }
                default:
                    // Skip if not ready
                }
            }
        }
    }()
    
    return output
}

func main() {
    ch1 := source("Fast", 100*time.Millisecond)
    ch2 := source("Medium", 200*time.Millisecond)
    ch3 := source("Slow", 300*time.Millisecond)
    
    combined := fanInSelect(ch1, ch2, ch3)
    
    for value := range combined {
        fmt.Println(value)
    }
}
```

---

## Demultiplexing (Fan-Out)

### What is Fan-Out?

**Fan-out** distributes work from one input channel to multiple worker channels.

### Basic Fan-Out

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for job := range jobs {
        fmt.Printf("Worker %d: Processing %d\n", id, job)
        time.Sleep(500 * time.Millisecond)
        results <- job * 2
    }
}

func main() {
    const numWorkers = 3
    
    jobs := make(chan int, 10)
    results := make(chan int, 10)
    var wg sync.WaitGroup
    
    // Fan-out: Start multiple workers
    for i := 1; i <= numWorkers; i++ {
        wg.Add(1)
        go worker(i, jobs, results, &wg)
    }
    
    // Send jobs
    go func() {
        for j := 1; j <= 10; j++ {
            jobs <- j
        }
        close(jobs)
    }()
    
    // Wait for workers
    go func() {
        wg.Wait()
        close(results)
    }()
    
    // Collect results
    for result := range results {
        fmt.Printf("Result: %d\n", result)
    }
}
```

### Fan-Out with Load Balancing

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

type Worker struct {
    ID      int
    Jobs    chan int
    Results chan int
    Done    chan bool
}

func (w *Worker) Start() {
    for job := range w.Jobs {
        fmt.Printf("Worker %d: Processing %d\n", w.ID, job)
        time.Sleep(500 * time.Millisecond)
        w.Results <- job * 2
    }
    w.Done <- true
}

func main() {
    const numWorkers = 3
    
    workers := make([]Worker, numWorkers)
    results := make(chan int, 10)
    
    // Create workers
    for i := 0; i < numWorkers; i++ {
        workers[i] = Worker{
            ID:      i + 1,
            Jobs:    make(chan int),
            Results: results,
            Done:    make(chan bool),
        }
        go workers[i].Start()
    }
    
    // Distribute jobs (round-robin)
    go func() {
        for j := 1; j <= 10; j++ {
            workerID := (j - 1) % numWorkers
            workers[workerID].Jobs <- j
        }
        
        // Close all job channels
        for _, worker := range workers {
            close(worker.Jobs)
        }
    }()
    
    // Collect results
    for i := 0; i < 10; i++ {
        fmt.Printf("Result: %d\n", <-results)
    }
}
```

---

## Rate Limiting with Channels

### Token Bucket Pattern

```go
package main

import (
    "fmt"
    "time"
)

type RateLimiter struct {
    tokens chan struct{}
    ticker *time.Ticker
}

func NewRateLimiter(rate int, interval time.Duration) *RateLimiter {
    rl := &RateLimiter{
        tokens: make(chan struct{}, rate),
        ticker: time.NewTicker(interval),
    }
    
    // Fill bucket initially
    for i := 0; i < rate; i++ {
        rl.tokens <- struct{}{}
    }
    
    // Refill tokens periodically
    go func() {
        for range rl.ticker.C {
            select {
            case rl.tokens <- struct{}{}:
            default:
                // Bucket full, skip
            }
        }
    }()
    
    return rl
}

func (rl *RateLimiter) Wait() {
    <-rl.tokens
}

func (rl *RateLimiter) Stop() {
    rl.ticker.Stop()
}

func main() {
    limiter := NewRateLimiter(5, time.Second) // 5 per second
    defer limiter.Stop()
    
    for i := 1; i <= 20; i++ {
        limiter.Wait() // Wait for token
        fmt.Printf("Request %d: Executing\n", i)
    }
}
```

### Leaky Bucket Pattern

```go
package main

import (
    "fmt"
    "time"
)

type LeakyBucket struct {
    capacity int
    tokens   chan struct{}
    interval time.Duration
}

func NewLeakyBucket(capacity int, rate time.Duration) *LeakyBucket {
    lb := &LeakyBucket{
        capacity: capacity,
        tokens:   make(chan struct{}, capacity),
        interval: rate,
    }
    
    // Leak tokens at constant rate
    go func() {
        ticker := time.NewTicker(lb.interval)
        defer ticker.Stop()
        
        for range ticker.C {
            select {
            case <-lb.tokens:
                // Token leaked
            default:
                // No tokens to leak
            }
        }
    }()
    
    return lb
}

func (lb *LeakyBucket) Add() bool {
    select {
    case lb.tokens <- struct{}{}:
        return true
    default:
        return false // Bucket full
    }
}

func main() {
    bucket := NewLeakyBucket(5, 200*time.Millisecond)
    
    for i := 1; i <= 20; i++ {
        if bucket.Add() {
            fmt.Printf("Request %d: Accepted\n", i)
        } else {
            fmt.Printf("Request %d: Rejected (bucket full)\n", i)
        }
        time.Sleep(50 * time.Millisecond)
    }
}
```

---

## Ticker and Timer Channels

### Ticker Channel

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    ticker := time.NewTicker(500 * time.Millisecond)
    defer ticker.Stop()
    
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
            return
        }
    }
}
```

### Timer Channel

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    timer := time.NewTimer(2 * time.Second)
    defer timer.Stop()
    
    fmt.Println("Waiting for timer...")
    <-timer.C
    fmt.Println("Timer fired!")
}
```

### After Channel

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    fmt.Println("Starting...")
    
    select {
    case <-time.After(2 * time.Second):
        fmt.Println("2 seconds elapsed")
    }
}
```

### Combining Ticker with Operations

```go
package main

import (
    "fmt"
    "time"
)

func periodicTask() {
    ticker := time.NewTicker(1 * time.Second)
    defer ticker.Stop()
    
    for i := 0; i < 5; i++ {
        <-ticker.C
        fmt.Printf("Task %d: Executing\n", i+1)
    }
}

func main() {
    periodicTask()
}
```

---

## Error Propagation Patterns

### Pattern 1: Separate Error Channel

```go
package main

import (
    "errors"
    "fmt"
    "time"
)

func operation(id int, results chan<- int, errors chan<- error) {
    time.Sleep(500 * time.Millisecond)
    
    if id%2 == 0 {
        errors <- errors.New("even ID failed")
        return
    }
    
    results <- id * 10
}

func main() {
    results := make(chan int, 5)
    errors := make(chan error, 5)
    
    for i := 1; i <= 5; i++ {
        go operation(i, results, errors)
    }
    
    for i := 0; i < 5; i++ {
        select {
        case result := <-results:
            fmt.Printf("Success: %d\n", result)
        case err := <-errors:
            fmt.Printf("Error: %v\n", err)
        }
    }
}
```

### Pattern 2: Result with Error

```go
package main

import (
    "errors"
    "fmt"
    "time"
)

type Result struct {
    Value int
    Error error
}

func operation(id int) Result {
    time.Sleep(500 * time.Millisecond)
    
    if id%2 == 0 {
        return Result{Error: errors.New("even ID failed")}
    }
    
    return Result{Value: id * 10, Error: nil}
}

func main() {
    results := make(chan Result, 5)
    
    for i := 1; i <= 5; i++ {
        go func(id int) {
            results <- operation(id)
        }(i)
    }
    
    for i := 0; i < 5; i++ {
        result := <-results
        if result.Error != nil {
            fmt.Printf("Error: %v\n", result.Error)
        } else {
            fmt.Printf("Success: %d\n", result.Value)
        }
    }
}
```

### Pattern 3: Error Wrapper

```go
package main

import (
    "errors"
    "fmt"
    "time"
)

type OperationResult struct {
    ID    int
    Value int
    Error error
}

func operation(id int) OperationResult {
    time.Sleep(500 * time.Millisecond)
    
    if id%3 == 0 {
        return OperationResult{
            ID:    id,
            Error: errors.New("divisible by 3"),
        }
    }
    
    return OperationResult{
        ID:    id,
        Value: id * 10,
        Error: nil,
    }
}

func main() {
    results := make(chan OperationResult, 5)
    
    for i := 1; i <= 5; i++ {
        go func(id int) {
            results <- operation(id)
        }(i)
    }
    
    for i := 0; i < 5; i++ {
        result := <-results
        if result.Error != nil {
            fmt.Printf("Operation %d failed: %v\n", result.ID, result.Error)
        } else {
            fmt.Printf("Operation %d succeeded: %d\n", result.ID, result.Value)
        }
    }
}
```

### Pattern 4: Error Aggregation

```go
package main

import (
    "errors"
    "fmt"
    "sync"
    "time"
)

func operation(id int) error {
    time.Sleep(500 * time.Millisecond)
    
    if id%2 == 0 {
        return errors.New("even ID failed")
    }
    
    return nil
}

func main() {
    const numOperations = 10
    errors := make(chan error, numOperations)
    var wg sync.WaitGroup
    
    for i := 1; i <= numOperations; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            if err := operation(id); err != nil {
                errors <- err
            }
        }(i)
    }
    
    go func() {
        wg.Wait()
        close(errors)
    }()
    
    var errorCount int
    for err := range errors {
        errorCount++
        fmt.Printf("Error: %v\n", err)
    }
    
    fmt.Printf("Total errors: %d/%d\n", errorCount, numOperations)
}
```

---

## Summary

**Advanced Patterns:**

1. **Pipelines**: Chain processing stages
2. **Generators**: Produce values on demand
3. **Fan-In**: Combine multiple channels
4. **Fan-Out**: Distribute to multiple workers
5. **Rate Limiting**: Control throughput
6. **Ticker/Timer**: Time-based operations
7. **Error Propagation**: Handle errors in concurrent code

**Key Takeaways:**

- Pipelines enable modular, testable code
- Generators provide lazy evaluation
- Fan-in/fan-out enable scalable processing
- Rate limiting prevents overload
- Proper error handling is crucial

**Next Steps:**

- **[Practical Examples](./08-practical-examples.md)** - Real-world applications
- **[Best Practices](./09-best-practices-and-pitfalls.md)** - Common mistakes and solutions


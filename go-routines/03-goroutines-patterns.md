# Goroutines: Common Patterns

## Table of Contents
- [Worker Pools](#worker-pools)
- [Fan-Out/Fan-In](#fan-outfan-in)
- [Pipeline Pattern](#pipeline-pattern)
- [Timeout Patterns](#timeout-patterns)
- [Error Handling](#error-handling)
- [Graceful Shutdown](#graceful-shutdown)
- [Real-World Examples](#real-world-examples)

---

## Worker Pools

### Problem: Uncontrolled Goroutines

```go
// ❌ Bad: Creating too many goroutines
func processItems(items []Item) {
    for _, item := range items {
        go processItem(item) // Could create thousands!
    }
}
```

### Solution: Worker Pool

A **worker pool** limits the number of concurrent goroutines.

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
        fmt.Printf("Worker %d: Processing job %d\n", id, job)
        time.Sleep(500 * time.Millisecond) // Simulate work
        results <- job * 2
        fmt.Printf("Worker %d: Completed job %d\n", id, job)
    }
}

func main() {
    const numWorkers = 3
    const numJobs = 10
    
    jobs := make(chan int, numJobs)
    results := make(chan int, numJobs)
    var wg sync.WaitGroup
    
    // Start workers
    for i := 1; i <= numWorkers; i++ {
        wg.Add(1)
        go worker(i, jobs, results, &wg)
    }
    
    // Send jobs
    for j := 1; j <= numJobs; j++ {
        jobs <- j
    }
    close(jobs)
    
    // Wait for workers
    wg.Wait()
    close(results)
    
    // Collect results
    for result := range results {
        fmt.Printf("Result: %d\n", result)
    }
}
```

### Worker Pool with Error Handling

```go
package main

import (
    "errors"
    "fmt"
    "sync"
    "time"
)

type Job struct {
    ID    int
    Data  string
}

type Result struct {
    Job    Job
    Output string
    Error  error
}

func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for job := range jobs {
        fmt.Printf("Worker %d: Processing job %d\n", id, job.ID)
        
        // Simulate work
        time.Sleep(500 * time.Millisecond)
        
        // Simulate error for some jobs
        var err error
        var output string
        if job.ID%3 == 0 {
            err = errors.New("processing failed")
        } else {
            output = fmt.Sprintf("Processed: %s", job.Data)
        }
        
        results <- Result{
            Job:    job,
            Output: output,
            Error:  err,
        }
    }
}

func main() {
    const numWorkers = 3
    jobs := make(chan Job, 10)
    results := make(chan Result, 10)
    var wg sync.WaitGroup
    
    // Start workers
    for i := 1; i <= numWorkers; i++ {
        wg.Add(1)
        go worker(i, jobs, results, &wg)
    }
    
    // Send jobs
    go func() {
        for j := 1; j <= 10; j++ {
            jobs <- Job{ID: j, Data: fmt.Sprintf("data-%d", j)}
        }
        close(jobs)
    }()
    
    // Collect results
    go func() {
        wg.Wait()
        close(results)
    }()
    
    // Process results
    for result := range results {
        if result.Error != nil {
            fmt.Printf("Job %d failed: %v\n", result.Job.ID, result.Error)
        } else {
            fmt.Printf("Job %d succeeded: %s\n", result.Job.ID, result.Output)
        }
    }
}
```

---

## Fan-Out/Fan-In

### Fan-Out: Distribute Work

**Fan-out** means distributing work across multiple goroutines.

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
        time.Sleep(100 * time.Millisecond)
        results <- job * job
    }
}

func main() {
    jobs := make(chan int, 10)
    results := make(chan int, 10)
    var wg sync.WaitGroup
    
    // Fan-out: Multiple workers
    for i := 1; i <= 5; i++ {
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
    
    // Wait and close results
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

### Fan-In: Combine Results

**Fan-in** means combining results from multiple sources into one channel.

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func producer(id int, output chan<- int) {
    for i := 0; i < 5; i++ {
        value := id*10 + i
        fmt.Printf("Producer %d: Sending %d\n", id, value)
        output <- value
        time.Sleep(100 * time.Millisecond)
    }
    close(output)
}

func fanIn(inputs ...<-chan int) <-chan int {
    output := make(chan int)
    var wg sync.WaitGroup
    
    // Start goroutine for each input channel
    for _, input := range inputs {
        wg.Add(1)
        go func(ch <-chan int) {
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
    // Create multiple producers
    ch1 := make(chan int)
    ch2 := make(chan int)
    ch3 := make(chan int)
    
    go producer(1, ch1)
    go producer(2, ch2)
    go producer(3, ch3)
    
    // Fan-in: Combine all channels
    combined := fanIn(ch1, ch2, ch3)
    
    // Process combined results
    for value := range combined {
        fmt.Printf("Received: %d\n", value)
    }
}
```

### Complete Fan-Out/Fan-In Example

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func squareWorker(id int, numbers <-chan int, squares chan<- int, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for num := range numbers {
        result := num * num
        fmt.Printf("Worker %d: %d^2 = %d\n", id, num, result)
        squares <- result
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    numbers := make(chan int, 10)
    squares := make(chan int, 10)
    var wg sync.WaitGroup
    
    // Fan-out: Multiple workers
    for i := 1; i <= 3; i++ {
        wg.Add(1)
        go squareWorker(i, numbers, squares, &wg)
    }
    
    // Send numbers
    go func() {
        for i := 1; i <= 10; i++ {
            numbers <- i
        }
        close(numbers)
    }()
    
    // Wait and close
    go func() {
        wg.Wait()
        close(squares)
    }()
    
    // Fan-in: Collect all results
    sum := 0
    for square := range squares {
        sum += square
        fmt.Printf("Square: %d, Sum: %d\n", square, sum)
    }
    
    fmt.Printf("Total sum: %d\n", sum)
}
```

---

## Pipeline Pattern

A **pipeline** is a series of stages connected by channels.

```go
package main

import (
    "fmt"
    "strings"
)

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

// Stage 3: Format output
func formatOutput(in <-chan int) <-chan string {
    out := make(chan string)
    go func() {
        for num := range in {
            out <- fmt.Sprintf("Square: %d", num)
        }
        close(out)
    }()
    return out
}

func main() {
    // Create pipeline
    numbers := generateNumbers(10)
    squares := squareNumbers(numbers)
    formatted := formatOutput(squares)
    
    // Process final output
    for output := range formatted {
        fmt.Println(output)
    }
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
            
            // Simulate error for some values
            if result.Value%3 == 0 {
                out <- Result{Error: errors.New("divisible by 3")}
            } else {
                out <- Result{Value: result.Value * result.Value, Error: nil}
            }
        }
        close(out)
    }()
    return out
}

func main() {
    numbers := generateNumbers(10)
    squares := squareNumbers(numbers)
    
    for result := range squares {
        if result.Error != nil {
            fmt.Printf("Error: %v\n", result.Error)
        } else {
            fmt.Printf("Square: %d\n", result.Value)
        }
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
        fmt.Println(result)
    case <-time.After(2 * time.Second):
        fmt.Println("Operation timed out")
    }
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

func operationWithContext(ctx context.Context) (string, error) {
    // Simulate work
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
    
    result, err := operationWithContext(ctx)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    } else {
        fmt.Println(result)
    }
}
```

### Pattern 3: Multiple Operations with Timeout

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func fetchData(ctx context.Context, id int) (string, error) {
    // Simulate network call
    select {
    case <-time.After(time.Duration(id) * time.Second):
        return fmt.Sprintf("Data %d", id), nil
    case <-ctx.Done():
        return "", ctx.Err()
    }
}

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    
    results := make(chan string, 3)
    errors := make(chan error, 3)
    
    // Fetch multiple data sources
    for i := 1; i <= 3; i++ {
        go func(id int) {
            data, err := fetchData(ctx, id)
            if err != nil {
                errors <- err
            } else {
                results <- data
            }
        }(i)
    }
    
    // Collect results
    for i := 0; i < 3; i++ {
        select {
        case result := <-results:
            fmt.Printf("Got: %s\n", result)
        case err := <-errors:
            fmt.Printf("Error: %v\n", err)
        case <-ctx.Done():
            fmt.Println("Timeout!")
            return
        }
    }
}
```

---

## Error Handling

### Pattern 1: Error Channel

```go
package main

import (
    "errors"
    "fmt"
    "sync"
    "time"
)

func worker(id int, results chan<- int, errors chan<- error, wg *sync.WaitGroup) {
    defer wg.Done()
    
    // Simulate work
    time.Sleep(500 * time.Millisecond)
    
    // Simulate error for worker 2
    if id == 2 {
        errors <- errors.New("worker 2 failed")
        return
    }
    
    results <- id * 10
}

func main() {
    results := make(chan int, 5)
    errors := make(chan error, 5)
    var wg sync.WaitGroup
    
    for i := 1; i <= 5; i++ {
        wg.Add(1)
        go worker(i, results, errors, &wg)
    }
    
    go func() {
        wg.Wait()
        close(results)
        close(errors)
    }()
    
    // Collect results and errors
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
    "sync"
    "time"
)

type Result struct {
    Value int
    Error error
}

func worker(id int, results chan<- Result, wg *sync.WaitGroup) {
    defer wg.Done()
    
    time.Sleep(500 * time.Millisecond)
    
    if id%2 == 0 {
        results <- Result{Error: errors.New("even ID failed")}
        return
    }
    
    results <- Result{Value: id * 10, Error: nil}
}

func main() {
    results := make(chan Result, 5)
    var wg sync.WaitGroup
    
    for i := 1; i <= 5; i++ {
        wg.Add(1)
        go worker(i, results, &wg)
    }
    
    go func() {
        wg.Wait()
        close(results)
    }()
    
    for result := range results {
        if result.Error != nil {
            fmt.Printf("Error: %v\n", result.Error)
        } else {
            fmt.Printf("Success: %d\n", result.Value)
        }
    }
}
```

---

## Graceful Shutdown

### Pattern: Shutdown with Channels

```go
package main

import (
    "fmt"
    "os"
    "os/signal"
    "sync"
    "syscall"
    "time"
)

type Server struct {
    workers    []*Worker
    shutdown   chan struct{}
    wg         sync.WaitGroup
}

type Worker struct {
    id      int
    stop    chan struct{}
    done    chan struct{}
}

func (w *Worker) Start() {
    for {
        select {
        case <-w.stop:
            fmt.Printf("Worker %d: Shutting down\n", w.id)
            close(w.done)
            return
        default:
            fmt.Printf("Worker %d: Working...\n", w.id)
            time.Sleep(1 * time.Second)
        }
    }
}

func NewServer(numWorkers int) *Server {
    s := &Server{
        workers:  make([]*Worker, numWorkers),
        shutdown: make(chan struct{}),
    }
    
    for i := 0; i < numWorkers; i++ {
        worker := &Worker{
            id:   i + 1,
            stop: make(chan struct{}),
            done: make(chan struct{}),
        }
        s.workers[i] = worker
        s.wg.Add(1)
        
        go func(w *Worker) {
            defer s.wg.Done()
            w.Start()
        }(worker)
    }
    
    return s
}

func (s *Server) Shutdown() {
    fmt.Println("Server: Initiating shutdown...")
    close(s.shutdown)
    
    // Stop all workers
    for _, worker := range s.workers {
        close(worker.stop)
    }
    
    // Wait for all workers to finish
    s.wg.Wait()
    fmt.Println("Server: Shutdown complete")
}

func main() {
    server := NewServer(3)
    
    // Handle signals
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
    
    // Wait for signal
    <-sigChan
    fmt.Println("\nReceived shutdown signal")
    
    server.Shutdown()
}
```

### Pattern: Shutdown with Context

```go
package main

import (
    "context"
    "fmt"
    "os"
    "os/signal"
    "sync"
    "syscall"
    "time"
)

func worker(ctx context.Context, id int, wg *sync.WaitGroup) {
    defer wg.Done()
    
    for {
        select {
        case <-ctx.Done():
            fmt.Printf("Worker %d: Shutting down\n", id)
            return
        default:
            fmt.Printf("Worker %d: Working...\n", id)
            time.Sleep(1 * time.Second)
        }
    }
}

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    var wg sync.WaitGroup
    
    // Start workers
    for i := 1; i <= 3; i++ {
        wg.Add(1)
        go worker(ctx, i, &wg)
    }
    
    // Handle signals
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
    
    // Wait for signal
    <-sigChan
    fmt.Println("\nReceived shutdown signal")
    
    // Cancel context
    cancel()
    
    // Wait for workers
    wg.Wait()
    fmt.Println("All workers stopped")
}
```

---

## Real-World Examples

### Example 1: Concurrent File Processing

```go
package main

import (
    "fmt"
    "io/ioutil"
    "path/filepath"
    "sync"
)

func processFile(path string, results chan<- string, wg *sync.WaitGroup) {
    defer wg.Done()
    
    data, err := ioutil.ReadFile(path)
    if err != nil {
        results <- fmt.Sprintf("Error reading %s: %v", path, err)
        return
    }
    
    // Process file
    result := fmt.Sprintf("Processed %s: %d bytes", path, len(data))
    results <- result
}

func main() {
    files := []string{"file1.txt", "file2.txt", "file3.txt"}
    results := make(chan string, len(files))
    var wg sync.WaitGroup
    
    for _, file := range files {
        wg.Add(1)
        go processFile(file, results, &wg)
    }
    
    go func() {
        wg.Wait()
        close(results)
    }()
    
    for result := range results {
        fmt.Println(result)
    }
}
```

### Example 2: API Client with Timeout

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func fetchAPI(ctx context.Context, url string) (string, error) {
    // Simulate API call
    select {
    case <-time.After(2 * time.Second):
        return fmt.Sprintf("Data from %s", url), nil
    case <-ctx.Done():
        return "", ctx.Err()
    }
}

func main() {
    urls := []string{
        "https://api.example.com/users",
        "https://api.example.com/posts",
        "https://api.example.com/comments",
    }
    
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    
    results := make(chan string, len(urls))
    errors := make(chan error, len(urls))
    
    for _, url := range urls {
        go func(u string) {
            data, err := fetchAPI(ctx, u)
            if err != nil {
                errors <- err
            } else {
                results <- data
            }
        }(url)
    }
    
    for i := 0; i < len(urls); i++ {
        select {
        case result := <-results:
            fmt.Printf("Success: %s\n", result)
        case err := <-errors:
            fmt.Printf("Error: %v\n", err)
        }
    }
}
```

---

## Summary

**Common Patterns:**

1. **Worker Pools**: Limit concurrent goroutines
2. **Fan-Out**: Distribute work across workers
3. **Fan-In**: Combine results from multiple sources
4. **Pipelines**: Chain processing stages
5. **Timeouts**: Handle long-running operations
6. **Error Handling**: Proper error propagation
7. **Graceful Shutdown**: Clean resource cleanup

**Key Takeaways:**

- Use worker pools to control concurrency
- Pipelines enable complex data processing
- Always handle timeouts and errors
- Implement graceful shutdown for long-running services

**Next Steps:**

- **[Channels Introduction](./04-channels-introduction.md)** - Learn about channels for communication
- **[Select Statement](./06-select-statement.md)** - Advanced channel operations


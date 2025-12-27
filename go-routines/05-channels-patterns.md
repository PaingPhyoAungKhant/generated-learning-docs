# Channels: Patterns

## Table of Contents
- [Unbuffered Channel Patterns](#unbuffered-channel-patterns)
- [Buffered Channel Patterns](#buffered-channel-patterns)
- [Channel Directions](#channel-directions)
- [Channel as First-Class Values](#channel-as-first-class-values)
- [Channel of Channels](#channel-of-channels)
- [Common Patterns](#common-patterns)

---

## Unbuffered Channel Patterns

### Pattern 1: Synchronization

Unbuffered channels provide synchronization - sender and receiver must both be ready.

```go
package main

import (
    "fmt"
    "time"
)

func worker(done chan bool) {
    fmt.Println("Worker: Starting work...")
    time.Sleep(2 * time.Second)
    fmt.Println("Worker: Work complete!")
    done <- true // Signal completion
}

func main() {
    done := make(chan bool) // Unbuffered
    
    go worker(done)
    
    fmt.Println("Main: Waiting for worker...")
    <-done // Block until worker signals
    fmt.Println("Main: Worker finished!")
}
```

### Pattern 2: Request-Response

```go
package main

import "fmt"

type Request struct {
    Value int
    Reply chan int
}

func processor(req chan Request) {
    for r := range req {
        // Process request
        result := r.Value * 2
        r.Reply <- result
    }
}

func main() {
    reqChan := make(chan Request)
    
    go processor(reqChan)
    
    // Send request
    reply := make(chan int)
    reqChan <- Request{Value: 21, Reply: reply}
    
    // Wait for response
    result := <-reply
    fmt.Printf("Result: %d\n", result) // 42
}
```

### Pattern 3: Barrier Synchronization

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func worker(id int, barrier chan bool, wg *sync.WaitGroup) {
    defer wg.Done()
    
    fmt.Printf("Worker %d: Working...\n", id)
    time.Sleep(time.Duration(id) * 100 * time.Millisecond)
    fmt.Printf("Worker %d: Done, waiting at barrier\n", id)
    
    barrier <- true // Signal arrival
    <-barrier      // Wait for all to arrive
    fmt.Printf("Worker %d: Past barrier!\n", id)
}

func main() {
    const numWorkers = 3
    barrier := make(chan bool)
    var wg sync.WaitGroup
    
    // Start workers
    for i := 1; i <= numWorkers; i++ {
        wg.Add(1)
        go worker(i, barrier, &wg)
    }
    
    // Collect all arrivals
    for i := 0; i < numWorkers; i++ {
        <-barrier
    }
    
    // Release all workers
    for i := 0; i < numWorkers; i++ {
        barrier <- true
    }
    
    wg.Wait()
}
```

---

## Buffered Channel Patterns

### Pattern 1: Semaphore

Buffered channels can be used as semaphores to limit concurrency.

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func worker(id int, semaphore chan struct{}, wg *sync.WaitGroup) {
    defer wg.Done()
    
    // Acquire semaphore
    semaphore <- struct{}{}
    defer func() { <-semaphore }() // Release semaphore
    
    fmt.Printf("Worker %d: Starting\n", id)
    time.Sleep(1 * time.Second)
    fmt.Printf("Worker %d: Done\n", id)
}

func main() {
    const maxConcurrent = 2
    semaphore := make(chan struct{}, maxConcurrent) // Buffered
    var wg sync.WaitGroup
    
    // Start 5 workers, but only 2 can run at once
    for i := 1; i <= 5; i++ {
        wg.Add(1)
        go worker(i, semaphore, &wg)
    }
    
    wg.Wait()
}
```

### Pattern 2: Job Queue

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
        time.Sleep(500 * time.Millisecond)
        results <- job * 2
    }
}

func main() {
    const numWorkers = 3
    const numJobs = 10
    
    jobs := make(chan int, numJobs)      // Buffered
    results := make(chan int, numJobs)  // Buffered
    var wg sync.WaitGroup
    
    // Start workers
    for i := 1; i <= numWorkers; i++ {
        wg.Add(1)
        go worker(i, jobs, results, &wg)
    }
    
    // Send all jobs (non-blocking if buffered)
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

### Pattern 3: Rate Limiting

```go
package main

import (
    "fmt"
    "time"
)

func rateLimiter(limit int, interval time.Duration) chan struct{} {
    ticker := time.NewTicker(interval)
    limiter := make(chan struct{}, limit)
    
    go func() {
        for range ticker.C {
            for i := 0; i < limit; i++ {
                select {
                case limiter <- struct{}{}:
                default:
                }
            }
        }
    }()
    
    return limiter
}

func apiCall(id int, limiter chan struct{}) {
    <-limiter // Wait for token
    fmt.Printf("API call %d: Executing\n", id)
    time.Sleep(100 * time.Millisecond)
}

func main() {
    // Allow 5 calls per second
    limiter := rateLimiter(5, time.Second)
    
    for i := 1; i <= 20; i++ {
        go apiCall(i, limiter)
    }
    
    time.Sleep(5 * time.Second)
}
```

---

## Channel Directions

### Send-Only Channel Pattern

```go
package main

import (
    "fmt"
    "time"
)

func producer(ch chan<- int) {
    for i := 1; i <= 5; i++ {
        fmt.Printf("Producing: %d\n", i)
        ch <- i
        time.Sleep(200 * time.Millisecond)
    }
    close(ch)
}

func main() {
    ch := make(chan int, 3)
    producer(ch)
    
    for value := range ch {
        fmt.Printf("Received: %d\n", value)
    }
}
```

### Receive-Only Channel Pattern

```go
package main

import (
    "fmt"
    "time"
)

func consumer(ch <-chan int) {
    for value := range ch {
        fmt.Printf("Consuming: %d\n", value)
        time.Sleep(300 * time.Millisecond)
    }
    fmt.Println("Consumer: Done")
}

func main() {
    ch := make(chan int, 3)
    
    // Send values
    go func() {
        for i := 1; i <= 5; i++ {
            ch <- i
        }
        close(ch)
    }()
    
    consumer(ch)
}
```

### Converting Channel Directions

```go
package main

import "fmt"

func sendOnly(ch chan<- int) {
    ch <- 42
}

func receiveOnly(ch <-chan int) {
    value := <-ch
    fmt.Println("Received:", value)
}

func main() {
    ch := make(chan int, 1)
    
    // Bidirectional can be passed to directional
    sendOnly(ch)    // ch is bidirectional, but function expects send-only
    receiveOnly(ch) // ch is bidirectional, but function expects receive-only
    
    // Directional channels cannot be converted back
    // var sendCh chan<- int = ch  // OK
    // var recvCh <-chan int = ch  // OK
    // var bidir chan int = sendCh // Compile error!
}
```

---

## Channel as First-Class Values

### Passing Channels as Arguments

```go
package main

import "fmt"

func process(data int, resultChan chan int) {
    result := data * 2
    resultChan <- result
}

func main() {
    resultChan := make(chan int, 3)
    
    go process(10, resultChan)
    go process(20, resultChan)
    go process(30, resultChan)
    
    for i := 0; i < 3; i++ {
        fmt.Println(<-resultChan)
    }
}
```

### Returning Channels

```go
package main

import (
    "fmt"
    "time"
)

func generator() <-chan int {
    ch := make(chan int)
    
    go func() {
        for i := 1; i <= 5; i++ {
            ch <- i
            time.Sleep(200 * time.Millisecond)
        }
        close(ch)
    }()
    
    return ch
}

func main() {
    numbers := generator()
    
    for num := range numbers {
        fmt.Printf("Number: %d\n", num)
    }
}
```

### Storing Channels in Data Structures

```go
package main

import "fmt"

type Worker struct {
    ID      int
    JobChan chan int
    Done    chan bool
}

func (w *Worker) Start() {
    for job := range w.JobChan {
        fmt.Printf("Worker %d: Processing job %d\n", w.ID, job)
    }
    w.Done <- true
}

func main() {
    workers := make([]Worker, 3)
    
    for i := 0; i < 3; i++ {
        workers[i] = Worker{
            ID:      i + 1,
            JobChan: make(chan int),
            Done:    make(chan bool),
        }
        go workers[i].Start()
    }
    
    // Send jobs
    for i, worker := range workers {
        worker.JobChan <- i + 1
    }
    
    // Close job channels
    for _, worker := range workers {
        close(worker.JobChan)
    }
    
    // Wait for workers
    for _, worker := range workers {
        <-worker.Done
    }
}
```

---

## Channel of Channels

### Pattern: Dynamic Worker Creation

```go
package main

import (
    "fmt"
    "time"
)

func worker(id int, jobChan <-chan int, resultChan chan<- int) {
    for job := range jobChan {
        fmt.Printf("Worker %d: Processing %d\n", id, job)
        time.Sleep(500 * time.Millisecond)
        resultChan <- job * 2
    }
}

func dispatcher(workerChans chan chan int, jobs <-chan int) {
    var workers []chan int
    
    for {
        select {
        case workerChan := <-workerChans:
            workers = append(workers, workerChan)
        case job := <-jobs:
            if len(workers) > 0 {
                // Distribute job to first available worker
                workers[0] <- job
                workers = workers[1:]
            }
        }
    }
}

func main() {
    jobs := make(chan int, 10)
    results := make(chan int, 10)
    workerChans := make(chan chan int)
    
    // Create workers
    for i := 1; i <= 3; i++ {
        jobChan := make(chan int)
        go worker(i, jobChan, results)
        workerChans <- jobChan
    }
    
    // Start dispatcher
    go dispatcher(workerChans, jobs)
    
    // Send jobs
    for i := 1; i <= 10; i++ {
        jobs <- i
    }
    
    time.Sleep(5 * time.Second)
}
```

### Pattern: Request Router

```go
package main

import "fmt"

type Request struct {
    Data  string
    Reply chan string
}

func router(requests <-chan Request, workers chan chan Request) {
    var workerQueue []chan Request
    
    for {
        select {
        case worker := <-workers:
            workerQueue = append(workerQueue, worker)
        case req := <-requests:
            if len(workerQueue) > 0 {
                worker := workerQueue[0]
                workerQueue = workerQueue[1:]
                worker <- req
            }
        }
    }
}

func worker(id int, workerChan chan chan Request) {
    myChan := make(chan Request)
    workerChan <- myChan // Register with router
    
    for req := range myChan {
        req.Reply <- fmt.Sprintf("Worker %d processed: %s", id, req.Data)
    }
}

func main() {
    requests := make(chan Request)
    workers := make(chan chan Request)
    
    // Start router
    go router(requests, workers)
    
    // Start workers
    for i := 1; i <= 3; i++ {
        go worker(i, workers)
    }
    
    // Send requests
    for i := 1; i <= 5; i++ {
        reply := make(chan string)
        requests <- Request{
            Data:  fmt.Sprintf("Request %d", i),
            Reply: reply,
        }
        fmt.Println(<-reply)
    }
}
```

---

## Common Patterns

### Pattern 1: Done Channel

```go
package main

import (
    "fmt"
    "time"
)

func worker(done <-chan bool) {
    for {
        select {
        case <-done:
            fmt.Println("Worker: Stopping")
            return
        default:
            fmt.Println("Worker: Working...")
            time.Sleep(500 * time.Millisecond)
        }
    }
}

func main() {
    done := make(chan bool)
    
    go worker(done)
    
    time.Sleep(2 * time.Second)
    close(done) // Signal stop
    
    time.Sleep(500 * time.Millisecond)
}
```

### Pattern 2: Result and Error Channels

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

### Pattern 3: Multiplexing

```go
package main

import (
    "fmt"
    "time"
)

func source(name string, ch chan<- string) {
    for i := 1; i <= 3; i++ {
        ch <- fmt.Sprintf("%s: message %d", name, i)
        time.Sleep(200 * time.Millisecond)
    }
    close(ch)
}

func multiplex(ch1, ch2 <-chan string, output chan<- string) {
    for {
        select {
        case msg, ok := <-ch1:
            if !ok {
                ch1 = nil // Disable this case
            } else {
                output <- msg
            }
        case msg, ok := <-ch2:
            if !ok {
                ch2 = nil // Disable this case
            } else {
                output <- msg
            }
        }
        
        if ch1 == nil && ch2 == nil {
            close(output)
            return
        }
    }
}

func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)
    output := make(chan string)
    
    go source("Source1", ch1)
    go source("Source2", ch2)
    go multiplex(ch1, ch2, output)
    
    for msg := range output {
        fmt.Println(msg)
    }
}
```

---

## Summary

**Key Patterns:**

1. **Unbuffered Channels**: Synchronization, request-response
2. **Buffered Channels**: Semaphores, job queues, rate limiting
3. **Channel Directions**: Type safety, clear intent
4. **First-Class Channels**: Pass, return, store channels
5. **Channel of Channels**: Dynamic routing, worker pools

**When to Use:**

- **Unbuffered**: Need synchronization, guaranteed delivery
- **Buffered**: Need throughput, bursty traffic, semaphores
- **Send-only**: Producer functions
- **Receive-only**: Consumer functions

**Next Steps:**

- **[Select Statement](./06-select-statement.md)** - Working with multiple channels
- **[Advanced Channels](./07-channels-advanced.md)** - Complex channel patterns


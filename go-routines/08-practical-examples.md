# Practical Examples

## Table of Contents
- [Web Server with Goroutines](#web-server-with-goroutines)
- [Concurrent File Processing](#concurrent-file-processing)
- [API Client with Timeouts](#api-client-with-timeouts)
- [Event Processing](#event-processing)
- [Background Jobs](#background-jobs)
- [Real-Time Data Processing](#real-time-data-processing)
- [Complete Working Examples](#complete-working-examples)

---

## Web Server with Goroutines

### Basic HTTP Server

```go
package main

import (
    "fmt"
    "net/http"
    "time"
)

func handler(w http.ResponseWriter, r *http.Request) {
    // Simulate work
    time.Sleep(100 * time.Millisecond)
    fmt.Fprintf(w, "Hello from goroutine!")
}

func main() {
    http.HandleFunc("/", handler)
    
    fmt.Println("Server starting on :8080")
    http.ListenAndServe(":8080", nil)
}
```

### Server with Request Tracking

```go
package main

import (
    "fmt"
    "net/http"
    "sync"
    "time"
)

type Server struct {
    requestCount int64
    mutex        sync.Mutex
}

func (s *Server) handler(w http.ResponseWriter, r *http.Request) {
    s.mutex.Lock()
    s.requestCount++
    count := s.requestCount
    s.mutex.Unlock()
    
    // Simulate processing
    time.Sleep(50 * time.Millisecond)
    
    fmt.Fprintf(w, "Request #%d processed", count)
}

func (s *Server) statsHandler(w http.ResponseWriter, r *http.Request) {
    s.mutex.Lock()
    count := s.requestCount
    s.mutex.Unlock()
    
    fmt.Fprintf(w, "Total requests: %d", count)
}

func main() {
    server := &Server{}
    
    http.HandleFunc("/", server.handler)
    http.HandleFunc("/stats", server.statsHandler)
    
    fmt.Println("Server starting on :8080")
    http.ListenAndServe(":8080", nil)
}
```

### Server with Worker Pool

```go
package main

import (
    "fmt"
    "net/http"
    "sync"
    "time"
)

type Job struct {
    Request *http.Request
    Writer  http.ResponseWriter
    Done    chan bool
}

type Server struct {
    workers int
    jobs    chan Job
    wg      sync.WaitGroup
}

func NewServer(workers int) *Server {
    s := &Server{
        workers: workers,
        jobs:    make(chan Job, 100),
    }
    
    // Start worker pool
    for i := 0; i < workers; i++ {
        s.wg.Add(1)
        go s.worker(i)
    }
    
    return s
}

func (s *Server) worker(id int) {
    defer s.wg.Done()
    
    for job := range s.jobs {
        // Process request
        time.Sleep(100 * time.Millisecond)
        fmt.Fprintf(job.Writer, "Worker %d processed request", id)
        job.Done <- true
    }
}

func (s *Server) handler(w http.ResponseWriter, r *http.Request) {
    done := make(chan bool)
    s.jobs <- Job{Request: r, Writer: w, Done: done}
    <-done
}

func main() {
    server := NewServer(5)
    
    http.HandleFunc("/", server.handler)
    
    fmt.Println("Server starting on :8080")
    http.ListenAndServe(":8080", nil)
}
```

---

## Concurrent File Processing

### Process Multiple Files

```go
package main

import (
    "fmt"
    "io/ioutil"
    "path/filepath"
    "sync"
    "time"
)

type FileResult struct {
    Path    string
    Size    int
    Error   error
}

func processFile(path string, results chan<- FileResult, wg *sync.WaitGroup) {
    defer wg.Done()
    
    data, err := ioutil.ReadFile(path)
    if err != nil {
        results <- FileResult{Path: path, Error: err}
        return
    }
    
    // Simulate processing
    time.Sleep(100 * time.Millisecond)
    
    results <- FileResult{
        Path: path,
        Size: len(data),
        Error: nil,
    }
}

func main() {
    files := []string{
        "file1.txt",
        "file2.txt",
        "file3.txt",
    }
    
    results := make(chan FileResult, len(files))
    var wg sync.WaitGroup
    
    start := time.Now()
    
    for _, file := range files {
        wg.Add(1)
        go processFile(file, results, &wg)
    }
    
    go func() {
        wg.Wait()
        close(results)
    }()
    
    for result := range results {
        if result.Error != nil {
            fmt.Printf("Error processing %s: %v\n", result.Path, result.Error)
        } else {
            fmt.Printf("Processed %s: %d bytes\n", result.Path, result.Size)
        }
    }
    
    fmt.Printf("Total time: %v\n", time.Since(start))
}
```

### Recursive Directory Processing

```go
package main

import (
    "fmt"
    "io/ioutil"
    "path/filepath"
    "sync"
)

type FileInfo struct {
    Path string
    Size int64
}

func processDirectory(root string) <-chan FileInfo {
    files := make(chan FileInfo)
    var wg sync.WaitGroup
    
    wg.Add(1)
    go func() {
        defer wg.Done()
        filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
            if err != nil {
                return err
            }
            if !info.IsDir() {
                files <- FileInfo{Path: path, Size: info.Size()}
            }
            return nil
        })
    }()
    
    go func() {
        wg.Wait()
        close(files)
    }()
    
    return files
}

func main() {
    files := processDirectory(".")
    
    totalSize := int64(0)
    count := 0
    
    for file := range files {
        totalSize += file.Size
        count++
        fmt.Printf("%s: %d bytes\n", file.Path, file.Size)
    }
    
    fmt.Printf("Total: %d files, %d bytes\n", count, totalSize)
}
```

---

## API Client with Timeouts

### Basic API Client

```go
package main

import (
    "context"
    "fmt"
    "io/ioutil"
    "net/http"
    "time"
)

func fetchURL(ctx context.Context, url string) ([]byte, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }
    
    client := &http.Client{Timeout: 5 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    return ioutil.ReadAll(resp.Body)
}

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    
    data, err := fetchURL(ctx, "https://api.example.com/data")
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }
    
    fmt.Printf("Data: %s\n", string(data))
}
```

### Concurrent API Calls

```go
package main

import (
    "context"
    "fmt"
    "io/ioutil"
    "net/http"
    "sync"
    "time"
)

type Result struct {
    URL   string
    Data  []byte
    Error error
}

func fetchURL(ctx context.Context, url string) Result {
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return Result{URL: url, Error: err}
    }
    
    client := &http.Client{Timeout: 5 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return Result{URL: url, Error: err}
    }
    defer resp.Body.Close()
    
    data, err := ioutil.ReadAll(resp.Body)
    if err != nil {
        return Result{URL: url, Error: err}
    }
    
    return Result{URL: url, Data: data, Error: nil}
}

func main() {
    urls := []string{
        "https://api.example.com/data1",
        "https://api.example.com/data2",
        "https://api.example.com/data3",
    }
    
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    
    results := make(chan Result, len(urls))
    var wg sync.WaitGroup
    
    for _, url := range urls {
        wg.Add(1)
        go func(u string) {
            defer wg.Done()
            results <- fetchURL(ctx, u)
        }(url)
    }
    
    go func() {
        wg.Wait()
        close(results)
    }()
    
    for result := range results {
        if result.Error != nil {
            fmt.Printf("Error fetching %s: %v\n", result.URL, result.Error)
        } else {
            fmt.Printf("Success: %s (%d bytes)\n", result.URL, len(result.Data))
        }
    }
}
```

---

## Event Processing

### Event Bus Implementation

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

type Event struct {
    Type string
    Data interface{}
}

type EventBus struct {
    handlers map[string][]chan Event
    mutex    sync.RWMutex
}

func NewEventBus() *EventBus {
    return &EventBus{
        handlers: make(map[string][]chan Event),
    }
}

func (eb *EventBus) Subscribe(eventType string) <-chan Event {
    eb.mutex.Lock()
    defer eb.mutex.Unlock()
    
    ch := make(chan Event, 10)
    eb.handlers[eventType] = append(eb.handlers[eventType], ch)
    
    return ch
}

func (eb *EventBus) Publish(event Event) {
    eb.mutex.RLock()
    defer eb.mutex.RUnlock()
    
    handlers := eb.handlers[event.Type]
    for _, ch := range handlers {
        select {
        case ch <- event:
        default:
            // Channel full, skip
        }
    }
}

func main() {
    bus := NewEventBus()
    
    // Subscribe to events
    userEvents := bus.Subscribe("user.created")
    orderEvents := bus.Subscribe("order.created")
    
    // Event handlers
    go func() {
        for event := range userEvents {
            fmt.Printf("User event: %+v\n", event.Data)
        }
    }()
    
    go func() {
        for event := range orderEvents {
            fmt.Printf("Order event: %+v\n", event.Data)
        }
    }()
    
    // Publish events
    bus.Publish(Event{Type: "user.created", Data: "User 123"})
    bus.Publish(Event{Type: "order.created", Data: "Order 456"})
    
    time.Sleep(100 * time.Millisecond)
}
```

---

## Background Jobs

### Job Queue

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

type Job struct {
    ID   int
    Data string
}

type JobQueue struct {
    jobs    chan Job
    workers int
    wg      sync.WaitGroup
}

func NewJobQueue(workers int, queueSize int) *JobQueue {
    return &JobQueue{
        jobs:    make(chan Job, queueSize),
        workers: workers,
    }
}

func (jq *JobQueue) Start() {
    for i := 0; i < jq.workers; i++ {
        jq.wg.Add(1)
        go jq.worker(i)
    }
}

func (jq *JobQueue) worker(id int) {
    defer jq.wg.Done()
    
    for job := range jq.jobs {
        fmt.Printf("Worker %d: Processing job %d\n", id, job.ID)
        time.Sleep(500 * time.Millisecond)
        fmt.Printf("Worker %d: Completed job %d\n", id, job.ID)
    }
}

func (jq *JobQueue) AddJob(job Job) {
    jq.jobs <- job
}

func (jq *JobQueue) Stop() {
    close(jq.jobs)
    jq.wg.Wait()
}

func main() {
    queue := NewJobQueue(3, 10)
    queue.Start()
    
    // Add jobs
    for i := 1; i <= 10; i++ {
        queue.AddJob(Job{ID: i, Data: fmt.Sprintf("data-%d", i)})
    }
    
    time.Sleep(3 * time.Second)
    queue.Stop()
}
```

### Scheduled Jobs

```go
package main

import (
    "fmt"
    "time"
)

type ScheduledJob struct {
    Name     string
    Interval time.Duration
    Task     func()
    stop     chan bool
}

func NewScheduledJob(name string, interval time.Duration, task func()) *ScheduledJob {
    return &ScheduledJob{
        Name:     name,
        Interval: interval,
        Task:     task,
        stop:     make(chan bool),
    }
}

func (sj *ScheduledJob) Start() {
    ticker := time.NewTicker(sj.Interval)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            sj.Task()
        case <-sj.stop:
            fmt.Printf("Job %s stopped\n", sj.Name)
            return
        }
    }
}

func (sj *ScheduledJob) Stop() {
    close(sj.stop)
}

func main() {
    job1 := NewScheduledJob("Cleanup", 2*time.Second, func() {
        fmt.Println("Running cleanup task")
    })
    
    job2 := NewScheduledJob("Backup", 3*time.Second, func() {
        fmt.Println("Running backup task")
    })
    
    go job1.Start()
    go job2.Start()
    
    time.Sleep(10 * time.Second)
    
    job1.Stop()
    job2.Stop()
    
    time.Sleep(1 * time.Second)
}
```

---

## Real-Time Data Processing

### Data Stream Processor

```go
package main

import (
    "fmt"
    "math/rand"
    "time"
)

type DataPoint struct {
    Timestamp time.Time
    Value     float64
}

func generateData(stream chan<- DataPoint) {
    ticker := time.NewTicker(100 * time.Millisecond)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            stream <- DataPoint{
                Timestamp: time.Now(),
                Value:     rand.Float64() * 100,
            }
        }
    }
}

func processData(input <-chan DataPoint, output chan<- float64) {
    var sum float64
    count := 0
    
    ticker := time.NewTicker(1 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case data := <-input:
            sum += data.Value
            count++
        case <-ticker.C:
            if count > 0 {
                avg := sum / float64(count)
                output <- avg
                sum = 0
                count = 0
            }
        }
    }
}

func main() {
    dataStream := make(chan DataPoint, 100)
    averages := make(chan float64, 10)
    
    go generateData(dataStream)
    go processData(dataStream, averages)
    
    for i := 0; i < 5; i++ {
        avg := <-averages
        fmt.Printf("Average: %.2f\n", avg)
    }
}
```

### Real-Time Aggregation

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

type Metric struct {
    Name  string
    Value float64
    Time  time.Time
}

type Aggregator struct {
    metrics chan Metric
    window  time.Duration
    data    map[string][]Metric
    mutex   sync.RWMutex
}

func NewAggregator(window time.Duration) *Aggregator {
    agg := &Aggregator{
        metrics: make(chan Metric, 100),
        window:  window,
        data:    make(map[string][]Metric),
    }
    
    go agg.process()
    go agg.cleanup()
    
    return agg
}

func (a *Aggregator) Add(metric Metric) {
    a.metrics <- metric
}

func (a *Aggregator) process() {
    for metric := range a.metrics {
        a.mutex.Lock()
        a.data[metric.Name] = append(a.data[metric.Name], metric)
        a.mutex.Unlock()
    }
}

func (a *Aggregator) cleanup() {
    ticker := time.NewTicker(1 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        a.mutex.Lock()
        cutoff := time.Now().Add(-a.window)
        
        for name, metrics := range a.data {
            filtered := []Metric{}
            for _, m := range metrics {
                if m.Time.After(cutoff) {
                    filtered = append(filtered, m)
                }
            }
            a.data[name] = filtered
        }
        a.mutex.Unlock()
    }
}

func (a *Aggregator) GetAverage(name string) float64 {
    a.mutex.RLock()
    defer a.mutex.RUnlock()
    
    metrics := a.data[name]
    if len(metrics) == 0 {
        return 0
    }
    
    var sum float64
    for _, m := range metrics {
        sum += m.Value
    }
    
    return sum / float64(len(metrics))
}

func main() {
    agg := NewAggregator(5 * time.Second)
    
    // Simulate metrics
    go func() {
        for i := 0; i < 100; i++ {
            agg.Add(Metric{
                Name:  "temperature",
                Value: float64(20 + i%10),
                Time:  time.Now(),
            })
            time.Sleep(100 * time.Millisecond)
        }
    }()
    
    // Report averages
    ticker := time.NewTicker(1 * time.Second)
    defer ticker.Stop()
    
    for i := 0; i < 10; i++ {
        <-ticker.C
        avg := agg.GetAverage("temperature")
        fmt.Printf("Average temperature: %.2f\n", avg)
    }
}
```

---

## Complete Working Examples

### Example: Concurrent Web Scraper

```go
package main

import (
    "fmt"
    "io/ioutil"
    "net/http"
    "sync"
    "time"
)

type ScrapeResult struct {
    URL   string
    Size  int
    Error error
}

func scrapeURL(url string, results chan<- ScrapeResult, semaphore chan struct{}, wg *sync.WaitGroup) {
    defer wg.Done()
    
    // Acquire semaphore
    semaphore <- struct{}{}
    defer func() { <-semaphore }()
    
    client := &http.Client{Timeout: 5 * time.Second}
    resp, err := client.Get(url)
    if err != nil {
        results <- ScrapeResult{URL: url, Error: err}
        return
    }
    defer resp.Body.Close()
    
    data, err := ioutil.ReadAll(resp.Body)
    if err != nil {
        results <- ScrapeResult{URL: url, Error: err}
        return
    }
    
    results <- ScrapeResult{URL: url, Size: len(data), Error: nil}
}

func main() {
    urls := []string{
        "https://example.com",
        "https://golang.org",
        "https://github.com",
    }
    
    results := make(chan ScrapeResult, len(urls))
    semaphore := make(chan struct{}, 2) // Max 2 concurrent
    var wg sync.WaitGroup
    
    start := time.Now()
    
    for _, url := range urls {
        wg.Add(1)
        go scrapeURL(url, results, semaphore, &wg)
    }
    
    go func() {
        wg.Wait()
        close(results)
    }()
    
    for result := range results {
        if result.Error != nil {
            fmt.Printf("Error scraping %s: %v\n", result.URL, result.Error)
        } else {
            fmt.Printf("Scraped %s: %d bytes\n", result.URL, result.Size)
        }
    }
    
    fmt.Printf("Total time: %v\n", time.Since(start))
}
```

### Example: Pipeline for Data Processing

```go
package main

import (
    "fmt"
    "strings"
    "sync"
)

type Data struct {
    Text string
}

func generateData(count int) <-chan Data {
    out := make(chan Data)
    go func() {
        defer close(out)
        for i := 1; i <= count; i++ {
            out <- Data{Text: fmt.Sprintf("data-%d", i)}
        }
    }()
    return out
}

func transformData(in <-chan Data) <-chan Data {
    out := make(chan Data)
    go func() {
        defer close(out)
        for data := range in {
            data.Text = strings.ToUpper(data.Text)
            out <- data
        }
    }()
    return out
}

func filterData(in <-chan Data) <-chan Data {
    out := make(chan Data)
    go func() {
        defer close(out)
        for data := range in {
            if len(data.Text) > 5 {
                out <- data
            }
        }
    }()
    return out
}

func main() {
    // Create pipeline
    data := generateData(10)
    transformed := transformData(data)
    filtered := filterData(transformed)
    
    // Process results
    for result := range filtered {
        fmt.Printf("Result: %s\n", result.Text)
    }
}
```

---

## Summary

**Practical Applications:**

1. **Web Servers**: Handle concurrent requests
2. **File Processing**: Process multiple files in parallel
3. **API Clients**: Make concurrent API calls with timeouts
4. **Event Processing**: Handle events asynchronously
5. **Background Jobs**: Process jobs in worker pools
6. **Real-Time Processing**: Process streaming data

**Key Patterns Used:**

- Worker pools for controlled concurrency
- Channels for communication
- Context for cancellation and timeouts
- WaitGroups for synchronization
- Semaphores for rate limiting

**Next Steps:**

- **[Best Practices](./09-best-practices-and-pitfalls.md)** - Learn common mistakes and how to avoid them


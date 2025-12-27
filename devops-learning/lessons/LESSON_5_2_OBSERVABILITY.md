# Lesson 5.2: Observability

## Learning Objectives

By the end of this lesson, you will understand:

- Observability vs Monitoring
- Three pillars of observability (Metrics, Logs, Traces)
- Distributed tracing
- How to implement observability for the Expense Tracker application
- Performance monitoring for AI API calls

## Observability vs Monitoring

### Monitoring

**Monitoring** tells you when something is wrong based on known issues.

**Limitations**:
- Only detects known problems
- Reactive approach
- Limited visibility

### Observability

**Observability** allows you to understand system behavior from the outside, even for unknown issues.

**Benefits**:
- Understand unknown issues
- Proactive approach
- Full system visibility

## Three Pillars of Observability

### 1. Metrics

**Metrics** are numerical measurements.

**Expense Tracker Metrics**:
- API request rate
- Response time (p50, p95, p99)
- Error rate
- AI API call latency
- Database query time

### 2. Logs

**Logs** are event records.

**Expense Tracker Logs**:
- API requests with context
- AI API calls with timing
- Database operations
- Error stack traces

### 3. Traces

**Traces** show request flow through the system.

**Expense Tracker Trace**:
```
User Request
  → Frontend (React)
    → Backend API (Node.js)
      → Google Vision API (OCR)
      → OpenAI API (Categorization)
      → MongoDB (Database)
    → Response
```

## Distributed Tracing

### What is Distributed Tracing?

**Distributed tracing** tracks requests across multiple services.

### Implementation

**Using OpenTelemetry**:

```javascript
const { NodeTracerProvider } = require('@opentelemetry/node');
const { SimpleSpanProcessor } = require('@opentelemetry/tracing');
const { JaegerExporter } = require('@opentelemetry/exporter-jaeger');

const provider = new NodeTracerProvider();
provider.addSpanProcessor(new SimpleSpanProcessor(new JaegerExporter()));
provider.register();
```

**Expense Tracker**: Trace requests from frontend through backend to AI services.

## Expense Tracker: Observability Implementation

### Tracing API Requests

```javascript
// Trace receipt processing
const span = tracer.startSpan('process_receipt');
span.setAttribute('user_id', userId);
span.setAttribute('receipt_id', receiptId);

try {
  // OCR processing
  const ocrSpan = tracer.startSpan('google_vision_ocr');
  const text = await googleVisionAPI.extractText(image);
  ocrSpan.end();
  
  // Categorization
  const catSpan = tracer.startSpan('openai_categorize');
  const category = await openAIAPI.categorize(text);
  catSpan.end();
  
  span.setStatus({ code: SpanStatusCode.OK });
} catch (error) {
  span.setStatus({ code: SpanStatusCode.ERROR });
  span.recordException(error);
} finally {
  span.end();
}
```

### Performance Monitoring for AI APIs

**Track**:
- Google Vision API latency
- OpenAI API latency
- Total processing time
- Success/failure rates

**Alert**:
- AI API latency > 5 seconds
- AI API error rate > 5%

## Key Takeaways

1. **Observability** > Monitoring for unknown issues
2. **Three pillars**: Metrics, Logs, Traces
3. **Distributed tracing** shows request flow
4. **Monitor AI API calls** for performance
5. **Full visibility** into system behavior

---

**Next Lesson**: [Lesson 6.1: Security in DevOps](LESSON_6_1_SECURITY_DEVOPS.md)


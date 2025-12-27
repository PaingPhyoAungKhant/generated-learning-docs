# Lesson 5.1: Monitoring & Logging

## Learning Objectives

By the end of this lesson, you will understand:

- Monitoring fundamentals (metrics, logs, traces)
- Application Performance Monitoring (APM)
- Log aggregation and management
- Alerting strategies
- How to implement monitoring for the Expense Tracker application
- Error tracking and uptime monitoring

## What is Monitoring?

### Definition

**Monitoring** is the process of observing and measuring system behavior to ensure it's working correctly and performing well.

### Why Monitor?

- **Detect Issues**: Find problems before users do
- **Performance**: Ensure fast response times
- **Availability**: Track uptime
- **Capacity**: Plan for growth
- **Costs**: Track resource usage

## Monitoring Fundamentals

### Metrics

**Metrics** are numerical measurements over time.

**Key Metrics**:
- **Response Time**: How fast requests are handled
- **Error Rate**: Percentage of failed requests
- **Throughput**: Requests per second
- **CPU/Memory**: Resource usage

**Expense Tracker Metrics**:
- API response time (target: < 200ms)
- Error rate (target: < 0.1%)
- Receipt processing time
- AI API call latency

### Logs

**Logs** are records of events.

**Log Levels**:
- **Error**: Critical issues
- **Warn**: Potential problems
- **Info**: General information
- **Debug**: Detailed debugging

**Expense Tracker Logging**:
```javascript
// Using Winston
const winston = require('winston');

const logger = winston.createLogger({
  level: 'info',
  format: winston.format.json(),
  transports: [
    new winston.transports.File({ filename: 'error.log', level: 'error' }),
    new winston.transports.File({ filename: 'combined.log' })
  ]
});

// Log API requests
logger.info('API request', { method: 'POST', path: '/api/receipts', userId: '123' });
```

### Traces

**Traces** show the path of a request through the system.

**Expense Tracker Trace**:
```
Frontend → Backend API → Google Vision API → Database → Response
```

## Application Performance Monitoring (APM)

### What is APM?

**APM** tools monitor application performance and provide insights.

### APM Tools

- **New Relic**: Comprehensive APM
- **Datadog**: Monitoring and APM
- **Sentry**: Error tracking
- **Google Cloud Monitoring**: Cloud-native monitoring

**Expense Tracker**: Use Sentry for error tracking, Cloud Monitoring for metrics.

## Log Aggregation

### Centralized Logging

**Tools**:
- **ELK Stack**: Elasticsearch, Logstash, Kibana
- **Loki**: Log aggregation by Grafana
- **CloudWatch**: AWS logging
- **Cloud Logging**: Google Cloud logging

**Expense Tracker**: Use Cloud Logging for centralized logs.

## Alerting

### When to Alert

- **Critical Errors**: Application failures
- **High Error Rate**: > 1% errors
- **Slow Response**: > 500ms response time
- **Downtime**: Service unavailable

### Alert Channels

- Email
- Slack
- PagerDuty
- SMS

**Expense Tracker Alerts**:
- Error rate > 1% → Slack notification
- Response time > 500ms → Email alert
- Service down → PagerDuty

## Expense Tracker: Monitoring Implementation

### Error Tracking with Sentry

```javascript
const Sentry = require('@sentry/node');

Sentry.init({
  dsn: process.env.SENTRY_DSN,
  environment: process.env.NODE_ENV,
});

// Capture errors
try {
  // code
} catch (error) {
  Sentry.captureException(error);
}
```

### Uptime Monitoring

Use services like:
- **UptimeRobot**: Free uptime monitoring
- **Pingdom**: Uptime and performance
- **StatusCake**: Uptime monitoring

**Expense Tracker**: Monitor API endpoint every 5 minutes.

### Performance Monitoring

**Google Cloud Monitoring**:
- Track API latency
- Monitor error rates
- Track resource usage
- Set up dashboards

## Key Takeaways

1. **Monitor metrics, logs, and traces**
2. **Set up alerts** for critical issues
3. **Centralize logs** for easier debugging
4. **Track performance** metrics
5. **Use APM tools** for insights

---

**Next Lesson**: [Lesson 5.2: Observability](LESSON_5_2_OBSERVABILITY.md)


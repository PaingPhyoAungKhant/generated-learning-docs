# Lesson 8.1: Cost Optimization

## Learning Objectives

By the end of this lesson, you will understand:

- Cloud cost optimization strategies
- Resource right-sizing
- Auto-scaling configuration
- How to optimize costs for the Expense Tracker application
- AI API cost optimization
- Monitoring and reducing costs

## Cost Optimization Strategies

### 1. Right-Sizing Resources

**Match resources to actual needs**:
- Don't over-provision
- Monitor usage
- Adjust based on metrics

**Expense Tracker**:
- Cloud Run: Start with 1 CPU, 512MB RAM
- Scale based on traffic
- MongoDB Atlas: Start with M0 (free tier)

### 2. Auto-Scaling

**Scale down when not needed**:
- Cloud Run: Scales to zero
- Only pay for what you use
- Automatic scaling

**Expense Tracker**: Cloud Run auto-scales, pay per request.

### 3. Reserved Instances

**Commit to longer terms** for discounts:
- Not applicable for Cloud Run (serverless)
- Consider for databases if needed

### 4. Spot Instances

**Use cheaper, interruptible instances**:
- Not applicable for Cloud Run
- Consider for batch processing

## AI API Cost Optimization

### Caching

**Cache AI API responses**:
```javascript
// Cache OCR results
const cacheKey = `ocr:${imageHash}`;
const cached = await redis.get(cacheKey);
if (cached) return cached;

const result = await googleVisionAPI.extractText(image);
await redis.set(cacheKey, result, 'EX', 3600); // 1 hour
```

**Expense Tracker**: Cache OCR results for duplicate receipts.

### Batching

**Batch API calls** when possible:
- Not always applicable
- Group similar requests

### Rate Limiting

**Limit API calls** per user:
- Free tier: 10 receipts/month
- Paid tiers: Based on plan
- Prevent abuse

## Expense Tracker: Cost Optimization

### Current Costs (Month 6)

- **Google Cloud Run**: ~$10/month (low traffic)
- **MongoDB Atlas**: $0 (free tier) → $9/month (M0)
- **Google Vision API**: ~$33/month
- **OpenAI API**: ~$20/month
- **Vercel**: $0 (free tier)
- **AWS S3**: ~$1/month

**Total**: ~$64/month

### Optimization Strategies

1. **Cache AI results**: Reduce API calls by 30%
2. **Optimize Cloud Run**: Right-size instances
3. **MongoDB Atlas**: Stay on free tier as long as possible
4. **Monitor usage**: Track and optimize

### Target Costs

- **Optimized**: ~$45/month (30% reduction)
- **At scale**: Monitor and adjust

## Monitoring Costs

### Track Spending

- **Cloud Billing**: Monitor daily
- **Set Budget Alerts**: Get notified at thresholds
- **Cost Reports**: Analyze spending

**Expense Tracker**: Set $100/month budget alert.

## Key Takeaways

1. **Right-size resources** to actual needs
2. **Use auto-scaling** to pay per use
3. **Cache AI results** to reduce API calls
4. **Monitor costs** regularly
5. **Optimize continuously** as you scale

---

**Next Lesson**: [Lesson 8.2: Disaster Recovery](LESSON_8_2_DISASTER_RECOVERY.md)


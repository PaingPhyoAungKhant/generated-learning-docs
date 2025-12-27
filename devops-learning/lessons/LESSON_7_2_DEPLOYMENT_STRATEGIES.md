# Lesson 7.2: Deployment Strategies

## Learning Objectives

By the end of this lesson, you will understand:

- Deployment strategies (Blue-Green, Canary, Rolling)
- Feature flags
- Rollback strategies
- How to implement zero-downtime deployments for Expense Tracker
- Gradual rollout strategies

## Deployment Strategies

### 1. Blue-Green Deployment

**How it Works**:
- **Blue**: Current production
- **Green**: New version
- Switch traffic from Blue to Green
- Keep Blue as backup

**Benefits**:
- Instant rollback
- Zero downtime
- Easy to test

**Expense Tracker**: Use for major releases.

### 2. Canary Deployment

**How it Works**:
- Deploy new version to small percentage
- Monitor for issues
- Gradually increase traffic
- Full rollout if successful

**Benefits**:
- Low risk
- Early issue detection
- Gradual rollout

**Expense Tracker**: Use for new features.

### 3. Rolling Deployment

**How it Works**:
- Deploy new version to subset of instances
- Gradually replace all instances
- No downtime

**Benefits**:
- No downtime
- Resource efficient
- Standard approach

**Expense Tracker**: Default for Cloud Run.

## Feature Flags

### What are Feature Flags?

**Feature flags** allow enabling/disabling features without code changes.

### Implementation

```javascript
// Feature flag service
const features = {
  newReceiptUI: process.env.FEATURE_NEW_RECEIPT_UI === 'true',
  aiCategorization: process.env.FEATURE_AI_CATEGORIZATION === 'true'
};

// Use feature flag
if (features.newReceiptUI) {
  return <NewReceiptUI />;
} else {
  return <OldReceiptUI />;
}
```

**Expense Tracker**: Use for gradual feature rollouts.

## Rollback Strategies

### When to Rollback

- High error rate
- Performance degradation
- Critical bugs
- User complaints

### How to Rollback

1. **Instant Rollback**: Switch to previous version
2. **Database Rollback**: Revert migrations
3. **Configuration Rollback**: Revert config changes

**Expense Tracker**: 
- Cloud Run: Deploy previous image
- Database: Run down migrations
- Monitor after rollback

## Zero-Downtime Deployments

### Requirements

- Multiple instances
- Health checks
- Load balancing
- Graceful shutdown

**Expense Tracker**: Cloud Run handles this automatically.

## Key Takeaways

1. **Choose strategy** based on risk tolerance
2. **Use feature flags** for gradual rollouts
3. **Plan rollbacks** before deploying
4. **Monitor** during deployments
5. **Test** deployment process

---

**Next Lesson**: [Lesson 8.1: Cost Optimization](LESSON_8_1_COST_OPTIMIZATION.md)


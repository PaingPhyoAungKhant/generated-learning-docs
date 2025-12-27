# Lesson 2.1: CI/CD Fundamentals

## Learning Objectives

By the end of this lesson, you will understand:

- What Continuous Integration (CI) is
- What Continuous Delivery and Deployment (CD) are
- The difference between Continuous Delivery and Continuous Deployment
- CI/CD pipeline stages and components
- How to design CI/CD pipelines
- How CI/CD applies to the Expense Tracker application

## What is CI/CD?

### Continuous Integration (CI)

**Definition**: The practice of frequently integrating code changes into a shared repository, where automated builds and tests run.

**Key Principles**:
- Developers commit code frequently (multiple times per day)
- Each commit triggers automated build and test
- Problems are detected early
- Fast feedback to developers

**Benefits**:
- Early bug detection
- Reduced integration problems
- Faster development cycles
- Higher code quality

### Continuous Delivery (CD)

**Definition**: Automatically preparing code changes for release to production. Code is always in a deployable state.

**Key Principles**:
- Every change is automatically built, tested, and prepared for release
- Deployment to production is **manual** (one-click deploy)
- Code is always production-ready

**Benefits**:
- Low-risk releases
- Faster time to market
- Reliable releases
- Quick rollback capability

### Continuous Deployment

**Definition**: Automatically deploying every change that passes tests to production. No manual approval needed.

**Key Principles**:
- Every change automatically goes to production
- Requires high confidence in tests
- Often uses feature flags for safety

**Benefits**:
- Fastest time to market
- Continuous user value delivery
- Reduced deployment stress
- Faster feedback loops

### CI vs CD vs Continuous Deployment

**Comparison**:

| Aspect | CI | Continuous Delivery | Continuous Deployment |
|--------|----|---------------------|----------------------|
| **Automation** | Build + Test | Build + Test + Prepare | Build + Test + Deploy |
| **Manual Step** | None | Deployment approval | None |
| **Risk** | Low | Medium | Higher (mitigated by tests) |
| **Speed** | Fast | Fast | Fastest |
| **Best For** | All projects | Most projects | Mature projects |

## CI/CD Pipeline Stages

A typical CI/CD pipeline consists of these stages:

```
Source → Build → Test → Deploy (Staging) → Deploy (Production)
```

### 1. Source Stage

**What**: Detect changes in source code

**Activities**:
- Monitor repository for changes
- Trigger pipeline on commit/merge
- Checkout code

**Expense Tracker Example**:
- GitHub detects push to `main` branch
- Pipeline is triggered
- Code is checked out

### 2. Build Stage

**What**: Compile and package the application

**Activities**:
- Install dependencies
- Compile code
- Create build artifacts
- Package application

**Expense Tracker Example**:
- **Frontend**: `npm install && npm run build`
- **Backend**: `npm install && npm run build`
- Create production bundles
- Build Docker images (if containerized)

### 3. Test Stage

**What**: Run automated tests

**Activities**:
- Unit tests
- Integration tests
- Linting
- Security scans
- Code quality checks

**Expense Tracker Example**:
- Run Jest unit tests for backend
- Run React Testing Library tests for frontend
- Run ESLint
- Run npm audit for security
- Check test coverage (target: >80%)

### 4. Deploy to Staging

**What**: Deploy to staging environment for testing

**Activities**:
- Deploy application
- Run database migrations
- Smoke tests
- Integration tests

**Expense Tracker Example**:
- Deploy frontend to Vercel preview
- Deploy backend to Cloud Run staging
- Run database migrations
- Verify endpoints are working

### 5. Deploy to Production

**What**: Deploy to production environment

**Activities**:
- Deploy application
- Run database migrations
- Health checks
- Monitor for issues

**Expense Tracker Example**:
- Deploy frontend to Vercel production
- Deploy backend to Cloud Run production
- Run database migrations
- Verify health endpoints
- Monitor error rates

## Pipeline as Code

### Definition

**Pipeline as Code** means defining your CI/CD pipeline in code (YAML, JSON, etc.) stored in your repository, rather than configuring it through a UI.

### Benefits

- **Version Controlled**: Pipeline changes are tracked
- **Reproducible**: Same pipeline everywhere
- **Reviewable**: Pipeline changes go through code review
- **Testable**: Can test pipeline changes

### Common Formats

**GitHub Actions**: `.github/workflows/*.yml`
**GitLab CI**: `.gitlab-ci.yml`
**Jenkins**: `Jenkinsfile`
**CircleCI**: `.circleci/config.yml`

## CI/CD Best Practices

### 1. Fast Feedback

**Goal**: Get feedback as quickly as possible

**Practices**:
- Run fast tests first
- Parallelize tests
- Cache dependencies
- Fail fast

**Expense Tracker Example**:
- Run linting first (fast, catches syntax errors)
- Run unit tests in parallel
- Cache `node_modules` between runs
- Stop pipeline on first failure

### 2. Fail Fast

**Goal**: Stop pipeline as soon as something fails

**Practices**:
- Don't continue if tests fail
- Don't deploy if build fails
- Validate early

**Expense Tracker Example**:
- If linting fails, stop pipeline
- If unit tests fail, don't run integration tests
- If build fails, don't deploy

### 3. Idempotency

**Goal**: Running pipeline multiple times produces same result

**Practices**:
- Clean builds
- Deterministic deployments
- No side effects

**Expense Tracker Example**:
- Always start with clean build
- Deployments are repeatable
- Database migrations are idempotent

### 4. Security

**Goal**: Keep secrets and credentials secure

**Practices**:
- Use secrets management
- Never commit secrets
- Rotate credentials regularly
- Limit access

**Expense Tracker Example**:
- Store API keys in GitHub Secrets
- Use environment variables
- Never commit `.env` files
- Use least privilege access

### 5. Visibility

**Goal**: Make pipeline status visible

**Practices**:
- Show pipeline status
- Notify on failures
- Display test results
- Show deployment status

**Expense Tracker Example**:
- GitHub Actions shows status badge
- Slack notifications on failures
- Test coverage reports
- Deployment notifications

## Expense Tracker: CI/CD Pipeline Design

### Application Architecture

```
Frontend (React) → Backend API (Node.js) → MongoDB
                              ↓
                    AI Services (Google Vision, OpenAI)
                              ↓
                    Storage (AWS S3)
```

### Pipeline Requirements

**Frontend Pipeline**:
- Build React app
- Run tests
- Lint code
- Deploy to Vercel

**Backend Pipeline**:
- Build Node.js app
- Run tests
- Build Docker image
- Deploy to Cloud Run

**Database**:
- Run migrations (if needed)

### Frontend CI/CD Pipeline

**Stages**:

1. **Source**: Trigger on push to `main`
2. **Build**: `npm install && npm run build`
3. **Test**: `npm test`
4. **Lint**: `npm run lint`
5. **Deploy**: Deploy to Vercel

**Pipeline Flow**:
```
Push to main
    ↓
Install dependencies
    ↓
Build application
    ↓
Run tests
    ↓
Lint code
    ↓
Deploy to Vercel
    ↓
Verify deployment
```

### Backend CI/CD Pipeline

**Stages**:

1. **Source**: Trigger on push to `main`
2. **Build**: `npm install && npm run build`
3. **Test**: `npm test`
4. **Lint**: `npm run lint`
5. **Security**: `npm audit`
6. **Docker**: Build Docker image
7. **Deploy**: Deploy to Cloud Run

**Pipeline Flow**:
```
Push to main
    ↓
Install dependencies
    ↓
Build application
    ↓
Run tests
    ↓
Lint code
    ↓
Security scan
    ↓
Build Docker image
    ↓
Push to Container Registry
    ↓
Deploy to Cloud Run
    ↓
Run health checks
```

### Environment Strategy

**Environments**:
- **Development**: Local development
- **Staging**: Pre-production testing
- **Production**: Live application

**Expense Tracker Environments**:

**Development**:
- Local MongoDB
- Local file storage
- Test API keys

**Staging**:
- MongoDB Atlas (staging cluster)
- AWS S3 (staging bucket)
- Staging API keys
- Vercel preview deployments
- Cloud Run staging service

**Production**:
- MongoDB Atlas (production cluster)
- AWS S3 (production bucket)
- Production API keys
- Vercel production
- Cloud Run production service

## Pipeline Triggers

### When to Run Pipeline

**Common Triggers**:
- Push to branch
- Pull request opened/updated
- Manual trigger
- Scheduled (nightly builds)
- Webhook (external events)

**Expense Tracker Triggers**:

**On Push to `main`**:
- Full pipeline
- Deploy to production

**On Pull Request**:
- Build and test only
- No deployment
- Comment results on PR

**Manual Trigger**:
- Emergency deployments
- Testing pipeline changes

## Pipeline Failures and Recovery

### Common Failure Points

1. **Build Failures**: Compilation errors
2. **Test Failures**: Tests not passing
3. **Lint Failures**: Code style issues
4. **Deployment Failures**: Infrastructure issues
5. **Timeout**: Pipeline takes too long

### Recovery Strategies

**1. Fix and Re-run**:
- Fix the issue
- Push again
- Pipeline re-runs automatically

**2. Rollback**:
- If deployment fails, rollback
- Revert to previous version
- Investigate issue

**3. Skip Stage** (if supported):
- Skip non-critical stages
- Deploy urgent fixes
- Fix issues later

**Expense Tracker Example**:
- If tests fail: Fix tests, push again
- If deployment fails: Rollback Cloud Run service
- If build fails: Fix build errors, push again

## Monitoring CI/CD Pipelines

### Key Metrics

**Pipeline Metrics**:
- **Success Rate**: % of successful pipelines
- **Duration**: How long pipelines take
- **Frequency**: How often pipelines run
- **Failure Rate**: % of failed pipelines

**Expense Tracker Targets**:
- Success Rate: >95%
- Duration: <10 minutes
- Frequency: Multiple times per day
- Failure Rate: <5%

### Pipeline Health

**Healthy Pipeline**:
- Runs quickly
- Fails rarely
- Provides clear feedback
- Easy to debug

**Unhealthy Pipeline**:
- Takes too long
- Fails frequently
- Unclear error messages
- Hard to debug

## Key Takeaways

1. **CI = Build + Test**: Automate building and testing
2. **CD = Prepare for Release**: Always ready to deploy
3. **Continuous Deployment = Auto Deploy**: Deploy automatically
4. **Pipeline as Code**: Define pipelines in code
5. **Fast Feedback**: Get results quickly
6. **Fail Fast**: Stop on first failure
7. **Security First**: Secure secrets and credentials
8. **Monitor Everything**: Track pipeline health

## Common Pitfalls

1. **Slow Pipelines**: Taking too long, developers wait
2. **Flaky Tests**: Tests that fail randomly
3. **No Rollback Plan**: Can't revert deployments
4. **Secrets in Code**: Committing API keys
5. **No Monitoring**: Don't know if pipelines are healthy

## Further Reading

### Documentation
- GitHub Actions: https://docs.github.com/en/actions
- GitLab CI/CD: https://docs.gitlab.com/ee/ci/
- Jenkins: https://www.jenkins.io/doc/

### Books
- "Continuous Delivery" by Jez Humble
- "The DevOps Handbook" by Gene Kim

### Articles
- "CI/CD Best Practices" - Various sources
- "Pipeline as Code" - Various sources

## Exercises

### Exercise 1: Design CI/CD Pipeline

Design a CI/CD pipeline for Expense Tracker:

1. List all stages
2. Define what happens in each stage
3. Identify triggers
4. Plan for failures
5. Define success criteria

### Exercise 2: Compare CI/CD Tools

Research and compare:
- GitHub Actions
- GitLab CI
- Jenkins
- CircleCI

Which would you choose for Expense Tracker? Why?

### Exercise 3: Pipeline Optimization

Given a pipeline that takes 30 minutes:

1. Identify bottlenecks
2. Suggest optimizations
3. Estimate time savings
4. Prioritize improvements

---

**Next Lesson**: [Lesson 2.2: GitHub Actions](LESSON_2_2_GITHUB_ACTIONS.md)


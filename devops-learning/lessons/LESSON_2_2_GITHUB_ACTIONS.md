# Lesson 2.2: GitHub Actions

## Learning Objectives

By the end of this lesson, you will understand:

- GitHub Actions basics (workflows, jobs, steps)
- How to create and configure workflows
- Using actions from the marketplace
- Managing secrets and environment variables
- Matrix builds and parallel jobs
- How to implement GitHub Actions for the Expense Tracker application

## What is GitHub Actions?

### Definition

**GitHub Actions** is a CI/CD platform built into GitHub that allows you to automate your software development workflows directly in your repository.

### Key Features

- **Built into GitHub**: No separate service needed
- **Free for Public Repos**: Unlimited minutes for public repositories
- **Marketplace**: Thousands of pre-built actions
- **YAML-based**: Define workflows as code
- **Event-driven**: Trigger on various GitHub events

### Benefits

- **Integrated**: Works seamlessly with GitHub
- **Flexible**: Supports any language and platform
- **Cost-effective**: Free for public repos, generous free tier for private
- **Easy to Use**: Simple YAML syntax

## GitHub Actions Concepts

### Workflow

A **workflow** is an automated process defined in a YAML file. Workflows are stored in `.github/workflows/` directory.

**Expense Tracker Example**:
```
expense-tracker/
├── .github/
│   └── workflows/
│       ├── frontend.yml
│       ├── backend.yml
│       └── deploy.yml
```

### Job

A **job** is a set of steps that run on the same runner. Jobs run in parallel by default.

### Step

A **step** is an individual task that can run commands or use actions.

### Action

An **action** is a reusable unit of code. Actions can be:
- Built-in actions
- Community actions from marketplace
- Custom actions

### Runner

A **runner** is a server that runs your workflows. GitHub provides hosted runners (Linux, Windows, macOS) or you can use self-hosted runners.

## Workflow File Structure

### Basic Workflow

```yaml
name: Workflow Name

on:
  push:
    branches: [ main ]
  pull_request:
    branches: [ main ]

jobs:
  job-name:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Run command
        run: echo "Hello World"
```

### Workflow Components

**1. Name**: Display name of the workflow
**2. On**: Events that trigger the workflow
**3. Jobs**: Collection of jobs to run
**4. Steps**: Individual tasks in a job

## Expense Tracker: Frontend Workflow

### Frontend CI/CD Workflow

**File**: `.github/workflows/frontend.yml`

```yaml
name: Frontend CI/CD

on:
  push:
    branches: [ main ]
    paths:
      - 'frontend/**'
  pull_request:
    branches: [ main ]
    paths:
      - 'frontend/**'

jobs:
  build-and-test:
    runs-on: ubuntu-latest
    
    steps:
      - name: Checkout code
        uses: actions/checkout@v3
      
      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'
          cache: 'npm'
          cache-dependency-path: frontend/package-lock.json
      
      - name: Install dependencies
        working-directory: ./frontend
        run: npm ci
      
      - name: Run linter
        working-directory: ./frontend
        run: npm run lint
      
      - name: Run tests
        working-directory: ./frontend
        run: npm test -- --coverage
      
      - name: Build application
        working-directory: ./frontend
        run: npm run build
        env:
          VITE_API_URL: ${{ secrets.API_URL }}
      
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./frontend/coverage/coverage-final.json
          flags: frontend

  deploy:
    needs: build-and-test
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/main'
    
    steps:
      - name: Checkout code
        uses: actions/checkout@v3
      
      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'
      
      - name: Install Vercel CLI
        run: npm install -g vercel@latest
      
      - name: Deploy to Vercel
        working-directory: ./frontend
        run: vercel --prod --token ${{ secrets.VERCEL_TOKEN }}
        env:
          VERCEL_ORG_ID: ${{ secrets.VERCEL_ORG_ID }}
          VERCEL_PROJECT_ID: ${{ secrets.VERCEL_PROJECT_ID }}
```

## Expense Tracker: Backend Workflow

### Backend CI/CD Workflow

**File**: `.github/workflows/backend.yml`

```yaml
name: Backend CI/CD

on:
  push:
    branches: [ main ]
    paths:
      - 'backend/**'
  pull_request:
    branches: [ main ]
    paths:
      - 'backend/**'

env:
  REGISTRY: gcr.io
  PROJECT_ID: ${{ secrets.GCP_PROJECT_ID }}

jobs:
  test:
    runs-on: ubuntu-latest
    
    services:
      mongodb:
        image: mongo:6
        ports:
          - 27017:27017
        options: >-
          --health-cmd "mongosh --eval 'db.runCommand({ ping: 1 })'"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    
    steps:
      - name: Checkout code
        uses: actions/checkout@v3
      
      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'
          cache: 'npm'
          cache-dependency-path: backend/package-lock.json
      
      - name: Install dependencies
        working-directory: ./backend
        run: npm ci
      
      - name: Run linter
        working-directory: ./backend
        run: npm run lint
      
      - name: Run security audit
        working-directory: ./backend
        run: npm audit --audit-level=moderate
      
      - name: Run tests
        working-directory: ./backend
        run: npm test -- --coverage
        env:
          NODE_ENV: test
          MONGODB_URI: mongodb://localhost:27017/expense-tracker-test
          JWT_SECRET: test-secret
          GOOGLE_VISION_API_KEY: ${{ secrets.GOOGLE_VISION_API_KEY }}
          OPENAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}
      
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./backend/coverage/coverage-final.json
          flags: backend

  build-and-push:
    needs: test
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/main'
    
    steps:
      - name: Checkout code
        uses: actions/checkout@v3
      
      - name: Authenticate to Google Cloud
        uses: google-github-actions/auth@v1
        with:
          credentials_json: ${{ secrets.GCP_SA_KEY }}
      
      - name: Set up Cloud SDK
        uses: google-github-actions/setup-gcloud@v1
      
      - name: Configure Docker for GCR
        run: gcloud auth configure-docker
      
      - name: Build Docker image
        working-directory: ./backend
        run: |
          docker build -t $REGISTRY/$PROJECT_ID/expense-tracker-backend:${{ github.sha }} .
          docker build -t $REGISTRY/$PROJECT_ID/expense-tracker-backend:latest .
      
      - name: Push Docker image
        run: |
          docker push $REGISTRY/$PROJECT_ID/expense-tracker-backend:${{ github.sha }}
          docker push $REGISTRY/$PROJECT_ID/expense-tracker-backend:latest

  deploy:
    needs: build-and-push
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/main'
    
    steps:
      - name: Authenticate to Google Cloud
        uses: google-github-actions/auth@v1
        with:
          credentials_json: ${{ secrets.GCP_SA_KEY }}
      
      - name: Set up Cloud SDK
        uses: google-github-actions/setup-gcloud@v1
      
      - name: Deploy to Cloud Run
        run: |
          gcloud run deploy expense-tracker-backend \
            --image $REGISTRY/$PROJECT_ID/expense-tracker-backend:${{ github.sha }} \
            --platform managed \
            --region us-central1 \
            --allow-unauthenticated \
            --set-env-vars="MONGODB_URI=${{ secrets.MONGODB_URI }},JWT_SECRET=${{ secrets.JWT_SECRET }},GOOGLE_VISION_API_KEY=${{ secrets.GOOGLE_VISION_API_KEY }},OPENAI_API_KEY=${{ secrets.OPENAI_API_KEY }}"
```

## Workflow Triggers

### Push Events

```yaml
on:
  push:
    branches: [ main ]
    paths:
      - 'frontend/**'
      - 'backend/**'
```

### Pull Request Events

```yaml
on:
  pull_request:
    branches: [ main ]
    types: [ opened, synchronize, reopened ]
```

### Scheduled Events

```yaml
on:
  schedule:
    - cron: '0 0 * * *'  # Daily at midnight
```

### Manual Trigger

```yaml
on:
  workflow_dispatch:
    inputs:
      environment:
        description: 'Environment to deploy to'
        required: true
        default: 'staging'
        type: choice
        options:
          - staging
          - production
```

## Secrets Management

### What are Secrets?

**Secrets** are encrypted environment variables stored in GitHub. They're used for:
- API keys
- Database credentials
- Deployment tokens
- Service account keys

### Setting Secrets

**In GitHub Repository**:
1. Go to Settings → Secrets and variables → Actions
2. Click "New repository secret"
3. Add name and value
4. Save

### Using Secrets in Workflows

```yaml
env:
  API_KEY: ${{ secrets.API_KEY }}

steps:
  - name: Use secret
    run: echo "API key is set"
    env:
      SECRET_KEY: ${{ secrets.SECRET_KEY }}
```

### Expense Tracker Secrets

**Required Secrets**:
- `VERCEL_TOKEN`: Vercel deployment token
- `VERCEL_ORG_ID`: Vercel organization ID
- `VERCEL_PROJECT_ID`: Vercel project ID
- `GCP_PROJECT_ID`: Google Cloud project ID
- `GCP_SA_KEY`: Google Cloud service account key (JSON)
- `MONGODB_URI`: MongoDB connection string
- `JWT_SECRET`: JWT signing secret
- `GOOGLE_VISION_API_KEY`: Google Vision API key
- `OPENAI_API_KEY`: OpenAI API key
- `API_URL`: Backend API URL

## Matrix Builds

### What are Matrix Builds?

**Matrix builds** allow you to test across multiple configurations (OS, Node versions, etc.) in parallel.

### Example: Test Multiple Node Versions

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    strategy:
      matrix:
        node-version: [16, 18, 20]
    
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Node.js ${{ matrix.node-version }}
        uses: actions/setup-node@v3
        with:
          node-version: ${{ matrix.node-version }}
      
      - name: Install and test
        run: |
          npm ci
          npm test
```

### Expense Tracker: Matrix Build

```yaml
jobs:
  test:
    runs-on: ${{ matrix.os }}
    strategy:
      matrix:
        os: [ubuntu-latest, windows-latest]
        node-version: [18, 20]
    
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Node.js ${{ matrix.node-version }}
        uses: actions/setup-node@v3
        with:
          node-version: ${{ matrix.node-version }}
      
      - name: Install dependencies
        run: npm ci
      
      - name: Run tests
        run: npm test
```

## Conditional Execution

### Using Conditions

```yaml
jobs:
  deploy:
    if: github.ref == 'refs/heads/main'
    steps:
      - name: Deploy
        run: echo "Deploying to production"
```

### Multiple Conditions

```yaml
jobs:
  deploy:
    if: |
      github.ref == 'refs/heads/main' &&
      github.event_name == 'push'
    steps:
      - name: Deploy
        run: echo "Deploying"
```

## Caching

### Why Cache?

Caching dependencies speeds up workflows by reusing downloaded packages.

### Example: Cache Node Modules

```yaml
steps:
  - uses: actions/checkout@v3
  
  - name: Setup Node.js
    uses: actions/setup-node@v3
    with:
      node-version: '18'
      cache: 'npm'
      cache-dependency-path: package-lock.json
  
  - name: Install dependencies
    run: npm ci  # Uses cache if available
```

### Manual Caching

```yaml
steps:
  - name: Cache node modules
    uses: actions/cache@v3
    with:
      path: node_modules
      key: ${{ runner.os }}-node-${{ hashFiles('**/package-lock.json') }}
      restore-keys: |
        ${{ runner.os }}-node-
  
  - name: Install dependencies
    run: npm ci
```

## Artifacts

### Uploading Artifacts

```yaml
steps:
  - name: Build
    run: npm run build
  
  - name: Upload build artifacts
    uses: actions/upload-artifact@v3
    with:
      name: build-files
      path: dist/
      retention-days: 7
```

### Downloading Artifacts

```yaml
steps:
  - name: Download build artifacts
    uses: actions/download-artifact@v3
    with:
      name: build-files
      path: dist/
```

## Environment Variables

### Setting Environment Variables

```yaml
env:
  NODE_ENV: production
  API_URL: https://api.example.com

jobs:
  build:
    env:
      BUILD_ENV: production
    steps:
      - name: Build
        run: npm run build
        env:
          CUSTOM_VAR: value
```

## Workflow Status Badges

### Adding Badge to README

```markdown
![CI](https://github.com/username/repo/workflows/Workflow%20Name/badge.svg)
```

### Expense Tracker Badge

```markdown
![Frontend CI/CD](https://github.com/username/expense-tracker/workflows/Frontend%20CI%20CD/badge.svg)
![Backend CI/CD](https://github.com/username/expense-tracker/workflows/Backend%20CI%20CD/badge.svg)
```

## Best Practices

### 1. Use Specific Action Versions

```yaml
# ✅ Good
- uses: actions/checkout@v3

# ❌ Bad
- uses: actions/checkout@master
```

### 2. Fail Fast

```yaml
steps:
  - name: Lint
    run: npm run lint
    continue-on-error: false  # Stop on failure
```

### 3. Use Secrets for Sensitive Data

```yaml
# ✅ Good
env:
  API_KEY: ${{ secrets.API_KEY }}

# ❌ Bad
env:
  API_KEY: my-secret-key  # Never do this!
```

### 4. Cache Dependencies

```yaml
- uses: actions/setup-node@v3
  with:
    cache: 'npm'
```

### 5. Use Matrix for Multiple Configurations

```yaml
strategy:
  matrix:
    node-version: [16, 18, 20]
```

## Key Takeaways

1. **Workflows are YAML files** in `.github/workflows/`
2. **Jobs run in parallel** by default
3. **Secrets are encrypted** and stored securely
4. **Matrix builds** test multiple configurations
5. **Caching** speeds up workflows
6. **Conditions** control when jobs run
7. **Artifacts** share files between jobs

## Common Pitfalls

1. **Using latest action versions**: Can break unexpectedly
2. **Committing secrets**: Never commit secrets to code
3. **Not caching**: Slow workflows
4. **Too many jobs**: Wastes minutes
5. **No error handling**: Workflows fail silently

## Further Reading

### Documentation
- GitHub Actions Documentation: https://docs.github.com/en/actions
- Actions Marketplace: https://github.com/marketplace?type=actions

### Examples
- Awesome Actions: https://github.com/sdras/awesome-actions
- GitHub Actions Examples: https://github.com/actions/starter-workflows

## Exercises

### Exercise 1: Create Frontend Workflow

Create a GitHub Actions workflow for the Expense Tracker frontend:
1. Trigger on push to main
2. Install dependencies
3. Run tests
4. Build application
5. Deploy to Vercel

### Exercise 2: Add Matrix Build

Modify the workflow to test on Node.js versions 16, 18, and 20.

### Exercise 3: Add Caching

Add caching for npm dependencies to speed up the workflow.

---

**Next Lesson**: [Lesson 3.1: Containerization with Docker](LESSON_3_1_CONTAINERIZATION_DOCKER.md)


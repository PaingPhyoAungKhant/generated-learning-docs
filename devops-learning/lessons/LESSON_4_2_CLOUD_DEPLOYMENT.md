# Lesson 4.2: Cloud Deployment

## Learning Objectives

By the end of this lesson, you will understand:

- Cloud deployment strategies
- Platform comparison (Vercel, Netlify, Railway, Render, Cloud Run)
- Environment management (dev, staging, prod)
- How to deploy the Expense Tracker application
- Environment variables and secrets management
- Database connection management

## Cloud Deployment Platforms

### Frontend Deployment Options

#### 1. Vercel (Recommended for React)

**Best For**: React, Next.js applications

**Pros**:
- Excellent React support
- Automatic deployments
- Preview deployments
- Built-in CDN
- Free tier

**Expense Tracker**: Deploy React frontend to Vercel

#### 2. Netlify

**Best For**: Static sites, JAMstack

**Pros**:
- Easy deployment
- Form handling
- Functions support
- Free tier

#### 3. GitHub Pages

**Best For**: Static sites

**Pros**:
- Free
- Integrated with GitHub
- Simple

**Cons**:
- Static only
- Limited features

### Backend Deployment Options

#### 1. Google Cloud Run (Recommended)

**Best For**: Containerized Node.js apps

**Pros**:
- Serverless containers
- Auto-scaling
- Pay per use
- Easy deployment

**Expense Tracker**: Deploy Node.js backend to Cloud Run

#### 2. Railway

**Best For**: Full-stack applications

**Pros**:
- Simple deployment
- Database included
- Good for solo developers

#### 3. Render

**Best For**: Simple deployments

**Pros**:
- Easy to use
- Free tier
- Automatic SSL

## Expense Tracker: Deployment Strategy

### Frontend: Vercel

**Deployment Steps**:

1. **Connect Repository**:
   - Link GitHub repo to Vercel
   - Configure build settings

2. **Environment Variables**:
   ```
   VITE_API_URL=https://api.expense-tracker.com
   ```

3. **Automatic Deployment**:
   - Deploys on every push to main
   - Preview deployments for PRs

### Backend: Google Cloud Run

**Deployment Steps**:

1. **Build Docker Image**:
   ```bash
   docker build -t expense-tracker-backend .
   ```

2. **Push to Container Registry**:
   ```bash
   gcloud builds submit --tag gcr.io/project-id/expense-tracker-backend
   ```

3. **Deploy to Cloud Run**:
   ```bash
   gcloud run deploy expense-tracker-backend \
     --image gcr.io/project-id/expense-tracker-backend \
     --platform managed \
     --region us-central1
   ```

## Environment Management

### Development Environment

- Local development
- Local MongoDB
- Test API keys

### Staging Environment

- Pre-production testing
- Staging database
- Staging API keys
- Preview deployments

### Production Environment

- Live application
- Production database
- Production API keys
- Production domain

## Environment Variables

### Frontend (Vercel)

**Settings → Environment Variables**:
```
VITE_API_URL=https://api-staging.expense-tracker.com (Staging)
VITE_API_URL=https://api.expense-tracker.com (Production)
```

### Backend (Cloud Run)

**Set Environment Variables**:
```bash
gcloud run services update expense-tracker-backend \
  --set-env-vars="MONGODB_URI=$MONGODB_URI,JWT_SECRET=$JWT_SECRET"
```

## Secrets Management

### GitHub Secrets

Store sensitive values in GitHub Secrets:
- API keys
- Database credentials
- Service account keys

### Cloud Provider Secrets

Use cloud provider secret management:
- Google Secret Manager
- AWS Secrets Manager
- Azure Key Vault

## Key Takeaways

1. **Choose platform** based on needs
2. **Separate environments** for dev/staging/prod
3. **Manage secrets** securely
4. **Automate deployments** with CI/CD
5. **Monitor deployments** for issues

---

**Next Lesson**: [Lesson 5.1: Monitoring & Logging](LESSON_5_1_MONITORING_LOGGING.md)


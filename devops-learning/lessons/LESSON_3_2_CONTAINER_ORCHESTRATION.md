# Lesson 3.2: Container Orchestration

## Learning Objectives

By the end of this lesson, you will understand:

- What container orchestration is and why it's needed
- Kubernetes basics (pods, services, deployments)
- Alternative orchestration solutions
- Managed services vs self-managed
- How to choose the right orchestration for your application
- How orchestration applies to the Expense Tracker application

## What is Container Orchestration?

### Definition

**Container orchestration** is the automated management of containerized applications, including:
- Deployment and scaling
- Health monitoring
- Load balancing
- Service discovery
- Rolling updates
- Self-healing

### Why Orchestration?

**Problems Solved**:
- **Scaling**: Automatically scale based on demand
- **High Availability**: Keep services running
- **Service Discovery**: Containers find each other
- **Load Balancing**: Distribute traffic
- **Rolling Updates**: Update without downtime
- **Self-Healing**: Restart failed containers

## Kubernetes Basics

### What is Kubernetes?

**Kubernetes** (K8s) is an open-source container orchestration platform originally developed by Google.

### Key Concepts

#### 1. Pod

A **pod** is the smallest deployable unit in Kubernetes. A pod contains one or more containers.

**Expense Tracker Example**:
```yaml
apiVersion: v1
kind: Pod
metadata:
  name: expense-tracker-backend
spec:
  containers:
  - name: backend
    image: expense-tracker-backend:latest
    ports:
    - containerPort: 3000
```

#### 2. Service

A **service** provides a stable network endpoint for pods.

**Expense Tracker Example**:
```yaml
apiVersion: v1
kind: Service
metadata:
  name: expense-tracker-backend-service
spec:
  selector:
    app: expense-tracker-backend
  ports:
  - port: 80
    targetPort: 3000
  type: LoadBalancer
```

#### 3. Deployment

A **deployment** manages pod replicas and updates.

**Expense Tracker Example**:
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: expense-tracker-backend
spec:
  replicas: 3
  selector:
    matchLabels:
      app: expense-tracker-backend
  template:
    metadata:
      labels:
        app: expense-tracker-backend
    spec:
      containers:
      - name: backend
        image: expense-tracker-backend:latest
        ports:
        - containerPort: 3000
```

## Managed Services vs Self-Managed

### Managed Kubernetes Services

**Options**:
- **Google Kubernetes Engine (GKE)**
- **Amazon EKS**
- **Azure AKS**
- **DigitalOcean Kubernetes**

**Benefits**:
- Managed control plane
- Automatic updates
- Built-in monitoring
- Less operational overhead

**Expense Tracker**: For solo developer, managed service is recommended.

### Self-Managed Kubernetes

**When to Use**:
- Need full control
- Custom requirements
- Cost optimization
- Learning purposes

**Challenges**:
- More operational overhead
- Need to manage control plane
- Security updates
- More complex

## Alternative Orchestration Solutions

### 1. Docker Swarm

**Best For**: Simple orchestration needs

**Pros**:
- Simple to use
- Built into Docker
- Good for small teams

**Cons**:
- Less features than Kubernetes
- Smaller ecosystem

### 2. Amazon ECS

**Best For**: AWS-native applications

**Pros**:
- Integrated with AWS
- Simple to use
- Serverless option (Fargate)

**Cons**:
- AWS-specific
- Less flexible than Kubernetes

### 3. Google Cloud Run

**Best For**: Serverless container workloads

**Pros**:
- Fully managed
- Pay per request
- Auto-scaling
- No infrastructure management

**Cons**:
- Less control
- Cold starts
- Request timeout limits

**Expense Tracker**: Cloud Run is perfect for solo developer - no orchestration needed!

## Expense Tracker: Orchestration Strategy

### Option 1: Google Cloud Run (Recommended)

**Why**: 
- Fully managed
- Auto-scaling
- Pay per use
- No orchestration complexity

**Implementation**:
```bash
gcloud run deploy expense-tracker-backend \
  --image gcr.io/project-id/expense-tracker-backend \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated
```

**Benefits**:
- No Kubernetes knowledge needed
- Automatic scaling
- Built-in load balancing
- Cost-effective for low traffic

### Option 2: Kubernetes (If Scaling)

**When to Use**:
- Need more control
- Complex requirements
- Multiple services
- Team grows

**Implementation**:
- Use GKE (managed Kubernetes)
- Deploy with kubectl
- Use Helm for package management

## Key Takeaways

1. **Orchestration manages containers** at scale
2. **Kubernetes is the standard** but complex
3. **Managed services** reduce operational overhead
4. **Cloud Run** is perfect for solo developers
5. **Choose based on needs**: Start simple, scale when needed

## Common Pitfalls

1. **Over-engineering**: Using Kubernetes when not needed
2. **Under-engineering**: Not planning for scale
3. **Ignoring costs**: Managed services cost more
4. **No monitoring**: Can't manage what you can't see

## Further Reading

- Kubernetes Documentation: https://kubernetes.io/docs/
- Google Cloud Run: https://cloud.google.com/run
- Docker Swarm: https://docs.docker.com/engine/swarm/

---

**Next Lesson**: [Lesson 4.1: Infrastructure as Code](LESSON_4_1_INFRASTRUCTURE_AS_CODE.md)


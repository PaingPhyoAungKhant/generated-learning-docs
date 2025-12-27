# 🎯 Exercise 8: Kubernetes Deployment & Production Orchestration

## 🎯 Goal

Deploy your microservices to Kubernetes and set up a production-ready orchestration environment with:
- Complete Kubernetes manifests
- k9s cluster management
- Auto-scaling and health checks
- Ingress and load balancing
- Monitoring and observability
- Production deployment strategies

## 📋 What You'll Build

A complete Kubernetes deployment that:
- Orchestrates all microservices with high availability
- Provides auto-scaling based on demand
- Implements health checks and self-healing
- Sets up monitoring and observability
- Enables easy cluster management with k9s

## 🚀 Step-by-Step Instructions

### Step 1: Set Up Kubernetes Environment

```bash
# Install kubectl
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
chmod +x kubectl
sudo mv kubectl /usr/local/bin/

# Install k9s
curl -sS https://webinstall.dev/k9s | bash

# Start minikube (for local development)
minikube start --driver=docker

# Enable ingress addon
minikube addons enable ingress

# Check cluster status
kubectl get nodes
kubectl get pods --all-namespaces
```

### Step 2: Create Kubernetes Manifests

Create `k8s/namespace.yaml`:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: lms-microservices
  labels:
    name: lms-microservices
    app: lms
```

Create `k8s/configmap.yaml`:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: lms-config
  namespace: lms-microservices
data:
  # Database configuration
  DB_HOST: "postgres-service"
  DB_PORT: "5432"
  DB_NAME: "lms_db"
  
  # Redis configuration
  REDIS_ADDR: "redis-service:6379"
  
  # Service URLs
  AUTH_SERVICE_URL: "http://auth-service:8081"
  USER_SERVICE_URL: "http://user-service:8082"
  COURSE_SERVICE_URL: "http://course-service:8083"
  ENROLLMENT_SERVICE_URL: "http://enrollment-service:8084"
  CONTENT_SERVICE_URL: "http://content-service:8085"
  
  # Application settings
  GIN_MODE: "release"
  LOG_LEVEL: "info"
```

Create `k8s/secrets.yaml`:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: lms-secrets
  namespace: lms-microservices
type: Opaque
data:
  # Base64 encoded values
  DB_USER: bG1zX3VzZXI=  # lms_user
  DB_PASSWORD: cGFzc3dvcmQ=  # password
  JWT_SECRET: eW91ci1zdXBlci1zZWNyZXQ=  # your-super-secret
```

### Step 3: Deploy Database Services

Create `k8s/postgres.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: postgres
  namespace: lms-microservices
  labels:
    app: postgres
spec:
  replicas: 1
  selector:
    matchLabels:
      app: postgres
  template:
    metadata:
      labels:
        app: postgres
    spec:
      containers:
      - name: postgres
        image: postgres:15-alpine
        ports:
        - containerPort: 5432
        env:
        - name: POSTGRES_DB
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: DB_NAME
        - name: POSTGRES_USER
          valueFrom:
            secretKeyRef:
              name: lms-secrets
              key: DB_USER
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: lms-secrets
              key: DB_PASSWORD
        volumeMounts:
        - name: postgres-storage
          mountPath: /var/lib/postgresql/data
        resources:
          requests:
            memory: "512Mi"
            cpu: "250m"
          limits:
            memory: "1Gi"
            cpu: "500m"
        livenessProbe:
          exec:
            command:
            - pg_isready
            - -U
            - lms_user
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          exec:
            command:
            - pg_isready
            - -U
            - lms_user
          initialDelaySeconds: 5
          periodSeconds: 5
      volumes:
      - name: postgres-storage
        persistentVolumeClaim:
          claimName: postgres-pvc
---
apiVersion: v1
kind: Service
metadata:
  name: postgres-service
  namespace: lms-microservices
  labels:
    app: postgres
spec:
  selector:
    app: postgres
  ports:
  - port: 5432
    targetPort: 5432
  type: ClusterIP
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: postgres-pvc
  namespace: lms-microservices
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
```

Create `k8s/redis.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: redis
  namespace: lms-microservices
  labels:
    app: redis
spec:
  replicas: 1
  selector:
    matchLabels:
      app: redis
  template:
    metadata:
      labels:
        app: redis
    spec:
      containers:
      - name: redis
        image: redis:7-alpine
        ports:
        - containerPort: 6379
        resources:
          requests:
            memory: "256Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "200m"
        livenessProbe:
          exec:
            command:
            - redis-cli
            - ping
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          exec:
            command:
            - redis-cli
            - ping
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: redis-service
  namespace: lms-microservices
  labels:
    app: redis
spec:
  selector:
    app: redis
  ports:
  - port: 6379
    targetPort: 6379
  type: ClusterIP
```

### Step 4: Deploy Microservices

Create `k8s/api-gateway.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-gateway
  namespace: lms-microservices
  labels:
    app: api-gateway
spec:
  replicas: 2
  selector:
    matchLabels:
      app: api-gateway
  template:
    metadata:
      labels:
        app: api-gateway
    spec:
      containers:
      - name: api-gateway
        image: lms-microservices:latest
        command: ["./gateway"]
        ports:
        - containerPort: 8080
        env:
        - name: GATEWAY_PORT
          value: "8080"
        - name: AUTH_SERVICE_URL
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: AUTH_SERVICE_URL
        - name: USER_SERVICE_URL
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: USER_SERVICE_URL
        - name: COURSE_SERVICE_URL
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: COURSE_SERVICE_URL
        - name: ENROLLMENT_SERVICE_URL
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: ENROLLMENT_SERVICE_URL
        - name: CONTENT_SERVICE_URL
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: CONTENT_SERVICE_URL
        - name: GIN_MODE
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: GIN_MODE
        resources:
          requests:
            memory: "256Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "200m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: api-gateway-service
  namespace: lms-microservices
  labels:
    app: api-gateway
spec:
  selector:
    app: api-gateway
  ports:
  - port: 80
    targetPort: 8080
  type: LoadBalancer
```

Create `k8s/auth-service.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: auth-service
  namespace: lms-microservices
  labels:
    app: auth-service
spec:
  replicas: 2
  selector:
    matchLabels:
      app: auth-service
  template:
    metadata:
      labels:
        app: auth-service
    spec:
      containers:
      - name: auth-service
        image: lms-microservices:latest
        command: ["./auth"]
        ports:
        - containerPort: 8081
        env:
        - name: AUTH_PORT
          value: "8081"
        - name: DB_HOST
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: DB_HOST
        - name: DB_PORT
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: DB_PORT
        - name: DB_NAME
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: DB_NAME
        - name: DB_USER
          valueFrom:
            secretKeyRef:
              name: lms-secrets
              key: DB_USER
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: lms-secrets
              key: DB_PASSWORD
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: lms-secrets
              key: JWT_SECRET
        - name: JWT_EXPIRY
          value: "24h"
        - name: GIN_MODE
          valueFrom:
            configMapKeyRef:
              name: lms-config
              key: GIN_MODE
        resources:
          requests:
            memory: "256Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "200m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: auth-service
  namespace: lms-microservices
  labels:
    app: auth-service
spec:
  selector:
    app: auth-service
  ports:
  - port: 8081
    targetPort: 8081
  type: ClusterIP
```

### Step 5: Create Auto-scaling Configuration

Create `k8s/hpa.yaml`:

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: api-gateway-hpa
  namespace: lms-microservices
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: api-gateway
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: auth-service-hpa
  namespace: lms-microservices
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: auth-service
  minReplicas: 2
  maxReplicas: 8
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

### Step 6: Set Up Ingress

Create `k8s/ingress.yaml`:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: lms-ingress
  namespace: lms-microservices
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
    nginx.ingress.kubernetes.io/ssl-redirect: "false"
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/rate-limit-window: "1m"
spec:
  rules:
  - host: lms.local
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: api-gateway-service
            port:
              number: 80
      - path: /health
        pathType: Prefix
        backend:
          service:
            name: api-gateway-service
            port:
              number: 80
```

### Step 7: Configure k9s

Create `.k9s/config.yml`:

```yaml
k9s:
  # General settings
  refreshRate: 2
  maxConnRetry: 5
  readOnly: false
  noExitOnCtrlC: false
  ui:
    enableMouse: true
    headless: false
    logoless: false
    crumbsless: false
    reactive: true
    noIcons: false
    defaultToFullScreen: false

  # Hotkeys configuration
  hotKeys:
    # Service hotkeys
    - hotKey: ctrl-a
      description: "Auth Service"
      command: "pods"
      args: ["-l", "app=auth-service"]
    - hotKey: ctrl-u
      description: "User Service"
      command: "pods"
      args: ["-l", "app=user-service"]
    - hotKey: ctrl-c
      description: "Course Service"
      command: "pods"
      args: ["-l", "app=course-service"]
    - hotKey: ctrl-e
      description: "Enrollment Service"
      command: "pods"
      args: ["-l", "app=enrollment-service"]
    - hotKey: ctrl-l
      description: "Content Service"
      command: "pods"
      args: ["-l", "app=content-service"]
    - hotKey: ctrl-g
      description: "API Gateway"
      command: "pods"
      args: ["-l", "app=api-gateway"]
    - hotKey: ctrl-r
      description: "Redis"
      command: "pods"
      args: ["-l", "app=redis"]
    - hotKey: ctrl-d
      description: "Databases"
      command: "pods"
      args: ["-l", "app=postgres"]
    - hotKey: ctrl-s
      description: "All Services"
      command: "pods"
    - hotKey: ctrl-n
      description: "Switch Namespace"
      command: "namespaces"

  # Aliases for quick access
  aliases:
    # Service aliases
    auth: "pods -l app=auth-service"
    user: "pods -l app=user-service"
    course: "pods -l app=course-service"
    enrollment: "pods -l app=enrollment-service"
    content: "pods -l app=content-service"
    gateway: "pods -l app=api-gateway"
    redis: "pods -l app=redis"
    postgres: "pods -l app=postgres"
    
    # Resource aliases
    svc: "services"
    dep: "deployments"
    ing: "ingress"
    cm: "configmaps"
    sec: "secrets"
    ns: "namespaces"
    no: "nodes"

  # Log settings
  logs:
    sinceSeconds: -1
    lines: 100
    buffer: 5000
    fullScreen: false
    textWrap: false
    showTime: false

  # Port forwarding
  portForwardAddress: "localhost"

  # Skins and themes
  skin: "default"
  theme: "default"
```

### Step 8: Create Deployment Scripts

Create `scripts/deploy-k8s.sh`:

```bash
#!/bin/bash

# Kubernetes deployment script
set -e

echo "🚀 Deploying to Kubernetes..."

# Create namespace
kubectl apply -f k8s/namespace.yaml

# Create configmap and secrets
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secrets.yaml

# Deploy database services
kubectl apply -f k8s/postgres.yaml
kubectl apply -f k8s/redis.yaml

# Wait for databases to be ready
echo "⏳ Waiting for databases to be ready..."
kubectl wait --for=condition=ready pod -l app=postgres -n lms-microservices --timeout=300s
kubectl wait --for=condition=ready pod -l app=redis -n lms-microservices --timeout=300s

# Deploy microservices
kubectl apply -f k8s/api-gateway.yaml
kubectl apply -f k8s/auth-service.yaml
kubectl apply -f k8s/user-service.yaml
kubectl apply -f k8s/course-service.yaml
kubectl apply -f k8s/enrollment-service.yaml
kubectl apply -f k8s/content-service.yaml

# Apply auto-scaling
kubectl apply -f k8s/hpa.yaml

# Apply ingress
kubectl apply -f k8s/ingress.yaml

echo "✅ Deployment completed!"
echo "🔍 Check status with: kubectl get pods -n lms-microservices"
echo "🌐 Access with: kubectl port-forward service/api-gateway-service 8080:80 -n lms-microservices"
```

Create `scripts/health-check-k8s.sh`:

```bash
#!/bin/bash

# Kubernetes health check script
set -e

echo "🔍 Checking Kubernetes deployment health..."

# Function to check pod status
check_pods() {
    local app=$1
    echo "Checking $app pods..."
    kubectl get pods -l app=$app -n lms-microservices
    echo ""
}

# Check all services
check_pods "api-gateway"
check_pods "auth-service"
check_pods "user-service"
check_pods "course-service"
check_pods "enrollment-service"
check_pods "content-service"
check_pods "postgres"
check_pods "redis"

# Check services
echo "📡 Checking services..."
kubectl get services -n lms-microservices

# Check ingress
echo "🌐 Checking ingress..."
kubectl get ingress -n lms-microservices

# Check HPA
echo "📈 Checking auto-scaling..."
kubectl get hpa -n lms-microservices

echo "🎉 Health check completed!"
```

### Step 9: Deploy to Kubernetes

```bash
# Make scripts executable
chmod +x scripts/*.sh

# Deploy to Kubernetes
./scripts/deploy-k8s.sh

# Check deployment status
kubectl get pods -n lms-microservices

# Check services
kubectl get services -n lms-microservices

# Check ingress
kubectl get ingress -n lms-microservices

# Port forward to access the API
kubectl port-forward service/api-gateway-service 8080:80 -n lms-microservices

# Test the API
curl http://localhost:8080/health
```

### Step 10: Use k9s for Management

```bash
# Start k9s
k9s -n lms-microservices

# Use hotkeys:
# Ctrl+A - Auth Service pods
# Ctrl+U - User Service pods
# Ctrl+C - Course Service pods
# Ctrl+E - Enrollment Service pods
# Ctrl+L - Content Service pods
# Ctrl+G - API Gateway pods
# Ctrl+R - Redis pods
# Ctrl+D - Database pods
# Ctrl+S - All services
# Ctrl+N - Switch namespace
```

### Step 11: Test Auto-scaling

```bash
# Check current HPA status
kubectl get hpa -n lms-microservices

# Generate load to test auto-scaling
for i in {1..100}; do
  curl http://localhost:8080/health &
done

# Watch pods scale up
kubectl get pods -n lms-microservices -w

# Check HPA metrics
kubectl describe hpa api-gateway-hpa -n lms-microservices
```

### Step 12: Monitor and Debug

```bash
# View logs from a specific service
kubectl logs -l app=api-gateway -n lms-microservices

# Follow logs in real-time
kubectl logs -f -l app=api-gateway -n lms-microservices

# Describe a pod for debugging
kubectl describe pod <pod-name> -n lms-microservices

# Execute commands in a pod
kubectl exec -it <pod-name> -n lms-microservices -- /bin/sh

# Port forward to access services directly
kubectl port-forward service/auth-service 8081:8081 -n lms-microservices
```

## 🎯 Learning Objectives Check

After completing this exercise, you should understand:

- ✅ **Kubernetes Fundamentals** - Pods, Services, Deployments
- ✅ **k9s Management** - Cluster monitoring and management
- ✅ **Auto-scaling** - Horizontal Pod Autoscaler configuration
- ✅ **Health Checks** - Liveness and readiness probes
- ✅ **Service Discovery** - Internal service communication
- ✅ **Ingress** - External access and load balancing
- ✅ **Resource Management** - CPU and memory limits
- ✅ **Production Deployment** - Scalable and reliable deployment

## 🚀 Next Steps

You've now deployed your microservices to Kubernetes! Next, you'll learn about:

- **Service Mesh** - Advanced networking and security
- **Monitoring & Observability** - Production monitoring and alerting
- **CI/CD Pipelines** - Automated testing and deployment
- **Security** - Network policies and RBAC

## 🤔 Questions to Answer

1. How does Kubernetes ensure high availability?
2. What's the difference between a Deployment and a Service?
3. How does auto-scaling work in Kubernetes?
4. What are the benefits of using k9s?
5. How does ingress provide external access?

## 🎉 Congratulations

You've successfully deployed your microservices to Kubernetes! This provides a production-ready, scalable, and reliable platform for your LMS.

**What you've learned:**

- Kubernetes orchestration and management
- k9s cluster monitoring and debugging
- Auto-scaling and health checks
- Service discovery and load balancing
- Production deployment strategies
- Monitoring and observability

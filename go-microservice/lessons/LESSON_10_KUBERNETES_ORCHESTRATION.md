# 📚 Lesson 10: Kubernetes Orchestration & Production Deployment

## 🎯 Learning Objectives

By the end of this lesson, you will:

- Master **Kubernetes fundamentals** and architecture
- Learn **k9s** for cluster management
- Understand **Deployments, Services, and ConfigMaps**
- Implement **health checks and auto-scaling**
- Master **ingress and load balancing**
- Learn **secrets management** and **RBAC**
- Understand **monitoring and observability**

## ☸️ Kubernetes Fundamentals

### What is Kubernetes?

**Kubernetes (K8s)** is a container orchestration platform that automates deployment, scaling, and management of containerized applications.

**Key Benefits:**
- ✅ **Auto-scaling** - Automatically scale based on demand
- ✅ **Self-healing** - Restart failed containers
- ✅ **Load balancing** - Distribute traffic across pods
- ✅ **Service discovery** - Automatic service registration
- ✅ **Rolling updates** - Zero-downtime deployments
- ✅ **Resource management** - CPU and memory limits

### Kubernetes Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                          │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Master Node   │    │   Worker Node   │    │   Worker Node   │
│                 │    │                 │    │                 │
│ ┌─────────────┐ │    │ ┌─────────────┐ │    │ ┌─────────────┐ │
│ │ API Server  │ │    │ │   kubelet   │ │    │ │   kubelet   │ │
│ └─────────────┘ │    │ └─────────────┘ │    │ └─────────────┘ │
│ ┌─────────────┐ │    │ ┌─────────────┐ │    │ ┌─────────────┐ │
│ │etcd Database│ │    │ │ kube-proxy  │ │    │ │ kube-proxy  │ │
│ └─────────────┘ │    │ └─────────────┘ │    │ └─────────────┘ │
│ ┌─────────────┐ │    │ ┌─────────────┐ │    │ ┌─────────────┐ │
│ │ Scheduler   │ │    │ │   Pods      │ │    │ │   Pods      │ │
│ └─────────────┘ │    │ └─────────────┘ │    │ └─────────────┘ │
│ ┌─────────────┐ │    │ ┌─────────────┐ │    │ ┌─────────────┐ │
│ │Controller   │ │    │ │  Services   │ │    │ │  Services   │ │
│ │Manager      │ │    │ └─────────────┘ │    │ └─────────────┘ │
│ └─────────────┘ │    └─────────────────┘    └─────────────────┘
└─────────────────┘
```

## 🎮 k9s Cluster Management

### What is k9s?

**k9s** is a terminal-based UI for Kubernetes that provides an easy way to manage your clusters.

**Key Features:**
- ✅ **Real-time monitoring** - Live cluster status
- ✅ **Resource management** - View and edit resources
- ✅ **Log viewing** - Stream pod logs
- ✅ **Port forwarding** - Access services locally
- ✅ **Custom hotkeys** - Quick navigation

### k9s Configuration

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

## 🚀 Kubernetes Resources

### Namespace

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

### ConfigMap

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

### Secrets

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

### PostgreSQL Deployment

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

### Redis Deployment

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

### API Gateway Deployment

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

### Auth Service Deployment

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

## 🔄 Auto-scaling

### Horizontal Pod Autoscaler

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

## 🌐 Ingress and Load Balancing

### Ingress Controller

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

## 📊 Monitoring and Observability

### Service Monitor

Create `k8s/service-monitor.yaml`:

```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: lms-services
  namespace: lms-microservices
  labels:
    app: lms
spec:
  selector:
    matchLabels:
      app: api-gateway
  endpoints:
  - port: http
    path: /metrics
    interval: 30s
```

## 🎯 Key Takeaways

1. **Kubernetes** provides powerful container orchestration
2. **k9s** offers an intuitive way to manage clusters
3. **Deployments** ensure high availability and scalability
4. **Services** enable service discovery and load balancing
5. **ConfigMaps and Secrets** manage configuration securely
6. **Health checks** ensure application reliability
7. **Auto-scaling** responds to demand automatically
8. **Ingress** provides external access and routing

## 🔗 Next Steps

In the next exercise, you'll deploy your microservices to Kubernetes, set up monitoring, and learn advanced orchestration patterns for production environments.

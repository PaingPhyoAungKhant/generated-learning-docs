# 🌐 Docker Database + Local API Connection Guide

## 🎯 **How It Works**

When you run PostgreSQL in Docker but your Go API service runs locally, they communicate through **Docker's port mapping** and **localhost networking**.

## 🔧 **Connection Architecture**

```
┌─────────────────────────────────────────────────────────────────┐
│                    Your Development Machine                      │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Go API    │ │  Docker     │ │  Docker     │
│  Service    │ │ PostgreSQL  │ │ PostgreSQL  │
│ (localhost) │ │  Container  │ │  Container  │
│             │ │             │ │             │
│ Port: 8082  │ │ Port: 5432  │ │ Port: 5433  │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Docker    │ │   Docker    │ │   Docker    │
│  Port Map   │ │  Port Map   │ │  Port Map   │
│             │ │             │ │             │
│ -p 5432:5432│ │ -p 5433:5432│ │ -p 5434:5432│
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🚀 **Step-by-Step Connection Process**

### **1. Docker Port Mapping**

```bash
# User Service Database
docker run -d --name postgres-user \
  -e POSTGRES_DB=user_db \
  -e POSTGRES_USER=user_user \
  -e POSTGRES_PASSWORD=user_password \
  -p 5432:5432 postgres:15
  #  ↑     ↑
  #  │     └── Docker internal port (PostgreSQL default)
  #  └── Host port (your localhost)
```

**What this means:**
- Docker container runs PostgreSQL on port 5432 internally
- Docker maps this to your host machine's port 5432
- Your Go service connects to `localhost:5432`
- Docker forwards this connection to the container

### **2. Go Service Configuration**

Your Go service connects using these settings:

```go
// internal/shared/config/config.go
type DatabaseConfig struct {
    Host     string  // "localhost" - connects to Docker port mapping
    Port     int     // 5432 - Docker mapped port
    User     string  // "user_user" - Docker container user
    Password string  // "user_password" - Docker container password
    Name     string  // "user_db" - Docker container database
}
```

### **3. Connection String**

```go
// The connection string becomes:
databaseURL := "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable"
//                                    ↑
//                                    localhost:5432
//                                    Docker forwards this to container
```

## 🔍 **Detailed Connection Flow**

### **Step 1: Docker Container Starts**
```bash
docker run -d --name postgres-user \
  -e POSTGRES_DB=user_db \
  -e POSTGRES_USER=user_user \
  -e POSTGRES_PASSWORD=user_password \
  -p 5432:5432 postgres:15
```

**What happens:**
1. Docker creates a container with PostgreSQL
2. Container runs PostgreSQL on internal port 5432
3. Docker maps host port 5432 → container port 5432
4. Container is accessible via `localhost:5432`

### **Step 2: Go Service Connects**
```go
// Your Go service code
db, err := sql.Open("postgres", "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable")
```

**What happens:**
1. Go service connects to `localhost:5432`
2. Docker receives the connection on host port 5432
3. Docker forwards connection to container port 5432
4. PostgreSQL in container receives the connection
5. Authentication happens with container credentials

### **Step 3: Data Flow**
```
Go Service → localhost:5432 → Docker Port Mapping → Container:5432 → PostgreSQL
```

## 🛠️ **Multiple Services Example**

### **User Service (Port 5432)**
```bash
# Start User Service Database
docker run -d --name postgres-user \
  -e POSTGRES_DB=user_db \
  -e POSTGRES_USER=user_user \
  -e POSTGRES_PASSWORD=user_password \
  -p 5432:5432 postgres:15

# Go service connects to: localhost:5432
```

### **Auth Service (Port 5433)**
```bash
# Start Auth Service Database
docker run -d --name postgres-auth \
  -e POSTGRES_DB=auth_db \
  -e POSTGRES_USER=auth_user \
  -e POSTGRES_PASSWORD=auth_password \
  -p 5433:5432 postgres:15

# Go service connects to: localhost:5433
```

### **Course Service (Port 5434)**
```bash
# Start Course Service Database
docker run -d --name postgres-course \
  -e POSTGRES_DB=course_db \
  -e POSTGRES_USER=course_user \
  -e POSTGRES_PASSWORD=course_password \
  -p 5434:5432 postgres:15

# Go service connects to: localhost:5434
```

## 🔧 **Environment Configuration**

### **User Service (.env)**
```bash
# User Service Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=user_user
DB_PASSWORD=user_password
DB_NAME=user_db
```

### **Auth Service (.env)**
```bash
# Auth Service Database Configuration
DB_HOST=localhost
DB_PORT=5433
DB_USER=auth_user
DB_PASSWORD=auth_password
DB_NAME=auth_db
```

### **Course Service (.env)**
```bash
# Course Service Database Configuration
DB_HOST=localhost
DB_PORT=5434
DB_USER=course_user
DB_PASSWORD=course_password
DB_NAME=course_db
```

## 🐛 **Troubleshooting**

### **Issue 1: Connection Refused**
```bash
# Check if Docker container is running
docker ps | grep postgres

# Check if port is mapped correctly
docker port postgres-user
# Should show: 5432/tcp -> 0.0.0.0:5432
```

### **Issue 2: Authentication Failed**
```bash
# Check container logs
docker logs postgres-user

# Verify environment variables
docker exec -it postgres-user env | grep POSTGRES
```

### **Issue 3: Database Not Found**
```bash
# Connect to container and check databases
docker exec -it postgres-user psql -U user_user -d user_db -c "\l"
```

## 🎯 **Key Points to Remember**

1. **Docker Port Mapping**: `-p 5432:5432` maps host port to container port
2. **Localhost Access**: Your Go service connects to `localhost:5432`
3. **Container Credentials**: Use the credentials you set in Docker environment variables
4. **Multiple Services**: Each service gets its own port (5432, 5433, 5434, etc.)
5. **Network Isolation**: Each container has its own database, but all accessible via localhost

## 🚀 **Quick Test**

```bash
# 1. Start Docker database
docker run -d --name postgres-user \
  -e POSTGRES_DB=user_db \
  -e POSTGRES_USER=user_user \
  -e POSTGRES_PASSWORD=user_password \
  -p 5432:5432 postgres:15

# 2. Test connection from host
psql -h localhost -p 5432 -U user_user -d user_db
# Password: user_password

# 3. Run your Go service
go run cmd/user/main.go
# Should connect successfully to localhost:5432
```

This setup allows you to run databases in Docker (for isolation and easy management) while keeping your Go services local (for easier development and debugging)!

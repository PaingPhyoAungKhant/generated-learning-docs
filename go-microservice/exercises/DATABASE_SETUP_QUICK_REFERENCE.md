# 🗄️ Database Setup Quick Reference

## 🎯 **For Exercise 2 (User Service)**

### **Recommended: Local PostgreSQL**

**Why**: Focus on learning Go and database fundamentals without Docker complexity.

**Setup Steps:**
1. **Install PostgreSQL locally**
2. **Create database and user**
3. **Run migrations**
4. **Start your Go service**

**Commands:**
```bash
# Create database and user
sudo -u postgres psql
CREATE DATABASE user_db;
CREATE USER user_user WITH PASSWORD 'user_password';
GRANT ALL PRIVILEGES ON DATABASE user_db TO user_user;
\q

# Run migrations
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" up

# Start service
go run cmd/user/main.go
```

## 🐳 **For Exercise 3+ (Multiple Services)**

### **Recommended: Docker PostgreSQL**

**Why**: Learn containerization and manage multiple service databases.

**Setup Steps:**
1. **Start Docker containers for each service**
2. **Run migrations for each service**
3. **Start all services**

**Commands:**
```bash
# User Service Database
docker run -d --name postgres-user \
  -e POSTGRES_DB=user_db \
  -e POSTGRES_USER=user_user \
  -e POSTGRES_PASSWORD=user_password \
  -p 5432:5432 postgres:15

# Auth Service Database
docker run -d --name postgres-auth \
  -e POSTGRES_DB=auth_db \
  -e POSTGRES_USER=auth_user \
  -e POSTGRES_PASSWORD=auth_password \
  -p 5433:5432 postgres:15

# Run migrations
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" up
migrate -path migrations/auth -database "postgres://auth_user:auth_password@localhost:5433/auth_db?sslmode=disable" up
```

## 📚 **Learning Path Summary**

| Exercise | Database Setup | Focus | Why |
|----------|----------------|-------|-----|
| **Exercise 2** | Local PostgreSQL | Go + Database basics | Simpler setup, learn fundamentals |
| **Exercise 3** | Docker PostgreSQL | Multiple services | Learn containerization |
| **Exercise 4+** | Docker for all | Full microservices | Production-like environment |

## 🎯 **My Recommendation**

**Start with Local PostgreSQL for Exercise 2** - it's simpler and lets you focus on learning Go and database concepts without Docker complexity. Switch to Docker when you start working with multiple services in Exercise 3.

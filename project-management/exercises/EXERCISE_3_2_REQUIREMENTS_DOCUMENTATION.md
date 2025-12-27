# 📋 Exercise 3.2: Document Requirements for Each Microservice

## 🎯 Exercise Overview

In this exercise, you will create comprehensive requirements documentation for each microservice in your Go microservice LMS project. This exercise will help you understand the importance of clear requirements and how to document them effectively for technical teams.

## 📚 Learning Objectives

By the end of this exercise, you will be able to:
- Understand the importance of requirements documentation
- Create detailed requirements for each microservice
- Use different requirements documentation techniques
- Ensure requirements are clear, complete, and testable
- Communicate requirements effectively to development teams

---

## 📋 Requirements Documentation Template

### Requirements Document Structure

**Essential Components**:
1. **Service Overview and Purpose**
2. **Functional Requirements**
3. **Non-Functional Requirements**
4. **API Specifications**
5. **Data Models and Schemas**
6. **Integration Requirements**
7. **Security Requirements**
8. **Performance Requirements**
9. **Testing Requirements**
10. **Acceptance Criteria**

---

## 🏗️ Exercise Instructions

### Step 1: Service Overview and Purpose

**Define the purpose and scope of each microservice**:

```markdown
## Authentication Service Requirements

### Service Purpose
The Authentication Service is responsible for user authentication, authorization, and session management in the LMS system. It provides secure access control for all other services and ensures that only authorized users can access system resources.

### Service Scope
- User registration and login
- Password management and reset
- JWT token generation and validation
- Session management
- OAuth integration
- Role-based access control

### Service Boundaries
**In Scope:**
- User authentication
- Token management
- Session handling
- Password security
- OAuth integration

**Out of Scope:**
- User profile management
- User preferences
- User activity tracking
- Advanced security features
```

### Step 2: Functional Requirements

**Define what the service must do**:

```markdown
## Functional Requirements

### User Registration
- **REQ-AUTH-001**: System shall allow new users to register with email and password
- **REQ-AUTH-002**: System shall validate email format and password strength
- **REQ-AUTH-003**: System shall check for duplicate email addresses
- **REQ-AUTH-004**: System shall hash passwords before storage
- **REQ-AUTH-005**: System shall send confirmation email after registration

### User Login
- **REQ-AUTH-006**: System shall authenticate users with email and password
- **REQ-AUTH-007**: System shall generate JWT token upon successful login
- **REQ-AUTH-008**: System shall validate user credentials
- **REQ-AUTH-009**: System shall handle failed login attempts
- **REQ-AUTH-010**: System shall implement account lockout after multiple failures

### Password Management
- **REQ-AUTH-011**: System shall allow users to change passwords
- **REQ-AUTH-012**: System shall allow users to reset forgotten passwords
- **REQ-AUTH-013**: System shall send password reset email
- **REQ-AUTH-014**: System shall validate password reset tokens
- **REQ-AUTH-015**: System shall enforce password complexity rules

### Token Management
- **REQ-AUTH-016**: System shall generate JWT tokens with user information
- **REQ-AUTH-017**: System shall validate JWT tokens
- **REQ-AUTH-018**: System shall handle token expiration
- **REQ-AUTH-019**: System shall support token refresh
- **REQ-AUTH-020**: System shall revoke tokens on logout

### Session Management
- **REQ-AUTH-021**: System shall create user sessions upon login
- **REQ-AUTH-022**: System shall track active user sessions
- **REQ-AUTH-023**: System shall handle session timeout
- **REQ-AUTH-024**: System shall allow users to logout
- **REQ-AUTH-025**: System shall invalidate sessions on logout
```

### Step 3: Non-Functional Requirements

**Define quality attributes and constraints**:

```markdown
## Non-Functional Requirements

### Performance Requirements
- **REQ-AUTH-PERF-001**: Authentication requests shall respond within 200ms
- **REQ-AUTH-PERF-002**: Token validation shall complete within 50ms
- **REQ-AUTH-PERF-003**: System shall support 1000 concurrent users
- **REQ-AUTH-PERF-004**: System shall handle 10000 requests per minute
- **REQ-AUTH-PERF-005**: Database queries shall complete within 100ms

### Scalability Requirements
- **REQ-AUTH-SCALE-001**: System shall scale horizontally with load balancers
- **REQ-AUTH-SCALE-002**: System shall support auto-scaling based on load
- **REQ-AUTH-SCALE-003**: System shall handle 10x traffic spikes
- **REQ-AUTH-SCALE-004**: System shall maintain performance under load
- **REQ-AUTH-SCALE-005**: System shall support geographic distribution

### Availability Requirements
- **REQ-AUTH-AVAIL-001**: System shall have 99.9% uptime
- **REQ-AUTH-AVAIL-002**: System shall recover from failures within 5 minutes
- **REQ-AUTH-AVAIL-003**: System shall have redundant components
- **REQ-AUTH-AVAIL-004**: System shall handle database failures gracefully
- **REQ-AUTH-AVAIL-005**: System shall provide health check endpoints

### Security Requirements
- **REQ-AUTH-SEC-001**: All communications shall use HTTPS
- **REQ-AUTH-SEC-002**: Passwords shall be hashed with bcrypt
- **REQ-AUTH-SEC-003**: JWT tokens shall be signed with RS256
- **REQ-AUTH-SEC-004**: System shall implement rate limiting
- **REQ-AUTH-SEC-005**: System shall log all authentication attempts
```

### Step 4: API Specifications

**Define the service API**:

```markdown
## API Specifications

### Authentication Endpoints

#### POST /auth/register
**Purpose**: Register a new user
**Request Body**:
```json
{
  "email": "user@example.com",
  "password": "SecurePassword123",
  "name": "John Doe"
}
```
**Response**:
```json
{
  "success": true,
  "message": "User registered successfully",
  "user": {
    "id": "user-123",
    "email": "user@example.com",
    "name": "John Doe",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

#### POST /auth/login
**Purpose**: Authenticate a user
**Request Body**:
```json
{
  "email": "user@example.com",
  "password": "SecurePassword123"
}
```
**Response**:
```json
{
  "success": true,
  "token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "user-123",
    "email": "user@example.com",
    "name": "John Doe",
    "role": "student"
  }
}
```

#### POST /auth/logout
**Purpose**: Logout a user
**Headers**: Authorization: Bearer <token>
**Response**:
```json
{
  "success": true,
  "message": "User logged out successfully"
}
```

#### POST /auth/refresh
**Purpose**: Refresh JWT token
**Headers**: Authorization: Bearer <token>
**Response**:
```json
{
  "success": true,
  "token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### POST /auth/forgot-password
**Purpose**: Request password reset
**Request Body**:
```json
{
  "email": "user@example.com"
}
```
**Response**:
```json
{
  "success": true,
  "message": "Password reset email sent"
}
```

#### POST /auth/reset-password
**Purpose**: Reset password with token
**Request Body**:
```json
{
  "token": "reset-token-123",
  "password": "NewSecurePassword123"
}
```
**Response**:
```json
{
  "success": true,
  "message": "Password reset successfully"
}
```

### Token Validation Endpoint

#### GET /auth/validate
**Purpose**: Validate JWT token
**Headers**: Authorization: Bearer <token>
**Response**:
```json
{
  "valid": true,
  "user": {
    "id": "user-123",
    "email": "user@example.com",
    "name": "John Doe",
    "role": "student"
  }
}
```
```

### Step 5: Data Models and Schemas

**Define the data structures**:

```markdown
## Data Models and Schemas

### User Model
```json
{
  "id": "string (UUID)",
  "email": "string (unique)",
  "password_hash": "string (bcrypt)",
  "name": "string",
  "role": "enum (student, instructor, admin)",
  "email_verified": "boolean",
  "created_at": "datetime",
  "updated_at": "datetime",
  "last_login": "datetime"
}
```

### Session Model
```json
{
  "id": "string (UUID)",
  "user_id": "string (UUID)",
  "token": "string (JWT)",
  "expires_at": "datetime",
  "created_at": "datetime",
  "is_active": "boolean"
}
```

### Password Reset Model
```json
{
  "id": "string (UUID)",
  "user_id": "string (UUID)",
  "token": "string",
  "expires_at": "datetime",
  "created_at": "datetime",
  "used": "boolean"
}
```

### Database Schema
```sql
-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'student',
    email_verified BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP
);

-- Sessions table
CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    token TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_active BOOLEAN DEFAULT TRUE
);

-- Password resets table
CREATE TABLE password_resets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    used BOOLEAN DEFAULT FALSE
);
```
```

### Step 6: Integration Requirements

**Define how the service integrates with others**:

```markdown
## Integration Requirements

### Service Dependencies
- **Database**: PostgreSQL for data persistence
- **Email Service**: For sending confirmation and reset emails
- **Logging Service**: For audit logs and monitoring
- **Monitoring Service**: For health checks and metrics

### Service Integrations
- **User Management Service**: For user profile data
- **Course Management Service**: For course access control
- **Enrollment Service**: For enrollment access control
- **Content Management Service**: For content access control

### Event Publishing
- **User Registered**: Publish user registration event
- **User Logged In**: Publish login event
- **User Logged Out**: Publish logout event
- **Password Changed**: Publish password change event

### Event Subscribing
- **User Deleted**: Handle user deletion from other services
- **User Role Changed**: Handle role changes from user management
- **System Maintenance**: Handle maintenance mode events
```

### Step 7: Security Requirements

**Define security measures**:

```markdown
## Security Requirements

### Authentication Security
- **Password Hashing**: Use bcrypt with salt rounds >= 12
- **JWT Security**: Use RS256 algorithm for token signing
- **Token Expiration**: Access tokens expire in 15 minutes
- **Refresh Tokens**: Refresh tokens expire in 7 days
- **Rate Limiting**: Max 5 login attempts per minute per IP

### Authorization Security
- **Role-Based Access**: Implement RBAC for different user roles
- **Permission Checks**: Validate permissions for each request
- **Token Validation**: Validate JWT tokens on every request
- **Session Management**: Track and manage active sessions

### Data Security
- **Encryption**: Encrypt sensitive data at rest
- **HTTPS**: Use TLS 1.3 for all communications
- **Input Validation**: Validate and sanitize all inputs
- **SQL Injection**: Use parameterized queries

### Audit and Logging
- **Audit Logs**: Log all authentication attempts
- **Security Events**: Log security-related events
- **Access Logs**: Log all API access
- **Error Logs**: Log all errors and exceptions
```

### Step 8: Performance Requirements

**Define performance expectations**:

```markdown
## Performance Requirements

### Response Time Requirements
- **Login**: < 200ms for 95% of requests
- **Token Validation**: < 50ms for 95% of requests
- **Registration**: < 500ms for 95% of requests
- **Password Reset**: < 300ms for 95% of requests

### Throughput Requirements
- **Concurrent Users**: Support 1000 concurrent users
- **Requests per Second**: Handle 1000 RPS
- **Peak Load**: Handle 10x normal load
- **Database Queries**: < 100ms for 95% of queries

### Resource Requirements
- **CPU**: 2 vCPUs per instance
- **Memory**: 4GB RAM per instance
- **Storage**: 100GB SSD per instance
- **Network**: 1Gbps bandwidth per instance

### Scalability Requirements
- **Horizontal Scaling**: Scale to 10 instances
- **Auto-scaling**: Scale based on CPU and memory usage
- **Load Balancing**: Distribute load across instances
- **Database Scaling**: Support read replicas
```

### Step 9: Testing Requirements

**Define testing approach**:

```markdown
## Testing Requirements

### Unit Testing
- **Coverage**: Minimum 90% code coverage
- **Test Cases**: Test all business logic
- **Mocking**: Mock external dependencies
- **Automation**: Automated unit test execution

### Integration Testing
- **API Testing**: Test all API endpoints
- **Database Testing**: Test database operations
- **Service Integration**: Test service interactions
- **Error Handling**: Test error scenarios

### Performance Testing
- **Load Testing**: Test under normal load
- **Stress Testing**: Test under peak load
- **Volume Testing**: Test with large data sets
- **Endurance Testing**: Test over extended periods

### Security Testing
- **Authentication Testing**: Test authentication flows
- **Authorization Testing**: Test access controls
- **Input Validation**: Test input validation
- **Vulnerability Testing**: Test for security vulnerabilities
```

### Step 10: Acceptance Criteria

**Define how to know when requirements are met**:

```markdown
## Acceptance Criteria

### Functional Acceptance Criteria
- [ ] Users can register with valid email and password
- [ ] Users can login with correct credentials
- [ ] Users cannot login with incorrect credentials
- [ ] JWT tokens are generated upon successful login
- [ ] JWT tokens are validated correctly
- [ ] Users can logout and invalidate tokens
- [ ] Password reset functionality works correctly
- [ ] Email confirmation works correctly

### Non-Functional Acceptance Criteria
- [ ] Response times meet performance requirements
- [ ] System handles expected load
- [ ] Security requirements are implemented
- [ ] All tests pass with required coverage
- [ ] Documentation is complete and accurate
- [ ] Code quality meets standards
- [ ] Monitoring and logging are implemented

### User Acceptance Criteria
- [ ] End-to-end user flows work correctly
- [ ] User interface is intuitive and responsive
- [ ] Error messages are clear and helpful
- [ ] System is accessible and usable
- [ ] Performance is acceptable to users
- [ ] Security measures are transparent to users
```

---

## 🎯 Exercise Completion

### Deliverables

**Complete the following deliverables**:

1. **Requirements Document**: Complete requirements document for each microservice
2. **API Specifications**: Detailed API documentation
3. **Data Models**: Database schemas and data models
4. **Integration Requirements**: Service integration specifications
5. **Security Requirements**: Security measures and controls
6. **Performance Requirements**: Performance expectations and metrics
7. **Testing Requirements**: Testing approach and criteria
8. **Acceptance Criteria**: Clear acceptance criteria for each requirement

### Success Criteria

**Your requirements documentation should include**:

- [ ] Clear service purpose and scope
- [ ] Detailed functional requirements
- [ ] Comprehensive non-functional requirements
- [ ] Complete API specifications
- [ ] Well-defined data models
- [ ] Clear integration requirements
- [ ] Appropriate security measures
- [ ] Realistic performance expectations
- [ ] Comprehensive testing approach
- [ ] Measurable acceptance criteria

### Review Questions

**Answer these questions to validate your requirements**:

1. **Completeness**: Are all requirements clearly defined?
2. **Clarity**: Are requirements easy to understand?
3. **Testability**: Can requirements be tested?
4. **Feasibility**: Are requirements achievable?
5. **Consistency**: Are requirements consistent with each other?
6. **Traceability**: Can requirements be traced to business needs?
7. **Prioritization**: Are requirements prioritized appropriately?

---

## 🚀 Next Steps

1. **Review and refine**: Review your requirements for completeness and accuracy
2. **Get stakeholder input**: Share with stakeholders for feedback
3. **Update as needed**: Incorporate feedback and make necessary updates
4. **Validate**: Ensure requirements are achievable and testable
5. **Prioritize**: Rank requirements by importance and urgency
6. **Baseline**: Establish requirements baseline for development
7. **Track changes**: Implement change control for requirements

**Remember**: Good requirements are the foundation of successful software development. Take time to create comprehensive, clear, and testable requirements that will guide your development team to success!

# 📚 Lesson 10: Authentication Security - Production Hardening

## 🎯 Learning Objectives

By the end of this lesson, you will:
- **Master production security patterns** for authentication systems
- **Implement brute force protection** with advanced algorithms
- **Build account lockout mechanisms** with progressive penalties
- **Create security event logging** and audit trails
- **Implement session management** with security controls
- **Design password policies** and enforcement
- **Build security monitoring** and alerting systems
- **Handle security incidents** with automated responses
- **Implement compliance features** (GDPR, SOX, etc.)
- **Create security testing** strategies

## 🛡️ Security Architecture Overview

### Security Layers

```
┌─────────────────────────────────────────────────────────────────┐
│                    Security Defense Layers                       │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Network   │ │ Application │ │   Data      │
│   Security  │ │   Security  │ │   Security  │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Identity  │ │   Access    │ │   Audit     │
│   Security  │ │   Control   │ │   Security  │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

### Security Components

```
┌─────────────────────────────────────────────────────────────────┐
│                    Authentication Security Components              │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Brute     │ │   Account   │ │   Session   │
│   Force     │ │   Lockout   │ │   Security  │
│   Protection│ │   System    │ │   Manager   │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Security  │ │   Password  │ │   Security  │
│   Events    │ │   Policies  │ │   Monitor   │
│   Logger    │ │   Enforcer  │ │   System    │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🔒 Brute Force Protection Implementation

### Advanced Brute Force Detection

```go
package security

import (
    "context"
    "fmt"
    "time"

    "github.com/redis/go-redis/v9"
    "github.com/sirupsen/logrus"
)

type BruteForceProtection struct {
    redis  *redis.Client
    logger *logrus.Logger
    metrics *SecurityMetrics
}

type BruteForceConfig struct {
    MaxAttempts     int
    LockoutDuration time.Duration
    ProgressivePenalty bool
    IPBasedLimits   bool
    UserBasedLimits bool
}

type BruteForceAttempt struct {
    Email     string    `json:"email"`
    IPAddress string    `json:"ip_address"`
    UserAgent string    `json:"user_agent"`
    Timestamp time.Time `json:"timestamp"`
    Success   bool      `json:"success"`
}

func NewBruteForceProtection(redis *redis.Client, logger *logrus.Logger) *BruteForceProtection {
    return &BruteForceProtection{
        redis:  redis,
        logger: logger,
    }
}

func (bfp *BruteForceProtection) CheckBruteForceAttempt(email, ipAddress, userAgent string) (bool, error) {
    ctx := context.Background()
    
    // Check email-based attempts
    emailKey := fmt.Sprintf("brute_force:email:%s", email)
    emailAttempts, err := bfp.redis.Get(ctx, emailKey).Int()
    if err != nil && err != redis.Nil {
        return false, fmt.Errorf("failed to check email attempts: %w", err)
    }
    
    // Check IP-based attempts
    ipKey := fmt.Sprintf("brute_force:ip:%s", ipAddress)
    ipAttempts, err := bfp.redis.Get(ctx, ipKey).Int()
    if err != nil && err != redis.Nil {
        return false, fmt.Errorf("failed to check IP attempts: %w", err)
    }
    
    // Check if either limit is exceeded
    if emailAttempts >= 5 || ipAttempts >= 10 {
        bfp.logger.WithFields(logrus.Fields{
            "email":        email,
            "ip_address":   ipAddress,
            "email_attempts": emailAttempts,
            "ip_attempts":  ipAttempts,
        }).Warn("Brute force attempt detected")
        
        bfp.metrics.RecordBruteForceAttempt(email, ipAddress)
        return false, fmt.Errorf("brute force protection triggered")
    }
    
    return true, nil
}

func (bfp *BruteForceProtection) RecordFailedAttempt(email, ipAddress, userAgent string) error {
    ctx := context.Background()
    
    attempt := BruteForceAttempt{
        Email:     email,
        IPAddress: ipAddress,
        UserAgent: userAgent,
        Timestamp: time.Now(),
        Success:   false,
    }
    
    // Record email attempt
    emailKey := fmt.Sprintf("brute_force:email:%s", email)
    if err := bfp.redis.Incr(ctx, emailKey).Err(); err != nil {
        return fmt.Errorf("failed to increment email attempts: %w", err)
    }
    bfp.redis.Expire(ctx, emailKey, time.Hour)
    
    // Record IP attempt
    ipKey := fmt.Sprintf("brute_force:ip:%s", ipAddress)
    if err := bfp.redis.Incr(ctx, ipKey).Err(); err != nil {
        return fmt.Errorf("failed to increment IP attempts: %w", err)
    }
    bfp.redis.Expire(ctx, ipKey, time.Hour)
    
    // Store attempt details for analysis
    attemptKey := fmt.Sprintf("brute_force:attempt:%s:%d", email, time.Now().Unix())
    attemptData, err := json.Marshal(attempt)
    if err != nil {
        return fmt.Errorf("failed to marshal attempt: %w", err)
    }
    
    bfp.redis.Set(ctx, attemptKey, attemptData, 24*time.Hour)
    
    bfp.logger.WithFields(logrus.Fields{
        "email":      email,
        "ip_address": ipAddress,
        "user_agent": userAgent,
    }).Warn("Failed login attempt recorded")
    
    return nil
}

func (bfp *BruteForceProtection) RecordSuccessfulLogin(email, ipAddress, userAgent string) error {
    ctx := context.Background()
    
    // Clear failed attempts on successful login
    emailKey := fmt.Sprintf("brute_force:email:%s", email)
    bfp.redis.Del(ctx, emailKey)
    
    ipKey := fmt.Sprintf("brute_force:ip:%s", ipAddress)
    bfp.redis.Del(ctx, ipKey)
    
    // Record successful login
    attempt := BruteForceAttempt{
        Email:     email,
        IPAddress: ipAddress,
        UserAgent: userAgent,
        Timestamp: time.Now(),
        Success:   true,
    }
    
    attemptKey := fmt.Sprintf("brute_force:success:%s:%d", email, time.Now().Unix())
    attemptData, err := json.Marshal(attempt)
    if err != nil {
        return fmt.Errorf("failed to marshal success attempt: %w", err)
    }
    
    bfp.redis.Set(ctx, attemptKey, attemptData, 24*time.Hour)
    
    bfp.logger.WithFields(logrus.Fields{
        "email":      email,
        "ip_address": ipAddress,
    }).Info("Successful login recorded")
    
    return nil
}

func (bfp *BruteForceProtection) GetBruteForceStats(email, ipAddress string) (*BruteForceStats, error) {
    ctx := context.Background()
    
    emailAttempts, _ := bfp.redis.Get(ctx, fmt.Sprintf("brute_force:email:%s", email)).Int()
    ipAttempts, _ := bfp.redis.Get(ctx, fmt.Sprintf("brute_force:ip:%s", ipAddress)).Int()
    
    return &BruteForceStats{
        EmailAttempts: emailAttempts,
        IPAttempts:    ipAttempts,
        IsBlocked:     emailAttempts >= 5 || ipAttempts >= 10,
    }, nil
}

type BruteForceStats struct {
    EmailAttempts int  `json:"email_attempts"`
    IPAttempts    int  `json:"ip_attempts"`
    IsBlocked     bool `json:"is_blocked"`
}
```

## 🔐 Account Lockout System

### Progressive Account Lockout

```go
package security

import (
    "context"
    "fmt"
    "time"

    "github.com/redis/go-redis/v9"
    "github.com/sirupsen/logrus"
)

type AccountLockout struct {
    redis  *redis.Client
    logger *logrus.Logger
    metrics *SecurityMetrics
}

type LockoutConfig struct {
    MaxAttempts       int
    BaseLockoutTime   time.Duration
    ProgressiveFactor float64
    MaxLockoutTime    time.Duration
    ResetTime         time.Duration
}

type AccountStatus struct {
    IsLocked      bool      `json:"is_locked"`
    LockoutUntil  time.Time `json:"lockout_until"`
    AttemptCount  int       `json:"attempt_count"`
    LockoutLevel  int       `json:"lockout_level"`
}

func NewAccountLockout(redis *redis.Client, logger *logrus.Logger) *AccountLockout {
    return &AccountLockout{
        redis:  redis,
        logger: logger,
    }
}

func (al *AccountLockout) CheckAccountStatus(email string) (*AccountStatus, error) {
    ctx := context.Background()
    
    // Get current attempt count
    attemptKey := fmt.Sprintf("lockout:attempts:%s", email)
    attempts, err := al.redis.Get(ctx, attemptKey).Int()
    if err != nil && err != redis.Nil {
        return nil, fmt.Errorf("failed to get attempt count: %w", err)
    }
    
    // Get lockout level
    levelKey := fmt.Sprintf("lockout:level:%s", email)
    level, err := al.redis.Get(ctx, levelKey).Int()
    if err != nil && err != redis.Nil {
        level = 0
    }
    
    // Check if account is currently locked
    lockoutKey := fmt.Sprintf("lockout:locked:%s", email)
    lockoutUntil, err := al.redis.Get(ctx, lockoutKey).Result()
    if err == nil {
        lockoutTime, err := time.Parse(time.RFC3339, lockoutUntil)
        if err == nil && time.Now().Before(lockoutTime) {
            return &AccountStatus{
                IsLocked:     true,
                LockoutUntil: lockoutTime,
                AttemptCount: attempts,
                LockoutLevel: level,
            }, nil
        }
    }
    
    return &AccountStatus{
        IsLocked:     false,
        AttemptCount: attempts,
        LockoutLevel: level,
    }, nil
}

func (al *AccountLockout) RecordFailedAttempt(email string) error {
    ctx := context.Background()
    
    // Increment attempt count
    attemptKey := fmt.Sprintf("lockout:attempts:%s", email)
    attempts, err := al.redis.Incr(ctx, attemptKey).Err()
    if err != nil {
        return fmt.Errorf("failed to increment attempts: %w", err)
    }
    
    // Set expiration for attempt counter
    al.redis.Expire(ctx, attemptKey, 24*time.Hour)
    
    // Check if lockout is needed
    config := LockoutConfig{
        MaxAttempts:       5,
        BaseLockoutTime:   5 * time.Minute,
        ProgressiveFactor: 2.0,
        MaxLockoutTime:    24 * time.Hour,
        ResetTime:         24 * time.Hour,
    }
    
    if int(attempts) >= config.MaxAttempts {
        return al.lockAccount(email, int(attempts), config)
    }
    
    al.logger.WithFields(logrus.Fields{
        "email":   email,
        "attempts": attempts,
    }).Warn("Failed login attempt recorded")
    
    return nil
}

func (al *AccountLockout) lockAccount(email string, attempts int, config LockoutConfig) error {
    ctx := context.Background()
    
    // Calculate lockout level
    levelKey := fmt.Sprintf("lockout:level:%s", email)
    level, err := al.redis.Get(ctx, levelKey).Int()
    if err != nil && err != redis.Nil {
        level = 0
    }
    
    // Calculate lockout duration
    lockoutDuration := time.Duration(float64(config.BaseLockoutTime) * 
        math.Pow(config.ProgressiveFactor, float64(level)))
    
    if lockoutDuration > config.MaxLockoutTime {
        lockoutDuration = config.MaxLockoutTime
    }
    
    // Set lockout
    lockoutKey := fmt.Sprintf("lockout:locked:%s", email)
    lockoutUntil := time.Now().Add(lockoutDuration)
    
    err = al.redis.Set(ctx, lockoutKey, lockoutUntil.Format(time.RFC3339), lockoutDuration).Err()
    if err != nil {
        return fmt.Errorf("failed to set lockout: %w", err)
    }
    
    // Increment lockout level
    level++
    al.redis.Set(ctx, levelKey, level, config.ResetTime)
    
    al.logger.WithFields(logrus.Fields{
        "email":           email,
        "attempts":        attempts,
        "lockout_duration": lockoutDuration,
        "lockout_level":   level,
        "lockout_until":   lockoutUntil,
    }).Error("Account locked due to failed attempts")
    
    al.metrics.RecordAccountLockout(email, level, lockoutDuration)
    
    return nil
}

func (al *AccountLockout) RecordSuccessfulLogin(email string) error {
    ctx := context.Background()
    
    // Clear all lockout data on successful login
    attemptKey := fmt.Sprintf("lockout:attempts:%s", email)
    levelKey := fmt.Sprintf("lockout:level:%s", email)
    lockoutKey := fmt.Sprintf("lockout:locked:%s", email)
    
    al.redis.Del(ctx, attemptKey, levelKey, lockoutKey)
    
    al.logger.WithFields(logrus.Fields{
        "email": email,
    }).Info("Account lockout cleared after successful login")
    
    return nil
}

func (al *AccountLockout) UnlockAccount(email string, adminUser string) error {
    ctx := context.Background()
    
    // Clear all lockout data
    attemptKey := fmt.Sprintf("lockout:attempts:%s", email)
    levelKey := fmt.Sprintf("lockout:level:%s", email)
    lockoutKey := fmt.Sprintf("lockout:locked:%s", email)
    
    al.redis.Del(ctx, attemptKey, levelKey, lockoutKey)
    
    al.logger.WithFields(logrus.Fields{
        "email":      email,
        "admin_user": adminUser,
    }).Info("Account manually unlocked by admin")
    
    al.metrics.RecordAccountUnlock(email, adminUser)
    
    return nil
}
```

## 📊 Security Event Logging

### Comprehensive Security Audit System

```go
package security

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/redis/go-redis/v9"
    "github.com/sirupsen/logrus"
)

type SecurityEventLogger struct {
    redis  *redis.Client
    logger *logrus.Logger
    metrics *SecurityMetrics
}

type SecurityEvent struct {
    ID          string                 `json:"id"`
    Type        SecurityEventType      `json:"type"`
    Severity    SecuritySeverity       `json:"severity"`
    UserID      int                    `json:"user_id,omitempty"`
    Email       string                 `json:"email,omitempty"`
    IPAddress   string                 `json:"ip_address"`
    UserAgent   string                 `json:"user_agent"`
    Timestamp   time.Time              `json:"timestamp"`
    Details     map[string]interface{} `json:"details"`
    RiskScore   int                    `json:"risk_score"`
}

type SecurityEventType string

const (
    EventTypeLoginSuccess     SecurityEventType = "login_success"
    EventTypeLoginFailure     SecurityEventType = "login_failure"
    EventTypeBruteForce       SecurityEventType = "brute_force"
    EventTypeAccountLockout   SecurityEventType = "account_lockout"
    EventTypeAccountUnlock    SecurityEventType = "account_unlock"
    EventTypePasswordChange   SecurityEventType = "password_change"
    EventTypeTokenRefresh     SecurityEventType = "token_refresh"
    EventTypeTokenRevocation  SecurityEventType = "token_revocation"
    EventTypeSuspiciousActivity SecurityEventType = "suspicious_activity"
    EventTypeSecurityAlert    SecurityEventType = "security_alert"
)

type SecuritySeverity string

const (
    SeverityLow      SecuritySeverity = "low"
    SeverityMedium   SecuritySeverity = "medium"
    SeverityHigh     SecuritySeverity = "high"
    SeverityCritical SecuritySeverity = "critical"
)

func NewSecurityEventLogger(redis *redis.Client, logger *logrus.Logger) *SecurityEventLogger {
    return &SecurityEventLogger{
        redis:  redis,
        logger: logger,
    }
}

func (sel *SecurityEventLogger) LogEvent(event *SecurityEvent) error {
    ctx := context.Background()
    
    // Generate event ID
    event.ID = fmt.Sprintf("sec_%d", time.Now().UnixNano())
    
    // Calculate risk score
    event.RiskScore = sel.calculateRiskScore(event)
    
    // Store in Redis
    eventKey := fmt.Sprintf("security_event:%s", event.ID)
    eventData, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    err = sel.redis.Set(ctx, eventKey, eventData, 30*24*time.Hour).Err() // Keep for 30 days
    if err != nil {
        return fmt.Errorf("failed to store event: %w", err)
    }
    
    // Add to time-series for analysis
    timeSeriesKey := fmt.Sprintf("security_events:%s:%s", event.Type, time.Now().Format("2006-01-02"))
    sel.redis.ZAdd(ctx, timeSeriesKey, redis.Z{
        Score:  float64(event.Timestamp.Unix()),
        Member: event.ID,
    })
    sel.redis.Expire(ctx, timeSeriesKey, 30*24*time.Hour)
    
    // Log to application logger
    sel.logger.WithFields(logrus.Fields{
        "event_id":    event.ID,
        "event_type":  event.Type,
        "severity":    event.Severity,
        "user_id":     event.UserID,
        "email":       event.Email,
        "ip_address":  event.IPAddress,
        "risk_score":  event.RiskScore,
    }).Info("Security event logged")
    
    // Check for security alerts
    if event.RiskScore >= 80 {
        sel.triggerSecurityAlert(event)
    }
    
    sel.metrics.RecordSecurityEvent(event.Type, event.Severity, event.RiskScore)
    
    return nil
}

func (sel *SecurityEventLogger) calculateRiskScore(event *SecurityEvent) int {
    score := 0
    
    // Base score by event type
    switch event.Type {
    case EventTypeLoginSuccess:
        score = 10
    case EventTypeLoginFailure:
        score = 30
    case EventTypeBruteForce:
        score = 80
    case EventTypeAccountLockout:
        score = 70
    case EventTypeSuspiciousActivity:
        score = 60
    case EventTypeSecurityAlert:
        score = 90
    }
    
    // Adjust by severity
    switch event.Severity {
    case SeverityLow:
        score += 10
    case SeverityMedium:
        score += 30
    case SeverityHigh:
        score += 60
    case SeverityCritical:
        score += 90
    }
    
    // Adjust by frequency (if multiple events from same IP)
    recentEvents := sel.getRecentEventsFromIP(event.IPAddress, 5*time.Minute)
    if len(recentEvents) > 5 {
        score += 20
    }
    
    return score
}

func (sel *SecurityEventLogger) getRecentEventsFromIP(ipAddress string, duration time.Duration) []SecurityEvent {
    ctx := context.Background()
    cutoff := time.Now().Add(-duration)
    
    // This is a simplified implementation
    // In production, you'd use a more sophisticated query
    return []SecurityEvent{}
}

func (sel *SecurityEventLogger) triggerSecurityAlert(event *SecurityEvent) {
    alert := SecurityAlert{
        EventID:    event.ID,
        Type:       "high_risk_event",
        Severity:   event.Severity,
        Message:    fmt.Sprintf("High-risk security event detected: %s", event.Type),
        Timestamp:  time.Now(),
        Details:    event.Details,
    }
    
    // Send to security team
    sel.sendSecurityAlert(alert)
    
    sel.logger.WithFields(logrus.Fields{
        "event_id": event.ID,
        "risk_score": event.RiskScore,
    }).Error("Security alert triggered")
}

type SecurityAlert struct {
    EventID   string                 `json:"event_id"`
    Type      string                 `json:"type"`
    Severity  SecuritySeverity       `json:"severity"`
    Message   string                 `json:"message"`
    Timestamp time.Time              `json:"timestamp"`
    Details   map[string]interface{} `json:"details"`
}

func (sel *SecurityEventLogger) sendSecurityAlert(alert SecurityAlert) {
    // Implementation would send to security team
    // Email, Slack, PagerDuty, etc.
}
```

## 🔐 Session Security Management

### Advanced Session Security

```go
package security

import (
    "context"
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "time"

    "github.com/redis/go-redis/v9"
    "github.com/sirupsen/logrus"
)

type SessionSecurityManager struct {
    redis  *redis.Client
    logger *logrus.Logger
    metrics *SecurityMetrics
}

type SessionConfig struct {
    MaxSessionsPerUser int
    SessionTimeout     time.Duration
    IdleTimeout        time.Duration
    RequireReauth      time.Duration
    AllowedIPs         []string
    BlockedIPs         []string
}

type Session struct {
    ID           string    `json:"id"`
    UserID       int       `json:"user_id"`
    Email        string    `json:"email"`
    IPAddress    string    `json:"ip_address"`
    UserAgent    string    `json:"user_agent"`
    CreatedAt    time.Time `json:"created_at"`
    LastActivity time.Time `json:"last_activity"`
    ExpiresAt    time.Time `json:"expires_at"`
    IsActive     bool      `json:"is_active"`
    RiskScore    int       `json:"risk_score"`
}

func NewSessionSecurityManager(redis *redis.Client, logger *logrus.Logger) *SessionSecurityManager {
    return &SessionSecurityManager{
        redis:  redis,
        logger: logger,
    }
}

func (ssm *SessionSecurityManager) CreateSession(userID int, email, ipAddress, userAgent string) (*Session, error) {
    ctx := context.Background()
    
    // Check if user has too many active sessions
    activeSessions, err := ssm.getActiveSessionsForUser(userID)
    if err != nil {
        return nil, fmt.Errorf("failed to get active sessions: %w", err)
    }
    
    if len(activeSessions) >= 5 { // Max 5 sessions per user
        // Remove oldest session
        oldestSession := ssm.findOldestSession(activeSessions)
        if oldestSession != nil {
            ssm.RevokeSession(oldestSession.ID)
        }
    }
    
    // Generate secure session ID
    sessionID, err := ssm.generateSecureSessionID()
    if err != nil {
        return nil, fmt.Errorf("failed to generate session ID: %w", err)
    }
    
    // Calculate risk score for this session
    riskScore := ssm.calculateSessionRiskScore(ipAddress, userAgent)
    
    // Create session
    session := &Session{
        ID:           sessionID,
        UserID:       userID,
        Email:        email,
        IPAddress:    ipAddress,
        UserAgent:    userAgent,
        CreatedAt:    time.Now(),
        LastActivity: time.Now(),
        ExpiresAt:    time.Now().Add(24 * time.Hour),
        IsActive:     true,
        RiskScore:    riskScore,
    }
    
    // Store session
    sessionKey := fmt.Sprintf("session:%s", sessionID)
    sessionData, err := json.Marshal(session)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal session: %w", err)
    }
    
    err = ssm.redis.Set(ctx, sessionKey, sessionData, 24*time.Hour).Err()
    if err != nil {
        return nil, fmt.Errorf("failed to store session: %w", err)
    }
    
    // Add to user's session list
    userSessionsKey := fmt.Sprintf("user_sessions:%d", userID)
    ssm.redis.SAdd(ctx, userSessionsKey, sessionID)
    ssm.redis.Expire(ctx, userSessionsKey, 24*time.Hour)
    
    ssm.logger.WithFields(logrus.Fields{
        "session_id": sessionID,
        "user_id":    userID,
        "ip_address": ipAddress,
        "risk_score": riskScore,
    }).Info("Session created")
    
    ssm.metrics.RecordSessionCreated(userID, riskScore)
    
    return session, nil
}

func (ssm *SessionSecurityManager) ValidateSession(sessionID string) (*Session, error) {
    ctx := context.Background()
    
    sessionKey := fmt.Sprintf("session:%s", sessionID)
    sessionData, err := ssm.redis.Get(ctx, sessionKey).Result()
    if err != nil {
        if err == redis.Nil {
            return nil, fmt.Errorf("session not found")
        }
        return nil, fmt.Errorf("failed to get session: %w", err)
    }
    
    var session Session
    if err := json.Unmarshal([]byte(sessionData), &session); err != nil {
        return nil, fmt.Errorf("failed to unmarshal session: %w", err)
    }
    
    // Check if session is active
    if !session.IsActive {
        return nil, fmt.Errorf("session is inactive")
    }
    
    // Check if session has expired
    if time.Now().After(session.ExpiresAt) {
        ssm.RevokeSession(sessionID)
        return nil, fmt.Errorf("session has expired")
    }
    
    // Update last activity
    session.LastActivity = time.Now()
    ssm.updateSession(&session)
    
    return &session, nil
}

func (ssm *SessionSecurityManager) RevokeSession(sessionID string) error {
    ctx := context.Background()
    
    // Get session details
    session, err := ssm.ValidateSession(sessionID)
    if err != nil {
        return err
    }
    
    // Mark session as inactive
    session.IsActive = false
    ssm.updateSession(session)
    
    // Remove from user's session list
    userSessionsKey := fmt.Sprintf("user_sessions:%d", session.UserID)
    ssm.redis.SRem(ctx, userSessionsKey, sessionID)
    
    ssm.logger.WithFields(logrus.Fields{
        "session_id": sessionID,
        "user_id":    session.UserID,
    }).Info("Session revoked")
    
    ssm.metrics.RecordSessionRevoked(session.UserID)
    
    return nil
}

func (ssm *SessionSecurityManager) RevokeAllUserSessions(userID int) error {
    ctx := context.Background()
    
    userSessionsKey := fmt.Sprintf("user_sessions:%d", userID)
    sessionIDs, err := ssm.redis.SMembers(ctx, userSessionsKey).Result()
    if err != nil {
        return fmt.Errorf("failed to get user sessions: %w", err)
    }
    
    for _, sessionID := range sessionIDs {
        ssm.RevokeSession(sessionID)
    }
    
    ssm.logger.WithFields(logrus.Fields{
        "user_id":      userID,
        "session_count": len(sessionIDs),
    }).Info("All user sessions revoked")
    
    return nil
}

func (ssm *SessionSecurityManager) generateSecureSessionID() (string, error) {
    bytes := make([]byte, 32)
    if _, err := rand.Read(bytes); err != nil {
        return "", fmt.Errorf("failed to generate random bytes: %w", err)
    }
    return hex.EncodeToString(bytes), nil
}

func (ssm *SessionSecurityManager) calculateSessionRiskScore(ipAddress, userAgent string) int {
    score := 0
    
    // Check for suspicious IP patterns
    if ssm.isSuspiciousIP(ipAddress) {
        score += 30
    }
    
    // Check for suspicious user agent
    if ssm.isSuspiciousUserAgent(userAgent) {
        score += 20
    }
    
    // Check for recent failed attempts from this IP
    recentFailures := ssm.getRecentFailuresFromIP(ipAddress, time.Hour)
    if recentFailures > 3 {
        score += 25
    }
    
    return score
}

func (ssm *SessionSecurityManager) isSuspiciousIP(ipAddress string) bool {
    // Implementation would check against known malicious IPs
    // Tor exit nodes, VPN services, etc.
    return false
}

func (ssm *SessionSecurityManager) isSuspiciousUserAgent(userAgent string) bool {
    suspiciousPatterns := []string{
        "bot", "crawler", "spider", "scraper",
        "curl", "wget", "python-requests",
    }
    
    userAgentLower := strings.ToLower(userAgent)
    for _, pattern := range suspiciousPatterns {
        if strings.Contains(userAgentLower, pattern) {
            return true
        }
    }
    
    return false
}

func (ssm *SessionSecurityManager) getRecentFailuresFromIP(ipAddress string, duration time.Duration) int {
    // Implementation would query recent failed attempts
    return 0
}
```

## 📊 Security Monitoring and Alerting

### Security Metrics and Monitoring

```go
package security

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

type SecurityMetrics struct {
    bruteForceAttempts    prometheus.Counter
    accountLockouts       prometheus.Counter
    securityEvents        prometheus.Counter
    sessionCreations      prometheus.Counter
    sessionRevocations    prometheus.Counter
    riskScoreDistribution prometheus.Histogram
    securityAlerts        prometheus.Counter
}

func NewSecurityMetrics() *SecurityMetrics {
    return &SecurityMetrics{
        bruteForceAttempts: promauto.NewCounter(prometheus.CounterOpts{
            Name: "security_brute_force_attempts_total",
            Help: "Total number of brute force attempts",
        }),
        accountLockouts: promauto.NewCounter(prometheus.CounterOpts{
            Name: "security_account_lockouts_total",
            Help: "Total number of account lockouts",
        }),
        securityEvents: promauto.NewCounter(prometheus.CounterOpts{
            Name: "security_events_total",
            Help: "Total number of security events",
        }),
        sessionCreations: promauto.NewCounter(prometheus.CounterOpts{
            Name: "security_sessions_created_total",
            Help: "Total number of sessions created",
        }),
        sessionRevocations: promauto.NewCounter(prometheus.CounterOpts{
            Name: "security_sessions_revoked_total",
            Help: "Total number of sessions revoked",
        }),
        riskScoreDistribution: promauto.NewHistogram(prometheus.HistogramOpts{
            Name: "security_risk_score_distribution",
            Help: "Distribution of security risk scores",
        }),
        securityAlerts: promauto.NewCounter(prometheus.CounterOpts{
            Name: "security_alerts_total",
            Help: "Total number of security alerts",
        }),
    }
}

func (sm *SecurityMetrics) RecordBruteForceAttempt(email, ipAddress string) {
    sm.bruteForceAttempts.Inc()
}

func (sm *SecurityMetrics) RecordAccountLockout(email string, level int, duration time.Duration) {
    sm.accountLockouts.Inc()
}

func (sm *SecurityMetrics) RecordSecurityEvent(eventType SecurityEventType, severity SecuritySeverity, riskScore int) {
    sm.securityEvents.Inc()
    sm.riskScoreDistribution.Observe(float64(riskScore))
}

func (sm *SecurityMetrics) RecordSessionCreated(userID int, riskScore int) {
    sm.sessionCreations.Inc()
}

func (sm *SecurityMetrics) RecordSessionRevoked(userID int) {
    sm.sessionRevocations.Inc()
}

func (sm *SecurityMetrics) RecordSecurityAlert() {
    sm.securityAlerts.Inc()
}
```

## 🚀 Production Configuration

### Security Configuration

```bash
# Security Configuration
SECURITY_BRUTE_FORCE_MAX_ATTEMPTS=5
SECURITY_BRUTE_FORCE_LOCKOUT_DURATION=15m
SECURITY_ACCOUNT_MAX_SESSIONS=5
SECURITY_SESSION_TIMEOUT=24h
SECURITY_IDLE_TIMEOUT=2h
SECURITY_RISK_THRESHOLD=80

# Monitoring Configuration
SECURITY_MONITORING_ENABLED=true
SECURITY_ALERT_EMAIL=security@company.com
SECURITY_ALERT_SLACK_WEBHOOK=https://hooks.slack.com/...
SECURITY_AUDIT_RETENTION_DAYS=90

# Compliance Configuration
GDPR_ENABLED=true
SOX_COMPLIANCE=true
AUDIT_LOGGING_ENABLED=true
```

This lesson provides comprehensive security implementation with production-level features including brute force protection, account lockout, security event logging, session management, monitoring, and compliance features!

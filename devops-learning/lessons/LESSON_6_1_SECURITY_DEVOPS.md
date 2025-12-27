# Lesson 6.1: Security in DevOps (DevSecOps)

## Learning Objectives

By the end of this lesson, you will understand:

- DevSecOps principles
- Security scanning (SAST, DAST)
- Dependency scanning
- Secrets management
- How to secure the Expense Tracker application
- JWT token security
- API key management

## What is DevSecOps?

### Definition

**DevSecOps** integrates security practices into the DevOps pipeline, making security everyone's responsibility.

### Principles

- **Shift Left**: Security early in development
- **Automation**: Automated security checks
- **Continuous**: Security throughout lifecycle
- **Collaboration**: Security, Dev, and Ops work together

## Security Scanning

### SAST (Static Application Security Testing)

**SAST** analyzes source code for vulnerabilities.

**Tools**:
- **SonarQube**: Code quality and security
- **ESLint Security Plugin**: JavaScript security
- **npm audit**: Node.js dependency scanning

**Expense Tracker**:
```bash
# Run security audit
npm audit

# Fix vulnerabilities
npm audit fix
```

### DAST (Dynamic Application Security Testing)

**DAST** tests running applications for vulnerabilities.

**Tools**:
- **OWASP ZAP**: Web app security testing
- **Burp Suite**: Security testing
- **Snyk**: Dependency and container scanning

### Dependency Scanning

**Scan dependencies** for known vulnerabilities.

**Expense Tracker**:
```bash
# npm audit
npm audit

# Snyk
npx snyk test

# Add to CI/CD
- name: Security audit
  run: npm audit --audit-level=moderate
```

## Secrets Management

### Never Commit Secrets

**❌ Bad**:
```javascript
const API_KEY = 'sk-1234567890';
```

**✅ Good**:
```javascript
const API_KEY = process.env.GOOGLE_VISION_API_KEY;
```

### Use Environment Variables

**Expense Tracker**:
```bash
# .env file (not committed)
GOOGLE_VISION_API_KEY=your-key
OPENAI_API_KEY=your-key
JWT_SECRET=your-secret
MONGODB_URI=mongodb://...
```

### Use Secret Management Services

- **GitHub Secrets**: For CI/CD
- **Google Secret Manager**: For Cloud Run
- **AWS Secrets Manager**: For AWS services

## JWT Token Security

### Best Practices

1. **Use Strong Secrets**: Long, random secrets
2. **Set Expiration**: Short token lifetimes
3. **HTTPS Only**: Never send over HTTP
4. **Validate Tokens**: Always verify signatures

**Expense Tracker**:
```javascript
// Generate token
const token = jwt.sign(
  { userId: user.id },
  process.env.JWT_SECRET,
  { expiresIn: '1h' }
);

// Verify token
const decoded = jwt.verify(token, process.env.JWT_SECRET);
```

## API Key Security

### Secure Storage

- Store in environment variables
- Use secret management services
- Rotate keys regularly
- Never log keys

**Expense Tracker**:
- Google Vision API key in Google Secret Manager
- OpenAI API key in GitHub Secrets
- Never commit to repository

## Security in CI/CD

### Add Security Checks

```yaml
- name: Security audit
  run: npm audit --audit-level=moderate

- name: Snyk scan
  run: npx snyk test --severity-threshold=high
```

## Key Takeaways

1. **Security is everyone's responsibility**
2. **Automate security checks** in CI/CD
3. **Never commit secrets**
4. **Scan dependencies** regularly
5. **Use secret management** services

---

**Next Lesson**: [Lesson 6.2: Database Management](LESSON_6_2_DATABASE_MANAGEMENT.md)


# Lesson 1.2: Version Control with Git

## Learning Objectives

By the end of this lesson, you will understand:

- Git fundamentals and core concepts
- Git workflows (Git Flow, GitHub Flow, GitLab Flow)
- Branching strategies for different scenarios
- Commit best practices
- Pull requests and code review
- How to implement Git workflows for the Expense Tracker app

## What is Version Control?

### Definition

**Version Control** (also called Source Control) is a system that tracks changes to files over time. It allows you to:
- See what changed and when
- Revert to previous versions
- Work on multiple features simultaneously
- Collaborate with others safely

### Why Version Control Matters

**Without Version Control**:
- Lose code when files are deleted
- Can't see what changed
- Hard to collaborate
- No way to revert mistakes

**With Version Control**:
- Full history of changes
- Easy collaboration
- Safe experimentation
- Professional development practices

## Git Fundamentals

### What is Git?

**Git** is a distributed version control system created by Linus Torvalds in 2005. It's the most popular version control system today.

### Key Concepts

#### 1. Repository (Repo)

A **repository** is a directory that contains your project files and the entire history of changes.

**Expense Tracker Example**:
```
expense-tracker/
├── frontend/          # React app
├── backend/           # Node.js API
├── .git/             # Git repository data
└── README.md
```

#### 2. Commit

A **commit** is a snapshot of your files at a specific point in time. Each commit has:
- **Hash**: Unique identifier (e.g., `a1b2c3d`)
- **Message**: Description of changes
- **Author**: Who made the change
- **Timestamp**: When it was made

**Expense Tracker Example**:
```
Commit: a1b2c3d
Author: John Doe
Date: 2024-01-15 10:30:00
Message: Add receipt upload feature

- Add camera component
- Implement image upload API
- Add receipt processing endpoint
```

#### 3. Branch

A **branch** is a parallel version of your code. It allows you to work on features without affecting the main codebase.

**Expense Tracker Example**:
```
main (production-ready code)
├── feature/receipt-upload (new feature)
├── feature/analytics (new feature)
└── bugfix/login-error (fixing bug)
```

#### 4. Merge

A **merge** combines changes from one branch into another.

**Expense Tracker Example**:
- Work on `feature/receipt-upload` branch
- When complete, merge into `main`
- All changes from feature branch are now in main

#### 5. Remote

A **remote** is a version of your repository hosted elsewhere (GitHub, GitLab, etc.).

**Expense Tracker Example**:
- Local repository on your computer
- Remote repository on GitHub
- Push local changes to remote
- Pull remote changes to local

## Git Workflows

### 1. Git Flow

**Best For**: Projects with scheduled releases, multiple environments

**Branches**:
- `main`: Production code
- `develop`: Integration branch
- `feature/*`: New features
- `release/*`: Preparing releases
- `hotfix/*`: Emergency fixes

**Expense Tracker Example**:
```
main (v1.0.0 - production)
├── develop (integration)
│   ├── feature/receipt-upload
│   ├── feature/analytics
│   └── release/v1.1.0
└── hotfix/critical-bug
```

**Workflow**:
1. Create `feature/receipt-upload` from `develop`
2. Develop feature
3. Merge back to `develop`
4. When ready, create `release/v1.1.0` from `develop`
5. Test and fix issues
6. Merge to `main` and tag `v1.1.0`
7. Merge back to `develop`

**Pros**:
- Clear structure
- Supports multiple environments
- Good for scheduled releases

**Cons**:
- More complex
- Can be overkill for small projects
- Requires discipline

### 2. GitHub Flow

**Best For**: Continuous deployment, web applications, solo developers

**Branches**:
- `main`: Production-ready code
- `feature/*`: New features (short-lived)

**Expense Tracker Example**:
```
main (always deployable)
├── feature/receipt-upload
├── feature/analytics
└── bugfix/login-error
```

**Workflow**:
1. Create `feature/receipt-upload` from `main`
2. Develop feature
3. Push to remote
4. Create Pull Request (PR)
5. Review and merge to `main`
6. Deploy `main` to production

**Pros**:
- Simple and fast
- Good for continuous deployment
- Easy to understand

**Cons**:
- Less structure for complex releases
- All features go directly to production

### 3. GitLab Flow

**Best For**: Projects needing environment branches, GitLab users

**Branches**:
- `main`: Development code
- `production`: Production code
- `feature/*`: New features
- `staging`: Staging environment

**Expense Tracker Example**:
```
production (deployed to production)
├── main (development)
│   ├── feature/receipt-upload
│   └── feature/analytics
└── staging (deployed to staging)
```

**Workflow**:
1. Create `feature/receipt-upload` from `main`
2. Develop feature
3. Merge to `main`
4. Deploy `main` to staging
5. Test in staging
6. Merge `main` to `production`
7. Deploy `production` to production

**Pros**:
- Environment branches
- Clear deployment path
- Good for staging environments

**Cons**:
- More branches to manage
- Requires discipline

## Branching Strategies

### Feature Branches

**Purpose**: Develop new features in isolation

**Naming**: `feature/feature-name`

**Expense Tracker Example**:
```bash
# Create feature branch
git checkout -b feature/receipt-upload

# Work on feature
# ... make changes ...

# Commit changes
git add .
git commit -m "Add receipt upload component"

# Push to remote
git push origin feature/receipt-upload

# Create Pull Request
# Merge when approved
```

### Bug Fix Branches

**Purpose**: Fix bugs without affecting main code

**Naming**: `bugfix/issue-description` or `fix/issue-description`

**Expense Tracker Example**:
```bash
# Create bugfix branch
git checkout -b bugfix/login-error

# Fix the bug
# ... fix code ...

# Commit fix
git commit -m "Fix login error on invalid credentials"

# Push and create PR
```

### Hotfix Branches

**Purpose**: Fix critical production issues quickly

**Naming**: `hotfix/issue-description`

**Expense Tracker Example**:
```bash
# Create hotfix from main (production)
git checkout main
git checkout -b hotfix/critical-security-issue

# Fix the issue
# ... fix code ...

# Commit and merge to main
git commit -m "Fix critical security vulnerability"
git checkout main
git merge hotfix/critical-security-issue

# Also merge to develop
git checkout develop
git merge hotfix/critical-security-issue
```

### Release Branches

**Purpose**: Prepare a new release version

**Naming**: `release/v1.2.0` or `release/version-number`

**Expense Tracker Example**:
```bash
# Create release branch
git checkout -b release/v1.2.0

# Final testing and bug fixes
# Update version numbers
# Update changelog

# Merge to main and tag
git checkout main
git merge release/v1.2.0
git tag v1.2.0

# Merge back to develop
git checkout develop
git merge release/v1.2.0
```

## Commit Best Practices

### Commit Message Format

**Good Commit Messages**:
- Clear and descriptive
- Explain "what" and "why"
- Use imperative mood ("Add feature" not "Added feature")
- Reference issues/tickets if applicable

**Examples**:
```
✅ Good:
- "Add receipt upload feature"
- "Fix login error on invalid credentials"
- "Update API documentation"
- "Refactor expense categorization logic"

❌ Bad:
- "fix"
- "update"
- "changes"
- "WIP"
- "asdf"
```

### Conventional Commits

A specification for commit messages:

**Format**: `<type>(<scope>): <description>`

**Types**:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Formatting
- `refactor`: Code refactoring
- `test`: Adding tests
- `chore`: Maintenance tasks

**Expense Tracker Examples**:
```
feat(receipt): Add camera upload functionality
fix(auth): Fix JWT token expiration issue
docs(api): Update API endpoint documentation
refactor(expenses): Simplify expense categorization
test(receipt): Add unit tests for receipt processing
chore(deps): Update dependencies to latest versions
```

### Commit Frequency

**Best Practice**: Commit often, push regularly

**Guidelines**:
- Commit when a logical unit of work is complete
- Don't commit broken code
- Don't wait too long (harder to revert)
- Push to remote at least daily

**Expense Tracker Example**:
```
Day 1:
- Commit: "Add receipt upload UI component"
- Commit: "Add image upload API endpoint"
- Push: At end of day

Day 2:
- Commit: "Integrate Google Vision API"
- Commit: "Add error handling for API failures"
- Push: At end of day
```

## Pull Requests (PRs)

### What is a Pull Request?

A **Pull Request** (PR) is a request to merge changes from one branch into another. It includes:
- Code changes (diff)
- Description of changes
- Reviewers
- Tests
- Related issues

### PR Best Practices

**1. Clear Title and Description**:
```
Title: Add receipt upload feature

Description:
- Add camera component for taking photos
- Implement image upload to S3
- Integrate Google Vision API for OCR
- Add receipt processing endpoint

Closes #123
```

**2. Small, Focused PRs**:
- One feature per PR
- Easier to review
- Faster to merge
- Less risk

**3. Include Tests**:
- Unit tests
- Integration tests
- Manual testing steps

**4. Request Reviews**:
- Even solo: review your own code
- Get feedback before merging
- Catch issues early

**Expense Tracker Example**:
```
PR: Add receipt upload feature

Changes:
- Add CameraUpload component
- Add /api/receipts/upload endpoint
- Integrate Google Vision API
- Add error handling

Testing:
- [x] Unit tests pass
- [x] Manual testing completed
- [x] Error cases handled

Related: #45
```

## Code Review

### Why Code Review?

- **Catch Bugs**: Find issues before production
- **Share Knowledge**: Team learns from each other
- **Maintain Quality**: Enforce coding standards
- **Documentation**: Comments explain code

### Review Checklist

**Functionality**:
- [ ] Does it work as intended?
- [ ] Are edge cases handled?
- [ ] Are error cases handled?

**Code Quality**:
- [ ] Is code readable?
- [ ] Are there code smells?
- [ ] Is it well-documented?

**Testing**:
- [ ] Are there tests?
- [ ] Do tests pass?
- [ ] Is coverage adequate?

**Security**:
- [ ] Are there security issues?
- [ ] Are secrets handled properly?
- [ ] Is input validated?

**Performance**:
- [ ] Is it performant?
- [ ] Are there bottlenecks?
- [ ] Is it optimized?

## Expense Tracker: Git Workflow Implementation

### Repository Structure

```
expense-tracker/
├── .git/
├── .gitignore
├── README.md
├── frontend/
│   ├── src/
│   ├── package.json
│   └── ...
├── backend/
│   ├── src/
│   ├── package.json
│   └── ...
└── docs/
    └── ...
```

### .gitignore File

**Expense Tracker .gitignore**:
```gitignore
# Dependencies
node_modules/
package-lock.json
yarn.lock

# Build outputs
dist/
build/
*.log

# Environment variables
.env
.env.local
.env.production

# IDE
.vscode/
.idea/
*.swp
*.swo

# OS
.DS_Store
Thumbs.db

# Testing
coverage/
.nyc_output/

# Misc
*.pem
*.key
```

### Branch Strategy (GitHub Flow)

**For Expense Tracker**:
- `main`: Production-ready code
- `feature/*`: New features
- `bugfix/*`: Bug fixes

**Example Branches**:
```
main
├── feature/receipt-upload
├── feature/analytics-dashboard
├── feature/subscription-management
├── bugfix/login-error
└── bugfix/receipt-processing-timeout
```

### Workflow Example: Adding Receipt Upload Feature

**Step 1: Create Feature Branch**
```bash
git checkout main
git pull origin main
git checkout -b feature/receipt-upload
```

**Step 2: Develop Feature**
```bash
# Make changes
# ... edit files ...

# Stage changes
git add frontend/src/components/CameraUpload.tsx
git add backend/src/routes/receipts.ts

# Commit
git commit -m "feat(receipt): Add camera upload component and API endpoint"
```

**Step 3: Push and Create PR**
```bash
git push origin feature/receipt-upload
# Create PR on GitHub
```

**Step 4: Review and Merge**
```bash
# After PR approved, merge on GitHub
# Then update local main
git checkout main
git pull origin main
```

**Step 5: Clean Up**
```bash
# Delete local branch
git branch -d feature/receipt-upload

# Delete remote branch (if not auto-deleted)
git push origin --delete feature/receipt-upload
```

### Commit Examples for Expense Tracker

**Feature Commits**:
```
feat(receipt): Add camera upload functionality
feat(analytics): Add spending by category chart
feat(auth): Add JWT token refresh endpoint
```

**Bug Fix Commits**:
```
fix(receipt): Fix image upload timeout error
fix(auth): Fix JWT token expiration issue
fix(api): Fix CORS error for frontend requests
```

**Refactoring Commits**:
```
refactor(expenses): Simplify expense categorization logic
refactor(api): Extract common error handling middleware
```

**Documentation Commits**:
```
docs(api): Update API endpoint documentation
docs(readme): Add setup instructions
```

**Test Commits**:
```
test(receipt): Add unit tests for receipt processing
test(api): Add integration tests for auth endpoints
```

## Git Commands Cheat Sheet

### Basic Commands

```bash
# Initialize repository
git init

# Clone repository
git clone <url>

# Check status
git status

# Stage files
git add <file>
git add .  # All files

# Commit
git commit -m "message"

# Push
git push origin <branch>

# Pull
git pull origin <branch>
```

### Branch Commands

```bash
# List branches
git branch

# Create branch
git checkout -b <branch-name>

# Switch branch
git checkout <branch-name>

# Delete branch
git branch -d <branch-name>

# Merge branch
git merge <branch-name>
```

### History Commands

```bash
# View commit history
git log

# View changes
git diff

# View file history
git log <file>

# Revert changes
git checkout -- <file>
```

## Common Git Scenarios

### Scenario 1: Undo Last Commit (Keep Changes)

```bash
git reset --soft HEAD~1
# Changes are staged, ready to recommit
```

### Scenario 2: Undo Last Commit (Discard Changes)

```bash
git reset --hard HEAD~1
# ⚠️ Warning: This permanently deletes changes
```

### Scenario 3: Update Branch with Latest Main

```bash
git checkout feature/my-feature
git fetch origin
git merge origin/main
# Or: git rebase origin/main
```

### Scenario 4: Fix Commit Message

```bash
git commit --amend -m "New commit message"
```

### Scenario 5: Stash Changes

```bash
# Save changes temporarily
git stash

# Apply stashed changes
git stash pop

# List stashes
git stash list
```

## Key Takeaways

1. **Use Version Control**: Always use Git for projects
2. **Choose Right Workflow**: GitHub Flow for most projects
3. **Commit Often**: Small, logical commits
4. **Write Good Messages**: Clear, descriptive commit messages
5. **Use Branches**: Isolate features and fixes
6. **Review Code**: Even solo, review your own code
7. **Keep Main Clean**: Only merge tested, working code

## Common Pitfalls

1. **Committing Secrets**: Never commit API keys, passwords
2. **Large Commits**: Hard to review and revert
3. **Bad Messages**: "fix" doesn't explain what was fixed
4. **Merging Broken Code**: Always test before merging
5. **Not Using Branches**: Working directly on main

## Further Reading

### Documentation
- Git Official Documentation: https://git-scm.com/doc
- GitHub Guides: https://guides.github.com
- GitLab Flow: https://docs.gitlab.com/ee/topics/gitlab_flow.html

### Books
- "Pro Git" by Scott Chacon
- "Git Pocket Guide" by Richard Silverman

### Interactive Learning
- Learn Git Branching: https://learngitbranching.js.org
- GitHub Learning Lab: https://lab.github.com

## Exercises

### Exercise 1: Set Up Git Repository

1. Initialize a Git repository for Expense Tracker
2. Create `.gitignore` file
3. Make initial commit
4. Create GitHub repository
5. Push to remote

### Exercise 2: Feature Branch Workflow

1. Create `feature/receipt-upload` branch
2. Make some changes
3. Commit with good message
4. Push to remote
5. Create Pull Request (even if solo, practice the process)

### Exercise 3: Commit Message Practice

Write commit messages for these scenarios:
- Added a new API endpoint for expenses
- Fixed a bug where login fails with special characters
- Updated documentation
- Refactored expense categorization code
- Added tests for receipt processing

---

**Next Lesson**: [Lesson 2.1: CI/CD Fundamentals](LESSON_2_1_CI_CD_FUNDAMENTALS.md)


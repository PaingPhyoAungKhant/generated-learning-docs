# 📋 Lesson 5.2: Kanban Methodology

## 📚 Learning Objectives

By the end of this lesson, you will be able to:
- Understand Kanban principles and practices
- Implement Kanban boards for your Go microservice project
- Apply Kanban metrics and continuous improvement
- Choose between Scrum and Kanban for different scenarios
- Use Kanban tools and techniques effectively

---

## 🎯 What is Kanban?

Kanban is a **visual workflow management method** that helps teams visualize work, limit work-in-progress (WIP), and maximize efficiency. Originally developed by Toyota for manufacturing, it has been adapted for software development and project management.

### Kanban vs Scrum

**Kanban**:
- Continuous flow of work
- No fixed timeboxes (sprints)
- Work is pulled as capacity allows
- Focus on flow efficiency
- Changes can be made anytime

**Scrum**:
- Time-boxed iterations (sprints)
- Work is planned and committed to
- Focus on delivering value in sprints
- Changes are limited during sprint
- Regular ceremonies (standups, retrospectives)

---

## 📊 Kanban Principles

### 1. Visualize Work

**Kanban Board Structure**:
```markdown
| To Do | In Progress | Code Review | Testing | Done |
|-------|-------------|-------------|---------|------|
|       |             |             |         |      |
```

**Example for Go Microservice LMS**:
```markdown
| Backlog | Analysis | Development | Review | Testing | Deploy | Done |
|---------|----------|-------------|--------|---------|--------|------|
| User Auth | Course API | User API | Auth Tests | Deploy Auth | ✅ |
| Course Mgmt | | | | | | |
| Enrollment | | | | | | |
```

### 2. Limit Work in Progress (WIP)

**WIP Limits Example**:
```markdown
| To Do | In Progress (2) | Code Review (1) | Testing (2) | Done |
|-------|-----------------|-----------------|-------------|------|
| Task 4 | Task 1 | Task 2 | Task 3 | ✅ |
| Task 5 | Task 6 | | | |
```

**Benefits of WIP Limits**:
- Prevents overloading team members
- Identifies bottlenecks quickly
- Improves focus and quality
- Reduces context switching

### 3. Manage Flow

**Flow Metrics**:
- **Lead Time**: Time from request to completion
- **Cycle Time**: Time from start to completion
- **Throughput**: Number of items completed per time period
- **Work in Progress**: Number of items currently being worked on

---

## 🏗️ Implementing Kanban for Go Microservice LMS

### Step 1: Design Your Kanban Board

**Service Development Board**:
```markdown
| Backlog | Ready | In Dev | Code Review | Testing | Staging | Production |
|---------|-------|--------|-------------|---------|---------|------------|
| WIP: ∞  | WIP: 3| WIP: 2 | WIP: 1      | WIP: 2  | WIP: 1  | WIP: ∞     |
```

**Column Definitions**:

**Backlog**:
- All potential work items
- Prioritized by business value
- No WIP limit (infinite capacity)

**Ready**:
- Work items ready to be started
- Requirements are clear
- Dependencies are resolved
- WIP Limit: 3 items

**In Development**:
- Work actively being coded
- Developer assigned
- WIP Limit: 2 items (one per developer)

**Code Review**:
- Code ready for peer review
- Pull request created
- WIP Limit: 1 item (focus on quality)

**Testing**:
- Code ready for testing
- Deployed to test environment
- WIP Limit: 2 items

**Staging**:
- Ready for production deployment
- All tests passing
- WIP Limit: 1 item

**Production**:
- Deployed and live
- No WIP limit

### Step 2: Define Work Item Types

**User Story Cards**:
```markdown
┌─────────────────────────────────────┐
│ [STORY] User Registration           │
│                                     │
│ As a new user                       │
│ I want to register for an account   │
│ So that I can access the LMS        │
│                                     │
│ Priority: High                      │
│ Size: Medium                        │
│ Assignee: Dev1                      │
│                                     │
│ Acceptance Criteria:                │
│ • Email validation                  │
│ • Password requirements             │
│ • Confirmation email                │
└─────────────────────────────────────┘
```

**Bug Cards**:
```markdown
┌─────────────────────────────────────┐
│ [BUG] Login fails with valid creds  │
│                                     │
│ Environment: Staging                │
│ Severity: High                      │
│ Reporter: QA Team                   │
│                                     │
│ Steps to Reproduce:                 │
│ 1. Go to login page                 │
│ 2. Enter valid credentials          │
│ 3. Click login                      │
│                                     │
│ Expected: Successful login          │
│ Actual: Error message               │
└─────────────────────────────────────┘
```

**Technical Task Cards**:
```markdown
┌─────────────────────────────────────┐
│ [TASK] Set up CI/CD pipeline        │
│                                     │
│ Description:                        │
│ Configure automated testing and     │
│ deployment for auth service         │
│                                     │
│ Dependencies:                       │
│ • Docker setup complete             │
│ • Test environment ready            │
│                                     │
│ Estimated Effort: 2 days            │
│ Assignee: DevOps                    │
└─────────────────────────────────────┘
```

### Step 3: Establish Workflow Rules

**Definition of Ready**:
```markdown
A work item is "Ready" when:
✅ Requirements are clearly defined
✅ Acceptance criteria are written
✅ Dependencies are identified and resolved
✅ Technical approach is agreed upon
✅ Effort is estimated
✅ Priority is assigned
```

**Definition of Done**:
```markdown
A work item is "Done" when:
✅ Code is written and follows style guide
✅ Unit tests are written and passing
✅ Integration tests are passing
✅ Code review is completed and approved
✅ Documentation is updated
✅ Deployed to production
✅ Stakeholder acceptance is obtained
```

**Workflow Rules**:
```markdown
1. Work items move from left to right only
2. WIP limits must be respected
3. Blocked items are clearly marked
4. No work can be started without pulling from "Ready"
5. Regular flow reviews are conducted
```

---

## 📈 Kanban Metrics and Analytics

### Lead Time and Cycle Time

**Measuring Flow**:
```go
// Example: Tracking work item metrics
type WorkItem struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Type        string    `json:"type"`
    CreatedAt   time.Time `json:"created_at"`
    StartedAt   *time.Time `json:"started_at,omitempty"`
    CompletedAt *time.Time `json:"completed_at,omitempty"`
    Status      string    `json:"status"`
}

func (w *WorkItem) LeadTime() time.Duration {
    if w.CompletedAt == nil {
        return 0
    }
    return w.CompletedAt.Sub(w.CreatedAt)
}

func (w *WorkItem) CycleTime() time.Duration {
    if w.StartedAt == nil || w.CompletedAt == nil {
        return 0
    }
    return w.CompletedAt.Sub(*w.StartedAt)
}

// Analytics service
type AnalyticsService struct {
    workItems []WorkItem
}

func (a *AnalyticsService) AverageLeadTime() time.Duration {
    var total time.Duration
    count := 0
    
    for _, item := range a.workItems {
        if item.CompletedAt != nil {
            total += item.LeadTime()
            count++
        }
    }
    
    if count == 0 {
        return 0
    }
    
    return total / time.Duration(count)
}

func (a *AnalyticsService) Throughput(days int) int {
    cutoff := time.Now().AddDate(0, 0, -days)
    count := 0
    
    for _, item := range a.workItems {
        if item.CompletedAt != nil && item.CompletedAt.After(cutoff) {
            count++
        }
    }
    
    return count
}
```

### Cumulative Flow Diagram

**Visualizing Flow**:
```mermaid
gantt
    title Cumulative Flow Diagram
    dateFormat  YYYY-MM-DD
    section Backlog
    Item 1    :done, item1, 2024-01-01, 2024-01-05
    Item 2    :done, item2, 2024-01-02, 2024-01-06
    Item 3    :active, item3, 2024-01-03, 2024-01-07
    section In Progress
    Item 1    :done, item1-progress, 2024-01-03, 2024-01-05
    Item 2    :done, item2-progress, 2024-01-04, 2024-01-06
    Item 3    :active, item3-progress, 2024-01-05, 2024-01-07
    section Done
    Item 1    :done, item1-done, 2024-01-05, 2024-01-05
    Item 2    :done, item2-done, 2024-01-06, 2024-01-06
```

### Flow Efficiency

**Calculating Efficiency**:
```go
func (a *AnalyticsService) FlowEfficiency() float64 {
    var totalCycleTime, totalWaitTime time.Duration
    
    for _, item := range a.workItems {
        if item.CompletedAt != nil && item.StartedAt != nil {
            cycleTime := item.CycleTime()
            leadTime := item.LeadTime()
            
            totalCycleTime += cycleTime
            totalWaitTime += leadTime - cycleTime
        }
    }
    
    if totalCycleTime+totalWaitTime == 0 {
        return 0
    }
    
    return float64(totalCycleTime) / float64(totalCycleTime+totalWaitTime) * 100
}
```

---

## 🔄 Continuous Improvement with Kanban

### Kaizen (Continuous Improvement)

**Regular Improvement Activities**:

**Daily Flow Review**:
```markdown
Daily Flow Review (15 minutes):
1. Review board for blocked items
2. Check WIP limits are being respected
3. Identify bottlenecks
4. Discuss flow issues
5. Plan improvements
```

**Weekly Flow Analysis**:
```markdown
Weekly Flow Analysis (30 minutes):
1. Review metrics (lead time, cycle time, throughput)
2. Analyze cumulative flow diagram
3. Identify patterns and trends
4. Discuss improvement opportunities
5. Plan experiments for next week
```

**Monthly Retrospective**:
```markdown
Monthly Retrospective (60 minutes):
1. Review monthly metrics
2. Analyze improvement experiments
3. Identify successful changes
4. Plan new improvements
5. Update workflow rules if needed
```

### Experimentation and Learning

**A/B Testing Workflow Changes**:
```go
// Example: Testing different WIP limits
type WIPLimitExperiment struct {
    Name        string
    Description string
    StartDate   time.Time
    EndDate     time.Time
    WIPLimits   map[string]int
    Metrics     map[string]float64
}

func (e *WIPLimitExperiment) Run() {
    // Implement experiment
    // Collect metrics
    // Analyze results
}

// Example experiments
experiments := []WIPLimitExperiment{
    {
        Name:        "Reduce Dev WIP",
        Description: "Reduce development WIP from 2 to 1",
        WIPLimits: map[string]int{
            "development": 1,
            "review":      1,
            "testing":     2,
        },
    },
    {
        Name:        "Increase Review WIP",
        Description: "Increase review WIP from 1 to 2",
        WIPLimits: map[string]int{
            "development": 2,
            "review":      2,
            "testing":     2,
        },
    },
}
```

---

## 🛠️ Kanban Tools and Implementation

### Physical Kanban Board

**Materials Needed**:
- Whiteboard or wall space
- Sticky notes or cards
- Markers
- WIP limit indicators

**Setup Steps**:
1. Draw columns on whiteboard
2. Add WIP limits to each column
3. Create card templates
4. Establish workflow rules
5. Train team on process

### Digital Kanban Tools

**Tool Comparison**:

**Jira (Kanban Board)**:
```markdown
Pros:
✅ Powerful customization
✅ Integration with other tools
✅ Advanced reporting
✅ Enterprise features

Cons:
❌ Complex setup
❌ Expensive for small teams
❌ Steep learning curve
```

**Trello**:
```markdown
Pros:
✅ Simple and intuitive
✅ Free tier available
✅ Easy to use
✅ Good for small teams

Cons:
❌ Limited reporting
❌ Basic automation
❌ No advanced features
```

**Azure DevOps**:
```markdown
Pros:
✅ Integrated with Microsoft ecosystem
✅ Good reporting capabilities
✅ Free for small teams
✅ Built-in CI/CD

Cons:
❌ Microsoft-centric
❌ Complex for simple needs
❌ Limited customization
```

### Custom Kanban Implementation

**Simple Kanban API**:
```go
// Kanban board service
type KanbanService struct {
    board *Board
}

type Board struct {
    ID       string    `json:"id"`
    Name     string    `json:"name"`
    Columns  []Column  `json:"columns"`
    WorkItems []WorkItem `json:"work_items"`
}

type Column struct {
    ID      string `json:"id"`
    Name    string `json:"name"`
    WIPLimit int   `json:"wip_limit"`
    Order   int    `json:"order"`
}

// API endpoints
func (s *KanbanService) GetBoard(boardID string) (*Board, error) {
    // Return board with current state
}

func (s *KanbanService) MoveWorkItem(itemID, fromColumn, toColumn string) error {
    // Validate move is allowed
    // Check WIP limits
    // Update work item status
    // Log the move
}

func (s *KanbanService) AddWorkItem(item WorkItem) error {
    // Add new work item to backlog
    // Validate item data
    // Assign unique ID
}
```

---

## 🎯 When to Use Kanban vs Scrum

### Use Kanban When:

**Continuous Flow Needed**:
```markdown
✅ Support and maintenance work
✅ Bug fixes and hotfixes
✅ Research and experimentation
✅ Work with varying priorities
✅ Team prefers flexibility
```

**Examples**:
- Production support team
- Research and development
- Maintenance and bug fixes
- Teams with frequent interruptions
- Work with unclear requirements

### Use Scrum When:

**Time-Boxed Delivery**:
```markdown
✅ Feature development
✅ Project-based work
✅ Clear requirements
✅ Predictable team capacity
✅ Need for regular planning
```

**Examples**:
- New feature development
- Project-based work
- Teams with stable capacity
- Work with clear requirements
- Need for regular stakeholder feedback

### Hybrid Approach

**Scrumban**:
```markdown
Combine elements of both:
- Use Kanban board for visualization
- Have regular retrospectives
- Use time-boxed planning when needed
- Allow for continuous flow
- Adapt based on work type
```

---

## 📊 Kanban Implementation for Go Microservice LMS

### Service Development Board

**Board Structure**:
```markdown
| Backlog | Ready | Analysis | Development | Review | Testing | Deploy | Done |
|---------|-------|----------|-------------|--------|---------|--------|------|
| WIP: ∞  | WIP: 5| WIP: 2   | WIP: 3      | WIP: 2 | WIP: 2  | WIP: 1 | WIP: ∞|
```

**Work Item Examples**:

**Authentication Service**:
```markdown
┌─────────────────────────────────────┐
│ [STORY] User Registration           │
│                                     │
│ Service: Authentication             │
│ Priority: High                      │
│ Size: Medium                        │
│                                     │
│ Acceptance Criteria:                │
│ • Email validation                  │
│ • Password hashing                  │
│ • Database storage                  │
│ • Confirmation email                │
└─────────────────────────────────────┘
```

**Course Management Service**:
```markdown
┌─────────────────────────────────────┐
│ [STORY] Course Search               │
│                                     │
│ Service: Course Management          │
│ Priority: Medium                    │
│ Size: Large                         │
│                                     │
│ Acceptance Criteria:                │
│ • Search by title                   │
│ • Filter by category                │
│ • Pagination support                │
│ • Performance optimization          │
└─────────────────────────────────────┘
```

### Cross-Service Dependencies

**Dependency Management**:
```markdown
┌─────────────────────────────────────┐
│ [BLOCKER] API Gateway Integration   │
│                                     │
│ Blocking: Course Service            │
│ Reason: Need routing configuration  │
│ Owner: DevOps Team                  │
│                                     │
│ Action Required:                    │
│ • Configure route for /api/courses  │
│ • Set up load balancing             │
│ • Test routing                      │
└─────────────────────────────────────┘
```

### Metrics Dashboard

**Key Metrics to Track**:
```go
type KanbanMetrics struct {
    LeadTime      time.Duration `json:"lead_time"`
    CycleTime     time.Duration `json:"cycle_time"`
    Throughput    int           `json:"throughput"`
    WIP           int           `json:"work_in_progress"`
    FlowEfficiency float64      `json:"flow_efficiency"`
    BlockedItems  int           `json:"blocked_items"`
}

func (k *KanbanService) GenerateMetrics() *KanbanMetrics {
    return &KanbanMetrics{
        LeadTime:      k.calculateAverageLeadTime(),
        CycleTime:     k.calculateAverageCycleTime(),
        Throughput:    k.calculateThroughput(),
        WIP:           k.calculateCurrentWIP(),
        FlowEfficiency: k.calculateFlowEfficiency(),
        BlockedItems:  k.countBlockedItems(),
    }
}
```

---

## 🎯 Key Takeaways

1. **Visualize everything**: Make work visible through Kanban boards and clear workflow states.

2. **Limit work in progress**: Use WIP limits to prevent overloading and identify bottlenecks.

3. **Manage flow**: Focus on smooth flow of work rather than individual productivity.

4. **Measure and improve**: Use metrics to identify improvement opportunities and track progress.

5. **Experiment continuously**: Try different approaches and learn from the results.

6. **Adapt to context**: Choose Kanban, Scrum, or hybrid approach based on your specific needs.

7. **Focus on value**: Always prioritize work that delivers the most value to customers.

---

## 🚀 Next Steps

1. **Set up your Kanban board**: Create a board for your Go microservice project
2. **Define workflow**: Establish columns, WIP limits, and workflow rules
3. **Start tracking**: Begin measuring lead time, cycle time, and throughput
4. **Regular reviews**: Implement daily flow reviews and weekly analysis
5. **Continuous improvement**: Use metrics to identify and implement improvements

**Remember**: Kanban is about continuous improvement and flow optimization. Start simple, measure everything, and evolve your process based on what you learn!

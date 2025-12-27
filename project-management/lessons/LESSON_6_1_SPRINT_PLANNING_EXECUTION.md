# 🏃 Lesson 6.1: Sprint Planning and Execution

## 🎯 Learning Objectives

By the end of this lesson, you will be able to:
- Plan effective sprints for your Go microservice project
- Execute sprints using Scrum methodology
- Conduct sprint ceremonies effectively
- Track and improve sprint performance

## 📊 What is a Sprint?

A sprint is a time-boxed iteration (typically 1-4 weeks) during which a team works to complete a set amount of work. Sprints are the fundamental building block of Scrum and Agile development.

### Sprint Characteristics
- **Time-Boxed**: Fixed duration, usually 2 weeks
- **Goal-Oriented**: Each sprint has a clear goal
- **Potentially Shippable**: Delivers working software
- **Iterative**: Continuous improvement cycle
- **Collaborative**: Team works together toward goal

## 🎭 Scrum Roles

### 1. Product Owner
**Responsibilities for Your LMS Project**:
- Define product vision and roadmap
- Prioritize product backlog
- Make decisions about features
- Accept or reject work results
- Communicate with stakeholders

**Key Activities**:
- Create and maintain product backlog
- Write user stories with acceptance criteria
- Answer team questions about requirements
- Participate in sprint planning and review

### 2. Scrum Master
**Responsibilities for Your LMS Project**:
- Facilitate Scrum ceremonies
- Remove impediments for the team
- Coach team on Agile practices
- Protect team from interruptions
- Foster continuous improvement

**Key Activities**:
- Run daily standups and other ceremonies
- Help team resolve blockers
- Track and report sprint metrics
- Facilitate retrospectives
- Promote Scrum best practices

### 3. Development Team
**Responsibilities for Your LMS Project**:
- Estimate and commit to work
- Develop microservices and features
- Write tests and documentation
- Collaborate on technical decisions
- Self-organize work

**Key Activities**:
- Implement user stories
- Write unit and integration tests
- Review code from team members
- Deploy services to environments
- Participate in all ceremonies

## 📋 Sprint Planning

### 1. Sprint Planning Meeting
**Duration**: 2 hours for 2-week sprint
**Participants**: Entire Scrum team

**Agenda**:
```markdown
## Sprint Planning - Sprint [N]

### Part 1: What will we build? (1 hour)
1. Review sprint goal (15 min)
2. Review and refine product backlog (20 min)
3. Select user stories for sprint (25 min)

### Part 2: How will we build it? (1 hour)
1. Break down user stories into tasks (30 min)
2. Estimate tasks in hours (20 min)
3. Verify capacity and commitment (10 min)

### Outputs:
- Sprint goal
- Sprint backlog
- Task breakdown
- Team commitment
```

### 2. Sprint Planning for Your Go Microservice Project

#### Example: Sprint 3 Planning
```markdown
# Sprint 3 Planning - Go Microservice LMS

## Sprint Goal
Implement course management functionality and course search capabilities

## Team Capacity
- Developer 1 (Backend): 40 hours
- Developer 2 (Backend): 40 hours
- DevOps Engineer: 20 hours (50% allocation)
- QA Engineer: 30 hours
- **Total Capacity**: 130 hours

## Selected User Stories

### Story 1: Create Course (13 points)
**As an instructor, I want to create courses so that I can teach students**

**Acceptance Criteria**:
- [ ] Instructor can create course with title, description, category
- [ ] Course is saved to PostgreSQL database
- [ ] Course is associated with instructor user ID
- [ ] API returns 201 with created course data
- [ ] Duplicate course titles are allowed

**Tasks**:
- [ ] Design course database schema (4 hours)
- [ ] Implement course model (3 hours)
- [ ] Create course API endpoint (5 hours)
- [ ] Write unit tests (4 hours)
- [ ] Write integration tests (4 hours)
- [ ] Code review and documentation (2 hours)

**Total Estimate**: 22 hours
**Assigned To**: Developer 1

### Story 2: Search Courses (8 points)
**As a student, I want to search courses so that I can find topics I'm interested in**

**Acceptance Criteria**:
- [ ] Student can search by course title
- [ ] Search supports partial matching
- [ ] Results are paginated (10 per page)
- [ ] Search is case-insensitive
- [ ] Empty search returns all courses

**Tasks**:
- [ ] Implement search logic (6 hours)
- [ ] Add pagination support (4 hours)
- [ ] Create search API endpoint (4 hours)
- [ ] Optimize database queries (3 hours)
- [ ] Write tests (5 hours)
- [ ] Documentation (2 hours)

**Total Estimate**: 24 hours
**Assigned To**: Developer 2

### Story 3: List Instructor Courses (5 points)
**As an instructor, I want to view my courses so that I can manage them**

**Acceptance Criteria**:
- [ ] Instructor can view list of their courses
- [ ] Courses are sorted by creation date (newest first)
- [ ] List includes course title, description, creation date
- [ ] Only instructor's own courses are shown
- [ ] Results are paginated

**Tasks**:
- [ ] Implement course filtering by instructor (4 hours)
- [ ] Add sorting functionality (3 hours)
- [ ] Create list API endpoint (3 hours)
- [ ] Write tests (4 hours)
- [ ] Documentation (2 hours)

**Total Estimate**: 16 hours
**Assigned To**: Developer 1

### Story 4: Course Service Deployment (5 points)
**As a DevOps engineer, I want to deploy course service so that it's available**

**Acceptance Criteria**:
- [ ] Course service is containerized with Docker
- [ ] Service is deployed to Kubernetes cluster
- [ ] Health checks are configured
- [ ] Monitoring is set up
- [ ] Logging is configured

**Tasks**:
- [ ] Create Dockerfile (3 hours)
- [ ] Create Kubernetes manifests (4 hours)
- [ ] Configure health checks (2 hours)
- [ ] Set up monitoring (4 hours)
- [ ] Configure logging (3 hours)
- [ ] Deploy and test (4 hours)

**Total Estimate**: 20 hours
**Assigned To**: DevOps Engineer

### Story 5: Integration Testing (3 points)
**As a QA engineer, I want to test course management so that quality is assured**

**Acceptance Criteria**:
- [ ] All course APIs are tested end-to-end
- [ ] Test coverage is above 80%
- [ ] Performance tests are created
- [ ] Security tests are performed
- [ ] Test documentation is complete

**Tasks**:
- [ ] Create end-to-end tests (10 hours)
- [ ] Write performance tests (8 hours)
- [ ] Conduct security testing (6 hours)
- [ ] Document test results (4 hours)
- [ ] Report findings (2 hours)

**Total Estimate**: 30 hours
**Assigned To**: QA Engineer

## Sprint Summary
- **Total Story Points**: 34 points
- **Total Estimated Hours**: 112 hours
- **Team Capacity**: 130 hours
- **Buffer**: 18 hours (14%)
```

## 🏃 Sprint Execution

### 1. Daily Standup (Daily Scrum)
**Format**: 15-minute daily meeting

**Three Questions**:
1. What did I do yesterday?
2. What will I do today?
3. Are there any blockers?

**Example Daily Standup**:
```markdown
# Daily Standup - Day 3 of Sprint 3

## Developer 1
- **Yesterday**: Completed course database schema, started implementing course model
- **Today**: Finish course model, start course API endpoint
- **Blockers**: Need clarification on course category structure

## Developer 2
- **Yesterday**: Started search logic implementation
- **Today**: Complete search logic, add pagination support
- **Blockers**: None

## DevOps Engineer
- **Yesterday**: Created Dockerfile for course service
- **Today**: Create Kubernetes manifests
- **Blockers**: Waiting for course service to be code-complete

## QA Engineer
- **Yesterday**: Prepared test environment, reviewed test plans
- **Today**: Start creating end-to-end test scenarios
- **Blockers**: None

## Team Updates
- **Sprint Progress**: 25% complete, on track
- **Decisions**: Use predefined list for course categories
- **Action Items**: 
  - Product Owner to provide category list by EOD
  - Team to review API documentation tomorrow
```

### 2. Sprint Task Board
**Kanban Board Structure**:

```
┌─────────────┬──────────────┬──────────────┬─────────────┬──────────┐
│  Backlog    │   To Do      │ In Progress  │   Review    │   Done   │
├─────────────┼──────────────┼──────────────┼─────────────┼──────────┤
│             │ Design DB    │ Course Model │             │ DB Schema│
│ Pagination  │ schema       │ [Dev1]       │             │ [Dev1]   │
│ support     │              │              │             │          │
│             │ Search API   │ Search Logic │             │          │
│ Performance │ endpoint     │ [Dev2]       │             │          │
│ testing     │              │              │             │          │
│             │ K8s manifests│              │             │          │
│             │              │              │             │          │
└─────────────┴──────────────┴──────────────┴─────────────┴──────────┘
```

### 3. Sprint Burndown Chart
**Track daily progress**:

```
Story Points Remaining
30 |●
25 |  ●
20 |    ●
15 |      ●      Ideal Burndown Line
10 |        ●    Actual Progress
 5 |          ●
 0 |____________●
   Day 1  3  5  7  9  11  14
```

## 📊 Sprint Ceremonies

### 1. Sprint Review (End of Sprint)
**Duration**: 1 hour for 2-week sprint
**Participants**: Scrum team + stakeholders

**Agenda**:
```markdown
# Sprint Review - Sprint 3

## Demo (30 min)
1. **Course Creation Demo**
   - Show instructor creating a course
   - Demonstrate validation
   - Show course saved to database

2. **Course Search Demo**
   - Demonstrate search functionality
   - Show pagination
   - Test different search queries

3. **Course List Demo**
   - Show instructor's course list
   - Demonstrate sorting and filtering

4. **Deployment Demo**
   - Show Kubernetes deployment
   - Demonstrate health checks
   - Show monitoring dashboard

## Feedback Collection (15 min)
- What worked well?
- What could be improved?
- New requirements identified?

## Backlog Refinement (15 min)
- Review upcoming stories
- Adjust priorities
- Identify dependencies
```

### 2. Sprint Retrospective (End of Sprint)
**Duration**: 45 minutes for 2-week sprint
**Participants**: Scrum team only

**Agenda**:
```markdown
# Sprint Retrospective - Sprint 3

## What Went Well (15 min)
- Team collaboration was excellent
- Code quality improved with pair programming
- DevOps automation saved time
- Test coverage exceeded target

## What Could Be Improved (15 min)
- User story estimation needs improvement
- Too many unplanned interruptions
- Documentation could be better
- Need better monitoring alerts

## Action Items (15 min)
1. **Improve Estimation**
   - Owner: Scrum Master
   - Action: Run estimation workshop
   - Deadline: Before Sprint 4

2. **Reduce Interruptions**
   - Owner: Product Owner
   - Action: Establish "focus time" policy
   - Deadline: This week

3. **Better Documentation**
   - Owner: Tech Lead
   - Action: Create documentation templates
   - Deadline: Sprint 4

4. **Monitoring Alerts**
   - Owner: DevOps Engineer
   - Action: Configure critical alerts
   - Deadline: This week
```

## 📈 Sprint Metrics

### 1. Velocity Tracking
**Measure team's sustainable pace**:

```markdown
## Velocity Report

| Sprint | Committed | Completed | Velocity |
|--------|-----------|-----------|----------|
| 1      | 20        | 18        | 18       |
| 2      | 24        | 24        | 24       |
| 3      | 34        | 30        | 30       |
| Average|           |           | 24       |

**Trend**: Increasing velocity, team is improving
**Recommendation**: Commit to 30 points in Sprint 4
```

### 2. Sprint Completion Rate
**Track story completion**:

```markdown
## Completion Metrics - Sprint 3

- **Stories Committed**: 5
- **Stories Completed**: 4
- **Completion Rate**: 80%

**Incomplete Story**:
- Integration Testing (3 points)
- Reason: DevOps deployment delayed
- Action: Move to Sprint 4
```

### 3. Quality Metrics
**Track code quality**:

```markdown
## Quality Metrics - Sprint 3

- **Test Coverage**: 87% (Target: 80%)
- **Code Review**: 100% of PRs reviewed
- **Bugs Found**: 2 minor bugs
- **Performance**: All APIs < 150ms response time
- **Security**: 0 vulnerabilities detected
```

## 🎯 Key Takeaways

1. **Plan Carefully**: Invest time in sprint planning
2. **Commit Realistically**: Don't overcommit the team
3. **Track Progress**: Use daily standups and burndown charts
4. **Inspect and Adapt**: Use retrospectives for improvement
5. **Focus on Quality**: Maintain high code quality standards

## 🔍 Reflection Questions

1. How will you plan sprints for your Go microservice project?
2. What sprint ceremonies will be most valuable for your team?
3. How will you track and improve sprint velocity?
4. What metrics will you use to measure sprint success?
5. How will you ensure continuous improvement in sprint execution?

## 📚 Additional Resources

### Books
- "Scrum: The Art of Doing Twice the Work in Half the Time" by Jeff Sutherland
- "Sprint" by Jake Knapp
- "The Scrum Field Guide" by Mitch Lacey
- "Agile Estimating and Planning" by Mike Cohn

### Online Resources
- Scrum Guide (scrum.org)
- Sprint Planning Best Practices
- Daily Standup Techniques
- Retrospective Formats

### Tools
- Sprint Planning Tools (Jira, Azure DevOps)
- Burndown Chart Tools
- Retrospective Tools (FunRetro, Retrium)
- Task Boards (Trello, Asana)

---

**Next Lesson**: Work Breakdown Structure (WBS) - Learning how to decompose your project into manageable tasks.

**Exercise**: Plan and execute a complete sprint for your Go microservice project.

# 🏃 Exercise 6.1: Sprint Planning and Execution

## 🎯 Exercise Objectives

By completing this exercise, you will:
- Plan a complete sprint for your Go microservice project
- Execute sprint ceremonies effectively
- Track sprint progress using Agile metrics
- Conduct sprint review and retrospective

## 📋 Exercise Overview

In this exercise, you'll plan and execute a complete 2-week sprint for your Go microservice LMS project. You'll practice all Scrum ceremonies and learn to track sprint progress effectively.

## 🔍 Part 1: Sprint Planning

### Step 1: Prepare Product Backlog
Refine your product backlog before sprint planning:

```markdown
# Product Backlog - Ready for Sprint Planning

## Priority 1: Must Have This Sprint
### Story 1: User Authentication (13 points)
**As a user, I want to login to the system so that I can access my account**

**Acceptance Criteria**:
- [ ] User can login with email and password
- [ ] JWT token is generated on successful login
- [ ] Token expires after 24 hours
- [ ] Invalid credentials return appropriate error
- [ ] Login attempts are logged

**Technical Notes**:
- Use bcrypt for password verification
- JWT includes user ID and role
- Implement rate limiting (5 attempts per minute)

**Dependencies**: User registration must be complete

---

### Story 2: Create Course (8 points)
**As an instructor, I want to create a course so that I can teach students**

**Acceptance Criteria**:
- [ ] Instructor can create course with title, description
- [ ] Course is associated with instructor
- [ ] Course has category selection
- [ ] Course data is validated
- [ ] Course is saved to database

**Technical Notes**:
- Title: max 200 chars, required
- Description: max 2000 chars, required
- Category: from predefined list
- Instructor ID from JWT token

**Dependencies**: Authentication must be complete

---

## Priority 2: Should Have
### Story 3: List Courses (5 points)
**As a student, I want to browse courses so that I can find learning opportunities**

**Acceptance Criteria**:
- [ ] Student can view list of all courses
- [ ] Courses show title, description, instructor
- [ ] List is paginated (10 per page)
- [ ] Courses are sorted by creation date (newest first)

**Technical Notes**:
- Implement pagination with offset/limit
- Include instructor name in response
- Cache results for 5 minutes

**Dependencies**: Create course must be complete

---

## Priority 3: Could Have
### Story 4: Search Courses (5 points)
**As a student, I want to search courses so that I can find specific topics**

**Acceptance Criteria**:
- [ ] Student can search by course title
- [ ] Search supports partial matching
- [ ] Search is case-insensitive
- [ ] Results are paginated
- [ ] Empty search returns all courses

**Technical Notes**:
- Use PostgreSQL ILIKE for search
- Implement full-text search if time permits
- Index course title field

**Dependencies**: List courses must be complete
```

### Step 2: Conduct Sprint Planning Meeting
Complete the sprint planning template:

```markdown
# Sprint Planning - Sprint 4

## Meeting Information
- **Date**: [Today's Date]
- **Duration**: 2 hours
- **Participants**: Product Owner, Scrum Master, Development Team
- **Sprint Duration**: 2 weeks (10 working days)
- **Sprint Dates**: [Start Date] to [End Date]

## Part 1: What Will We Build?

### Sprint Goal
**"Implement course management functionality to enable instructors to create and students to browse courses"**

### Team Capacity
| Team Member | Role | Availability | Capacity (hours) |
|-------------|------|--------------|------------------|
| Developer 1 | Backend | 100% | 40 hours |
| Developer 2 | Backend | 100% | 40 hours |
| DevOps | Infrastructure | 50% | 20 hours |
| QA Engineer | Testing | 75% | 30 hours |
| **Total** | | | **130 hours** |

### Selected User Stories
| Story | Points | Priority | Est. Hours |
|-------|--------|----------|------------|
| User Authentication | 13 | Must Have | 40 hours |
| Create Course | 8 | Must Have | 24 hours |
| List Courses | 5 | Should Have | 16 hours |
| Search Courses | 5 | Could Have | 16 hours |
| **Total** | **31** | | **96 hours** |

**Capacity vs Commitment**: 130 hours available, 96 hours planned (74% utilization)
**Buffer**: 34 hours (26%) for unknowns and support

## Part 2: How Will We Build It?

### Task Breakdown

#### Story 1: User Authentication (40 hours)
**Assigned to**: Developer 1

| Task | Description | Hours | Day |
|------|-------------|-------|-----|
| 1.1 | Design login API endpoint | 2 | Day 1 |
| 1.2 | Implement password verification | 4 | Day 1-2 |
| 1.3 | Implement JWT generation | 4 | Day 2 |
| 1.4 | Create login handler | 6 | Day 2-3 |
| 1.5 | Add rate limiting | 4 | Day 3 |
| 1.6 | Write unit tests | 8 | Day 4 |
| 1.7 | Write integration tests | 6 | Day 4-5 |
| 1.8 | Code review and refactor | 4 | Day 5 |
| 1.9 | Documentation | 2 | Day 5 |
| **Total** | | **40** | |

#### Story 2: Create Course (24 hours)
**Assigned to**: Developer 2

| Task | Description | Hours | Day |
|------|-------------|-------|-----|
| 2.1 | Design course database schema | 3 | Day 1 |
| 2.2 | Implement course model | 3 | Day 1 |
| 2.3 | Create course API endpoint | 5 | Day 2 |
| 2.4 | Implement validation logic | 3 | Day 2 |
| 2.5 | Add category management | 2 | Day 3 |
| 2.6 | Write unit tests | 4 | Day 3-4 |
| 2.7 | Write integration tests | 2 | Day 4 |
| 2.8 | Code review and documentation | 2 | Day 4 |
| **Total** | | **24** | |

#### Story 3: List Courses (16 hours)
**Assigned to**: Developer 1 (Days 6-7)

| Task | Description | Hours | Day |
|------|-------------|-------|-----|
| 3.1 | Implement list API endpoint | 4 | Day 6 |
| 3.2 | Add pagination logic | 3 | Day 6 |
| 3.3 | Add sorting functionality | 2 | Day 6 |
| 3.4 | Implement caching | 2 | Day 7 |
| 3.5 | Write tests | 3 | Day 7 |
| 3.6 | Documentation | 2 | Day 7 |
| **Total** | | **16** | |

#### Story 4: Search Courses (16 hours)
**Assigned to**: Developer 2 (Days 5-6)

| Task | Description | Hours | Day |
|------|-------------|-------|-----|
| 4.1 | Implement search logic | 5 | Day 5 |
| 4.2 | Add database indexing | 2 | Day 5 |
| 4.3 | Create search API endpoint | 3 | Day 6 |
| 4.4 | Write tests | 4 | Day 6 |
| 4.5 | Documentation | 2 | Day 6 |
| **Total** | | **16** | |

#### Infrastructure and QA Tasks
**DevOps Engineer** (20 hours):
- Deploy auth service to staging (4 hours)
- Deploy course service to staging (4 hours)
- Configure monitoring alerts (4 hours)
- Set up load balancer (4 hours)
- Support deployment issues (4 hours)

**QA Engineer** (30 hours):
- Create test plan (4 hours)
- Set up test environment (4 hours)
- Execute end-to-end tests (8 hours)
- Performance testing (6 hours)
- Security testing (4 hours)
- Bug reporting and verification (4 hours)

### Definition of Done
- [ ] Code is written and follows style guide
- [ ] Unit tests written and passing (>80% coverage)
- [ ] Integration tests written and passing
- [ ] Code reviewed and approved
- [ ] Documentation updated
- [ ] Deployed to staging environment
- [ ] QA testing completed
- [ ] Acceptance criteria met
- [ ] Product Owner approval obtained

### Sprint Risks
| Risk | Impact | Mitigation |
|------|--------|------------|
| JWT implementation complexity | High | Allocate extra time, use proven library |
| Database performance issues | Medium | Early testing, query optimization |
| Integration delays | Medium | Daily integration checks |
| Team member absence | Low | Cross-training, pair programming |

### Sprint Commitment
**Team commits to**: Delivering 31 story points with high quality
**Scrum Master commits to**: Removing blockers and facilitating ceremonies
**Product Owner commits to**: Being available for questions and decisions
```

## 🏃 Part 2: Sprint Execution

### Step 1: Daily Standups
Create daily standup notes for each day of the sprint:

```markdown
# Daily Standup Notes - Sprint 4

## Day 1 - Monday
**Date**: [Date]
**Time**: 9:00 AM
**Duration**: 15 minutes

### Developer 1
- **Yesterday**: Sprint planning, environment setup
- **Today**: Design login API, start password verification
- **Blockers**: None

### Developer 2
- **Yesterday**: Sprint planning, reviewed course requirements
- **Today**: Design course schema, implement course model
- **Blockers**: Need clarification on category structure

### DevOps Engineer
- **Yesterday**: Sprint planning
- **Today**: Review deployment requirements, prepare staging
- **Blockers**: None

### QA Engineer
- **Yesterday**: Sprint planning
- **Today**: Create test plan, set up test environment
- **Blockers**: None

### Team Updates
- **Sprint Progress**: Day 1 of 10, on track
- **Decisions**: 
  - Use predefined category list (Product Owner to provide)
  - JWT expiry set to 24 hours
- **Action Items**:
  - Product Owner: Provide category list by EOD
  - All: Review API documentation tomorrow

---

## Day 2 - Tuesday
**Date**: [Date]
**Time**: 9:00 AM

### Developer 1
- **Yesterday**: Completed login API design, 50% password verification
- **Today**: Finish password verification, start JWT generation
- **Blockers**: None

### Developer 2
- **Yesterday**: Completed course schema and model
- **Today**: Start course API endpoint implementation
- **Blockers**: None (category list received)

### DevOps Engineer
- **Yesterday**: Prepared staging environment
- **Today**: Configure monitoring for auth service
- **Blockers**: None

### QA Engineer
- **Yesterday**: Completed test plan, test environment 80% ready
- **Today**: Finish test environment, start test case writing
- **Blockers**: Waiting for staging environment URL

### Team Updates
- **Sprint Progress**: Day 2 of 10, ahead of schedule
- **Decisions**: Monitoring will use Prometheus + Grafana
- **Action Items**:
  - DevOps: Provide staging URLs by noon
  - Team: Code review session at 3 PM

---

## Day 5 - Friday (Week 1)
**Date**: [Date]
**Time**: 9:00 AM

### Developer 1
- **Yesterday**: Completed authentication story, deployed to staging
- **Today**: Start list courses implementation
- **Blockers**: None

### Developer 2
- **Yesterday**: Completed create course story, writing tests
- **Today**: Finish testing, start search implementation
- **Blockers**: None

### DevOps Engineer
- **Yesterday**: Deployed services, configured monitoring
- **Today**: Review performance metrics, optimize if needed
- **Blockers**: None

### QA Engineer
- **Yesterday**: Started end-to-end testing
- **Today**: Continue E2E tests, start performance testing
- **Blockers**: Found 1 minor bug in course creation (logged)

### Team Updates
- **Sprint Progress**: Day 5 of 10, on track (60% complete)
- **Sprint Burndown**: 12 points remaining
- **Issues**: 1 minor bug found, fix scheduled for today
- **Action Items**:
  - Developer 2: Fix bug #234 (course category validation)
  - Team: Weekly demo for stakeholders at 4 PM
```

### Step 2: Track Sprint Progress
Create a sprint burndown chart:

```markdown
# Sprint Burndown Chart - Sprint 4

## Story Points Remaining

| Day | Date | Planned | Actual | Notes |
|-----|------|---------|--------|-------|
| 0 | Mon Week 1 | 31 | 31 | Sprint started |
| 1 | Tue Week 1 | 28 | 29 | Slower start |
| 2 | Wed Week 1 | 25 | 26 | Catching up |
| 3 | Thu Week 1 | 22 | 22 | On track |
| 4 | Fri Week 1 | 19 | 19 | On track |
| 5 | Mon Week 2 | 16 | 15 | Ahead |
| 6 | Tue Week 2 | 13 | 11 | Ahead |
| 7 | Wed Week 2 | 10 | 8 | Ahead |
| 8 | Thu Week 2 | 7 | 5 | Ahead |
| 9 | Fri Week 2 | 0 | 0 | Complete! |

## Visual Representation
```
Story Points
31 |●
28 |  ○●
25 |    ○●
22 |      ○○●
19 |        ○○●
16 |          ○●○
13 |            ○●○
10 |              ○●○
 7 |                ○●○
 0 |__________________●○
   0  1  2  3  4  5  6  7  8  9
                Days
   
● = Actual    ○ = Planned
```

Status: ✅ Sprint completed successfully!
```

### Step 3: Track Task Completion
Update task board daily:

```markdown
# Sprint Task Board - Day 5

## To Do
- [ ] Performance testing (QA)
- [ ] Security testing (QA)
- [ ] Load balancer configuration (DevOps)

## In Progress
- [ ] Search courses implementation (Dev 2)
- [ ] List courses implementation (Dev 1)
- [ ] E2E testing (QA)

## In Review
- [ ] Create course story (Dev 2)
- [ ] Authentication story (Dev 1)

## Done
- [x] Login API design
- [x] Password verification
- [x] JWT generation
- [x] Rate limiting
- [x] Auth unit tests
- [x] Auth integration tests
- [x] Course schema design
- [x] Course model
- [x] Course API endpoint
- [x] Course validation
- [x] Staging deployment (auth)
- [x] Monitoring setup
- [x] Test plan creation
- [x] Test environment setup
```

## 📊 Part 3: Sprint Review

### Step 1: Prepare Sprint Review
Create sprint review agenda and demo script:

```markdown
# Sprint Review - Sprint 4

## Meeting Information
- **Date**: [Last Day of Sprint]
- **Time**: 2:00 PM
- **Duration**: 1 hour
- **Participants**: Scrum team + Stakeholders

## Agenda

### 1. Sprint Overview (5 min)
**Scrum Master presents:**
- Sprint goal recap
- Committed vs delivered
- Key metrics

### 2. Demo (30 min)

#### Demo 1: User Authentication (10 min)
**Presented by**: Developer 1

**Demo Script**:
1. Show user login form
2. Demonstrate successful login
   - Enter valid credentials
   - Show JWT token in response
   - Show token in subsequent requests
3. Demonstrate failed login
   - Enter invalid password
   - Show error message
4. Demonstrate rate limiting
   - Make 6 login attempts quickly
   - Show rate limit error
5. Show monitoring dashboard
   - Login attempts graph
   - Response time metrics
   - Success/failure rates

**Talking Points**:
- JWT tokens expire after 24 hours
- Rate limiting prevents brute force attacks
- All logins are logged for security

#### Demo 2: Course Management (10 min)
**Presented by**: Developer 2

**Demo Script**:
1. Show create course form
2. Demonstrate course creation
   - Enter course title and description
   - Select category
   - Show instructor assignment
   - Show created course data
3. Demonstrate validation
   - Try empty title (show error)
   - Try overly long description (show error)
   - Show successful validation
4. Show course in database
   - Query database to show stored course
   - Show relationships (instructor, category)

**Talking Points**:
- Instructors can only create courses
- All data is validated before saving
- Categories help students find courses

#### Demo 3: Course Browsing (10 min)
**Presented by**: Developer 1

**Demo Script**:
1. Show course list page
2. Demonstrate course browsing
   - Show paginated list
   - Navigate pages
   - Show sorting by date
3. Demonstrate course search
   - Search for "programming"
   - Show partial matching
   - Try case variations
4. Show performance
   - Demonstrate fast response times
   - Show caching in action

**Talking Points**:
- Students can easily find courses
- Pagination handles large course lists
- Search is fast and flexible

### 3. Stakeholder Feedback (15 min)

**Questions to Ask**:
- Does the authentication meet security requirements?
- Is course creation intuitive for instructors?
- Is course browsing effective for students?
- What features would you like to see next?

**Feedback Collection Form**:
```
Sprint 4 Feedback

Feature: User Authentication
- Meets requirements: ☐ Yes ☐ No ☐ Partially
- Usability: ☐ Excellent ☐ Good ☐ Needs Work
- Comments: _________________________________

Feature: Course Management
- Meets requirements: ☐ Yes ☐ No ☐ Partially
- Usability: ☐ Excellent ☐ Good ☐ Needs Work
- Comments: _________________________________

Feature: Course Browsing
- Meets requirements: ☐ Yes ☐ No ☐ Partially
- Usability: ☐ Excellent ☐ Good ☐ Needs Work
- Comments: _________________________________

Additional Features Requested:
_________________________________________
```

### 4. Backlog Refinement (10 min)

**Review Next Sprint Priorities**:
- Enrollment functionality
- Progress tracking
- Email notifications
- Course categories management

**Update Product Backlog**:
- Add new stories from feedback
- Reprioritize based on stakeholder input
- Identify dependencies

### Sprint Review Results

**Completed Stories**: 4/4 (100%)
- ✅ User Authentication (13 points)
- ✅ Create Course (8 points)
- ✅ List Courses (5 points)
- ✅ Search Courses (5 points)

**Total Velocity**: 31 story points

**Stakeholder Feedback Summary**:
- **Positive**:
  - Authentication is secure and works well
  - Course creation is intuitive
  - Search functionality is fast and accurate
  
- **Areas for Improvement**:
  - Add course image upload
  - Include course preview
  - Add course difficulty level
  
- **New Requirements**:
  - Course draft mode (save without publishing)
  - Bulk course upload for instructors
  - Advanced search filters

**Action Items**:
- [ ] Create stories for course images (Product Owner)
- [ ] Add course difficulty to backlog (Product Owner)
- [ ] Investigate bulk upload options (Tech Lead)
```

## 🔄 Part 4: Sprint Retrospective

### Step 1: Conduct Retrospective
Use the Start-Stop-Continue format:

```markdown
# Sprint Retrospective - Sprint 4

## Meeting Information
- **Date**: [Last Day of Sprint]
- **Time**: 4:00 PM
- **Duration**: 45 minutes
- **Participants**: Scrum Team Only
- **Facilitator**: Scrum Master

## Format: Start-Stop-Continue

### Start (What should we start doing?)
1. **Pair programming for complex features**
   - Who suggested: Developer 1
   - Rationale: Faster problem solving, knowledge sharing
   - Action: Schedule pairing sessions for next sprint
   - Owner: Scrum Master

2. **Automated deployment to staging**
   - Who suggested: DevOps
   - Rationale: Manual deployment takes too long
   - Action: Set up GitHub Actions for auto-deploy
   - Owner: DevOps Engineer

3. **Weekly tech talks**
   - Who suggested: Developer 2
   - Rationale: Share knowledge, learn new techniques
   - Action: Schedule 30-min tech talks every Friday
   - Owner: Tech Lead

### Stop (What should we stop doing?)
1. **Working late to meet deadlines**
   - Who suggested: Developer 2
   - Rationale: Leads to burnout, affects code quality
   - Action: Better sprint planning, realistic estimates
   - Owner: Scrum Master

2. **Skipping code reviews due to time pressure**
   - Who suggested: Tech Lead
   - Rationale: Quality issues slip through
   - Action: Make code review mandatory before deploy
   - Owner: Tech Lead

3. **Interrupting developers during focus time**
   - Who suggested: Developer 1
   - Rationale: Breaks concentration, reduces productivity
   - Action: Establish "quiet hours" 9-11 AM
   - Owner: Scrum Master

### Continue (What should we keep doing?)
1. **Daily standups**
   - Why: Good communication, early blocker identification
   - Keep doing: Yes, at same time

2. **Test-driven development**
   - Why: Fewer bugs, better code quality
   - Keep doing: Yes, enforce 80% coverage

3. **Weekly stakeholder demos**
   - Why: Early feedback, better alignment
   - Keep doing: Yes, continue Friday demos

4. **Documentation as we code**
   - Why: Always up-to-date, easier for new team members
   - Keep doing: Yes, part of Definition of Done

## Team Metrics Review

### Velocity
- **Sprint 4**: 31 points
- **Sprint 3**: 30 points
- **Sprint 2**: 24 points
- **Trend**: Improving ✅

### Quality
- **Test Coverage**: 87% (Target: 80%) ✅
- **Bugs Found**: 1 minor (Excellent) ✅
- **Code Review**: 100% reviewed ✅
- **Performance**: All APIs < 200ms ✅

### Happiness Index
- **Team Satisfaction**: 8.5/10
- **Work-Life Balance**: 7/10 (needs improvement)
- **Collaboration**: 9/10 (excellent)

## Action Items for Next Sprint

### Immediate Actions
1. **Set up automated deployment**
   - Owner: DevOps Engineer
   - Deadline: Before Sprint 5 start
   - Priority: High

2. **Establish quiet hours policy**
   - Owner: Scrum Master
   - Deadline: This week
   - Priority: High

3. **Schedule tech talk series**
   - Owner: Tech Lead
   - Deadline: Sprint 5 Day 1
   - Priority: Medium

### Process Improvements
1. **Improve estimation accuracy**
   - Review historical data
   - Use planning poker
   - Include buffer time

2. **Better sprint planning**
   - More detailed task breakdown
   - Consider team capacity realistically
   - Account for meetings and interruptions

3. **Enhance code quality**
   - Mandatory code reviews
   - Automated linting in CI
   - Security scanning

## Team Feedback

### Developer 1
"Great sprint! Team collaboration was excellent. Let's continue pair programming for complex features."

### Developer 2
"Happy with velocity but need better work-life balance. Let's improve sprint planning to avoid overtime."

### DevOps Engineer
"Deployment process needs automation. Will work on CI/CD pipeline for next sprint."

### QA Engineer
"Testing went well. Earlier involvement in planning would help create better test cases."

### Scrum Master Summary
"Productive sprint with good velocity and quality. Focus next sprint: automation, work-life balance, and process improvements."

## Sprint Score: 9/10
**Rationale**: Excellent delivery and quality, room for improvement in work-life balance and automation.
```

## 📋 Part 5: Deliverables Checklist

### Required Deliverables
- [ ] Sprint planning document
- [ ] Task breakdown and estimates
- [ ] Daily standup notes
- [ ] Sprint burndown chart
- [ ] Sprint review presentation
- [ ] Demo script
- [ ] Sprint retrospective notes
- [ ] Action items for next sprint

### Optional Deliverables
- [ ] Sprint report for stakeholders
- [ ] Velocity trend analysis
- [ ] Quality metrics dashboard
- [ ] Team happiness survey results

## 🎯 Success Criteria

You've successfully completed this exercise when you have:
- [ ] Planned a complete sprint with clear goals
- [ ] Conducted daily standups effectively
- [ ] Tracked sprint progress with burndown chart
- [ ] Delivered all committed stories
- [ ] Conducted successful sprint review with stakeholders
- [ ] Completed productive retrospective with action items
- [ ] Identified improvements for next sprint

## 🔍 Reflection Questions

After completing this exercise, reflect on:
1. How effective was your sprint planning process?
2. What helped the team stay on track during the sprint?
3. How did daily standups contribute to sprint success?
4. What stakeholder feedback was most valuable?
5. What process improvements will have the biggest impact?

## 📚 Next Steps

1. **Implement retrospective actions** before next sprint
2. **Plan Sprint 5** using lessons learned
3. **Continue improving** sprint processes
4. **Track metrics** to measure improvement
5. **Continue to next exercise** on risk management

## 🛠️ Tools and Resources

### Recommended Tools
- **Sprint Planning**: Jira, Azure DevOps
- **Task Tracking**: Trello, Asana
- **Burndown Charts**: Jira, Monday.com
- **Retrospectives**: FunRetro, Retrium

### Templates
- Sprint Planning Template
- Daily Standup Template
- Sprint Review Template
- Retrospective Template

---

**Remember**: Effective sprint execution requires discipline, communication, and continuous improvement. Use each sprint as a learning opportunity.

**Next Exercise**: Create a comprehensive risk register and develop risk mitigation strategies.

# Lesson 7.1: Testing Automation

## Learning Objectives

By the end of this lesson, you will understand:

- Testing pyramid
- Unit, integration, and E2E testing
- Test automation in CI/CD
- How to implement testing for the Expense Tracker application
- Test coverage goals
- Testing best practices

## Testing Pyramid

### Structure

```
        /\
       /  \  E2E Tests (Few, Slow)
      /____\
     /      \  Integration Tests (Some, Medium)
    /________\
   /          \  Unit Tests (Many, Fast)
  /____________\
```

### Why This Structure?

- **Unit Tests**: Fast, many, test individual functions
- **Integration Tests**: Medium speed, test component interactions
- **E2E Tests**: Slow, few, test full user flows

## Unit Testing

### What are Unit Tests?

**Unit tests** test individual functions or components in isolation.

### Expense Tracker: Unit Tests

**Backend (Jest)**:
```javascript
// tests/expense.test.js
describe('Expense Service', () => {
  test('should calculate total expenses', () => {
    const expenses = [100, 200, 300];
    const total = calculateTotal(expenses);
    expect(total).toBe(600);
  });
});
```

**Frontend (React Testing Library)**:
```javascript
// tests/ExpenseList.test.tsx
import { render, screen } from '@testing-library/react';
import ExpenseList from './ExpenseList';

test('renders expense list', () => {
  render(<ExpenseList expenses={mockExpenses} />);
  expect(screen.getByText('Expense 1')).toBeInTheDocument();
});
```

## Integration Testing

### What are Integration Tests?

**Integration tests** test how components work together.

### Expense Tracker: Integration Tests

```javascript
// tests/api/receipts.test.js
describe('Receipt API', () => {
  test('should process receipt and save expense', async () => {
    const receipt = await uploadReceipt(imageFile);
    expect(receipt.status).toBe('processed');
    
    const expense = await getExpense(receipt.expenseId);
    expect(expense.amount).toBe(100);
  });
});
```

## E2E Testing

### What are E2E Tests?

**E2E tests** test complete user flows.

### Expense Tracker: E2E Tests (Playwright)

```javascript
// tests/e2e/receipt-upload.spec.js
test('user can upload receipt and view expense', async ({ page }) => {
  await page.goto('/login');
  await page.fill('#email', 'user@example.com');
  await page.fill('#password', 'password');
  await page.click('button[type="submit"]');
  
  await page.goto('/receipts/upload');
  await page.setInputFiles('#file-input', 'receipt.jpg');
  await page.click('button:has-text("Upload")');
  
  await expect(page.locator('.expense-amount')).toBeVisible();
});
```

## Test Automation in CI/CD

### Add Tests to Pipeline

```yaml
- name: Run tests
  run: npm test

- name: Check coverage
  run: npm test -- --coverage
```

### Coverage Goals

**Expense Tracker Targets**:
- Unit tests: >80% coverage
- Integration tests: Critical paths
- E2E tests: Main user flows

## Key Takeaways

1. **Testing pyramid**: Many unit, some integration, few E2E
2. **Automate tests** in CI/CD
3. **Aim for >80%** unit test coverage
4. **Test critical paths** with E2E
5. **Fast feedback** from automated tests

---

**Next Lesson**: [Lesson 7.2: Deployment Strategies](LESSON_7_2_DEPLOYMENT_STRATEGIES.md)


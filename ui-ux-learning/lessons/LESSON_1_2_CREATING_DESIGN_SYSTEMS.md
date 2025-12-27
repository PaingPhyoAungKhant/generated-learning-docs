# Lesson 1.2: Creating Design Systems

## Learning Objectives

By the end of this lesson, you will understand:

- Step-by-step process for creating a design system
- How to audit existing designs
- How to define design tokens
- How to build a component library
- How to establish patterns and guidelines
- How to document your design system
- How to maintain and evolve a design system

## Introduction

Creating a design system is like building a house—you need a solid foundation (design tokens) before you can build the structure (components). In this lesson, we'll walk through creating a complete design system for the Expense Tracker app, step by step.

## Step 1: Audit Existing Designs

### Why Audit First?

**Before creating a design system**, you need to understand:
- What already exists
- What inconsistencies exist
- What patterns are repeated
- What needs to be standardized

### Audit Process

#### 1. Collect All Designs

**Expense Tracker Audit**:
- Gather all screens, mockups, and prototypes
- Include both mobile and web designs (if applicable)
- Collect design files from all designers
- Review existing style guides or brand guidelines

**What to Look For**:
- All buttons used across the app
- All input field styles
- All card designs
- All color variations
- All typography styles
- All spacing patterns

#### 2. Identify Patterns

**Expense Tracker Patterns Found**:

**Buttons**:
- Primary button: Blue (#3B82F6), white text, 48dp height
- Secondary button: Gray, blue text, 48dp height
- Text button: Transparent, blue text, 48dp height
- **Inconsistency**: Some buttons have 16dp padding, others have 20dp

**Input Fields**:
- Text input: White background, 56dp height, 8dp border radius
- Date picker: Same as text input
- Dropdown: Same as text input
- **Inconsistency**: Some inputs have 12dp padding, others have 16dp

**Cards**:
- Expense card: White background, 12dp radius, 16dp padding
- Analytics card: Same style
- Settings card: Same style
- **Consistency**: Cards are mostly consistent ✓

#### 3. Document Findings

**Create an Audit Report**:

```
Expense Tracker Design Audit
============================

BUTTONS:
- Found: 4 button styles
- Inconsistencies: Padding (16dp vs 20dp), Border radius (8dp vs 12dp)
- Most common: Primary button (used 50+ times)
- Recommendation: Standardize to 16dp padding, 8dp radius

INPUTS:
- Found: 3 input styles
- Inconsistencies: Padding (12dp vs 16dp)
- Most common: Text input (used 30+ times)
- Recommendation: Standardize to 16dp padding

CARDS:
- Found: 3 card styles
- Inconsistencies: None (already consistent)
- Recommendation: Keep current style, document it

COLORS:
- Found: 15+ color variations
- Inconsistencies: Similar blues used (#3B82F6, #3B83F7, #3B81F5)
- Recommendation: Standardize to single primary color
```

### Audit Checklist

- [ ] Collected all design files
- [ ] Identified all component types
- [ ] Found inconsistencies
- [ ] Documented patterns
- [ ] Prioritized what to standardize
- [ ] Got team input

## Step 2: Define Design Tokens

### What Are Design Tokens?

**Design tokens** are the smallest pieces of design information. They're like variables in code—define once, use everywhere.

### Token Categories

#### 1. Color Tokens

**Process**:
1. Identify all colors used
2. Group similar colors
3. Name them semantically
4. Create a color palette

**Expense Tracker Color Tokens**:

```javascript
// Primary Colors
color.primary: {
  base: "#3B82F6",
  dark: "#2563EB",    // Pressed states
  light: "#60A5FA",   // Hover states
  lighter: "#DBEAFE", // Backgrounds
  darkest: "#1E40AF"  // Text on light backgrounds
}

// Semantic Colors
color.semantic: {
  success: "#10B981",
  error: "#EF4444",
  warning: "#F59E0B",
  info: "#3B82F6"
}

// Neutral Colors
color.neutral: {
  background: "#FFFFFF",
  surface: "#F9FAFB",
  border: "#E5E7EB",
  divider: "#E5E7EB"
}

// Text Colors
color.text: {
  primary: "#111827",    // Main text
  secondary: "#6B7280",  // Secondary text
  tertiary: "#9CA3AF",   // Disabled text
  inverse: "#FFFFFF"      // Text on dark backgrounds
}

// Category Colors (for expense categories)
color.category: {
  meals: "#F87171",
  travel: "#60A5FA",
  supplies: "#34D399",
  transport: "#A78BFA",
  entertainment: "#FBBF24",
  utilities: "#38BDF8",
  shopping: "#FB7185",
  healthcare: "#4ADE80",
  education: "#818CF8",
  other: "#94A3B8"
}
```

**Why Semantic Naming?**
- `color.primary` instead of `color.blue` → Can change color without breaking meaning
- `color.text.primary` instead of `color.gray900` → Clear purpose

#### 2. Typography Tokens

**Process**:
1. Choose font families
2. Define font sizes
3. Define font weights
4. Define line heights
5. Create type scale

**Expense Tracker Typography Tokens**:

```javascript
// Font Families
typography.fontFamily: {
  primary: "Roboto",
  myanmar: "Pyidaungsu" // or "Noto Sans Myanmar"
}

// Font Sizes (sp = scalable pixels for Android)
typography.fontSize: {
  h1: "32sp",      // Screen titles
  h2: "24sp",      // Section titles
  h3: "20sp",      // Card titles
  bodyLarge: "16sp", // Large body text
  body: "14sp",    // Default body text
  bodySmall: "12sp", // Small body text
  caption: "10sp"  // Labels, hints
}

// Font Weights
typography.fontWeight: {
  bold: 700,    // Headings
  medium: 500,  // Buttons, emphasis
  regular: 400, // Body text
  light: 300   // Secondary text
}

// Line Heights
typography.lineHeight: {
  tight: 1.2,    // Headings
  normal: 1.5,   // Body text
  relaxed: 1.75  // Large text blocks
}

// Type Scale (combinations)
typography.styles: {
  h1: {
    fontFamily: "Roboto",
    fontSize: "32sp",
    fontWeight: 700,
    lineHeight: 1.2
  },
  h2: {
    fontFamily: "Roboto",
    fontSize: "24sp",
    fontWeight: 700,
    lineHeight: 1.2
  },
  body: {
    fontFamily: "Roboto",
    fontSize: "14sp",
    fontWeight: 400,
    lineHeight: 1.5
  }
}
```

#### 3. Spacing Tokens

**Process**:
1. Choose base unit (recommended: 4 or 8)
2. Create spacing scale
3. Use multiples of base unit

**Expense Tracker Spacing Tokens** (Base Unit: 4dp):

```javascript
spacing: {
  xs: "4dp",   // Tight spacing (between icon and text)
  s: "8dp",    // Small spacing (between form fields)
  m: "16dp",   // Medium spacing (default, card padding)
  l: "24dp",   // Large spacing (between sections)
  xl: "32dp",  // Extra large spacing (between major sections)
  xxl: "48dp"  // Section spacing (top/bottom of screens)
}
```

**Why 4dp Base Unit?**
- Works well on all screen densities
- Creates visual rhythm
- Easy to calculate (4, 8, 12, 16, 20, 24...)
- Material Design standard

#### 4. Shadow & Elevation Tokens

**Expense Tracker Elevation Tokens**:

```javascript
elevation: {
  0: {
    shadow: "none"
  },
  1: {
    shadow: "0px 1px 2px rgba(0, 0, 0, 0.05)"
  },
  2: {
    shadow: "0px 1px 3px rgba(0, 0, 0, 0.1), 0px 1px 2px rgba(0, 0, 0, 0.06)"
  },
  4: {
    shadow: "0px 4px 6px rgba(0, 0, 0, 0.1), 0px 2px 4px rgba(0, 0, 0, 0.06)"
  },
  8: {
    shadow: "0px 10px 15px rgba(0, 0, 0, 0.1), 0px 4px 6px rgba(0, 0, 0, 0.05)"
  }
}
```

#### 5. Border Radius Tokens

**Expense Tracker Border Radius Tokens**:

```javascript
borderRadius: {
  none: "0dp",
  small: "4dp",   // Small elements
  medium: "8dp",  // Buttons, inputs
  large: "12dp",  // Cards
  xl: "16dp"      // Large cards, modals
}
```

#### 6. Breakpoint Tokens (for responsive design)

**Expense Tracker Breakpoint Tokens**:

```javascript
breakpoint: {
  mobile: "320dp",    // Small phones
  mobileLarge: "480dp", // Large phones
  tablet: "720dp",    // Tablets
  desktop: "1024dp"   // Desktop (for web version)
}
```

### Token Organization

**File Structure**:

```
design-tokens/
├── colors.json
├── typography.json
├── spacing.json
├── shadows.json
├── borderRadius.json
└── breakpoints.json
```

## Step 3: Create Component Library

### Component Creation Process

#### 1. Start with Atoms (Basic Components)

**Primary Button Component**:

**Specifications**:
```
Primary Button:
- Background: color.primary.base (#3B82F6)
- Text Color: color.text.inverse (#FFFFFF)
- Font: typography.styles.body (14sp, medium weight)
- Padding: spacing.m (16dp) horizontal, 12dp vertical
- Height: 48dp (minimum touch target)
- Border Radius: borderRadius.medium (8dp)
- Elevation: elevation.2
```

**States**:
- **Default**: Blue background, white text
- **Hover**: Slightly darker blue (color.primary.dark)
- **Pressed**: Even darker blue, elevation increases
- **Disabled**: Gray background, gray text, no elevation

**Expense Tracker Button Variants**:

```
Button.Primary:
┌─────────────────────┐
│   Save Expense       │
└─────────────────────┘
Background: #3B82F6
Text: White
Elevation: 2dp

Button.Secondary:
┌─────────────────────┐
│   Cancel             │
└─────────────────────┘
Background: Transparent
Border: 1dp #E5E7EB
Text: #3B82F6
Elevation: 0dp

Button.Text:
┌─────────────────────┐
│   Skip               │
└─────────────────────┘
Background: Transparent
Text: #3B82F6
Elevation: 0dp
```

#### 2. Build Molecules (Simple Groups)

**Form Field Molecule**:

**Components**:
- Label (Atom)
- Input (Atom)
- Helper Text (Atom, optional)
- Error Message (Atom, optional)

**Expense Tracker Form Field**:

```
Form Field Structure:
┌─────────────────────────────┐
│ Amount *                    │ ← Label (caption, text.primary)
│ ┌─────────────────────────┐ │
│ │ 5,000 MMK               │ │ ← Input (body, 56dp height)
│ └─────────────────────────┘ │
│ Enter expense amount         │ ← Helper Text (caption, text.secondary)
│ ❌ This field is required    │ ← Error (caption, semantic.error)
└─────────────────────────────┘

Spacing:
- Label to Input: spacing.xs (4dp)
- Input to Helper: spacing.xs (4dp)
- Helper to Error: spacing.xs (4dp)
```

#### 3. Create Organisms (Complex Components)

**Expense Card Organism**:

**Components**:
- Amount (Atom - Text)
- Receipt Icon (Atom - Icon)
- Merchant Name (Atom - Text)
- Category Chip (Molecule)
- Date (Atom - Text)
- Action Buttons (Molecules)

**Expense Tracker Expense Card**:

```
Expense Card:
┌─────────────────────────────────┐
│ 5,000 MMK              [📷]     │
│                                  │
│ Coffee Shop                      │
│                                  │
│ [🍔 Meals & Dining]              │
│                                  │
│ Jan 15, 2024                     │
│                                  │
│ [Edit] [Delete]                  │
└─────────────────────────────────┘

Properties:
- Background: color.neutral.surface (#F9FAFB)
- Padding: spacing.m (16dp)
- Border Radius: borderRadius.large (12dp)
- Elevation: elevation.2
- Spacing between elements: spacing.s (8dp)
```

### Component Documentation Template

**For Each Component, Document**:

1. **What it is**: Brief description
2. **When to use**: Use cases
3. **When not to use**: Anti-patterns
4. **Visual examples**: All variants and states
5. **Specifications**: Colors, spacing, typography
6. **Code examples**: Implementation reference
7. **Accessibility**: ARIA labels, keyboard navigation

**Example: Primary Button Documentation**:

```markdown
# Primary Button

## What it is
The primary button is used for the main action on a screen.

## When to use
- Primary action on a screen (e.g., "Save", "Submit", "Continue")
- Confirming important actions
- Moving to the next step in a flow

## When not to use
- Secondary actions (use Secondary Button)
- Destructive actions (use Error Button)
- Navigation (use Text Button or Link)

## Variants
- Default: Blue background, white text
- Disabled: Gray background, gray text
- Loading: Shows spinner, disabled state

## Specifications
- Height: 48dp
- Padding: 16dp horizontal, 12dp vertical
- Border Radius: 8dp
- Font: 14sp, Medium weight
- Elevation: 2dp

## Code Example
```kotlin
Button(
    onClick = { },
    colors = ButtonDefaults.buttonColors(
        backgroundColor = Color(0xFF3B82F6)
    ),
    modifier = Modifier
        .height(48.dp)
        .padding(horizontal = 16.dp, vertical = 12.dp)
) {
    Text("Save Expense", color = Color.White)
}
```

## Accessibility
- Minimum touch target: 48x48dp ✓
- Color contrast: 4.5:1 ✓
- Screen reader: "Save Expense button"
```

## Step 4: Establish Patterns

### Layout Patterns

**Expense Tracker Layout Patterns**:

#### 1. Dashboard Layout

```
┌─────────────────────────────┐
│ App Bar (Header)           │ ← Fixed
├─────────────────────────────┤
│                             │
│ Main Content                │ ← Scrollable
│ (Cards, Lists, Stats)       │
│                             │
│                             │
├─────────────────────────────┤
│ Bottom Navigation           │ ← Fixed
└─────────────────────────────┘
```

**Guidelines**:
- App bar: 56dp height, fixed at top
- Bottom nav: 56dp height, fixed at bottom
- Content area: Fills remaining space, scrollable

#### 2. Form Layout

```
┌─────────────────────────────┐
│ ← Back    Title      [Save] │ ← App Bar
├─────────────────────────────┤
│                             │
│ Form Fields                 │ ← Scrollable
│ (Stacked vertically)        │
│                             │
│                             │
├─────────────────────────────┤
│ [Primary Action Button]     │ ← Fixed at bottom
└─────────────────────────────┘
```

**Guidelines**:
- Fields stacked with spacing.m (16dp) between
- Primary action button fixed at bottom
- Form scrollable if content exceeds screen

### Interaction Patterns

**Expense Tracker Interaction Patterns**:

#### 1. Receipt Upload Flow

```
Step 1: Camera Screen
  ↓ (Capture)
Step 2: Preview Screen
  ↓ (Confirm)
Step 3: Processing Screen
  ↓ (AI Processing)
Step 4: Review Screen
  ↓ (Edit if needed)
Step 5: Save Screen
  ↓ (Success)
Step 6: Home Screen
```

**Guidelines**:
- Clear progress indicator at each step
- Cancel option available at all steps
- Back button returns to previous step
- Success feedback after completion

#### 2. Swipe Actions

**Expense List Swipe Patterns**:
- **Swipe Left**: Delete (red background)
- **Swipe Right**: Edit (blue background)
- **Long Press**: Multi-select mode

**Guidelines**:
- Swipe reveals action button
- Color-coded actions (red = destructive)
- Confirmation for destructive actions
- Smooth animation (300ms)

## Step 5: Write Documentation

### Documentation Structure

```
design-system/
├── README.md (Overview)
├── tokens/
│   ├── colors.md
│   ├── typography.md
│   └── spacing.md
├── components/
│   ├── buttons.md
│   ├── inputs.md
│   └── cards.md
└── patterns/
    ├── layouts.md
    └── interactions.md
```

### Documentation Best Practices

1. **Clear Examples**: Show, don't just tell
2. **Use Cases**: When to use, when not to use
3. **Code Examples**: Implementation reference
4. **Accessibility Notes**: ARIA, keyboard navigation
5. **Version History**: Track changes
6. **Visual Examples**: Screenshots, mockups

## Step 6: Maintain and Evolve

### Maintenance Process

#### 1. Regular Reviews

**Schedule**: Monthly or quarterly reviews

**What to Review**:
- New components needed?
- Existing components need updates?
- Tokens need adjustment?
- Documentation up to date?

#### 2. Version Control

**Versioning Strategy**:
- Major version: Breaking changes (v2.0.0)
- Minor version: New components (v1.1.0)
- Patch version: Bug fixes (v1.0.1)

**Expense Tracker Example**:
- v1.0.0: Initial design system
- v1.1.0: Added dark mode tokens
- v1.2.0: Added new card variants
- v2.0.0: Complete redesign (breaking changes)

#### 3. Team Feedback

**Collect Feedback**:
- Designer pain points
- Developer challenges
- User feedback on UI consistency
- Performance issues

**Act on Feedback**:
- Prioritize improvements
- Update components
- Document changes
- Communicate updates

### Evolution Guidelines

**When to Add New Components**:
- Component used 3+ times → Add to system
- Pattern repeated → Document as pattern
- New feature needs → Create new component

**When to Update Components**:
- Bug fixes
- Accessibility improvements
- Performance optimizations
- Design refinements

**When to Remove Components**:
- No longer used
- Replaced by better component
- Deprecated (mark as deprecated first)

## Expense Tracker Design System: Complete Example

### Design Tokens Summary

```javascript
// Complete Token Set
{
  colors: { /* All color tokens */ },
  typography: { /* All typography tokens */ },
  spacing: { /* All spacing tokens */ },
  elevation: { /* All elevation tokens */ },
  borderRadius: { /* All border radius tokens */ },
  breakpoints: { /* All breakpoint tokens */ }
}
```

### Component Library Summary

**Atoms** (15 components):
- Buttons (4 variants)
- Inputs (5 types)
- Icons
- Labels
- Text

**Molecules** (10 components):
- Form Fields
- Search Bars
- Button Groups
- Category Chips

**Organisms** (8 components):
- Expense Cards
- Analytics Cards
- Navigation Bars
- Forms

### Pattern Library Summary

**Layout Patterns** (5):
- Dashboard
- Form
- List
- Detail
- Settings

**Interaction Patterns** (8):
- Receipt Upload Flow
- Swipe Actions
- Pull to Refresh
- Empty States
- Loading States
- Error Handling
- Success Feedback
- Navigation

## Key Takeaways

1. **Audit first**: Understand what exists before creating
2. **Start with tokens**: Foundation before components
3. **Build incrementally**: Start with most-used components
4. **Document everything**: Undocumented systems are useless
5. **Maintain regularly**: Design systems are living documents
6. **Get team buy-in**: Collaboration is key

## Common Pitfalls

1. **Skipping audit**: Leads to incomplete systems
2. **Too many tokens**: Start simple, add as needed
3. **Poor naming**: Use semantic names, not visual
4. **No documentation**: Components without docs aren't reusable
5. **Not maintaining**: Systems become outdated quickly

## Next Steps

In the next lesson, we'll learn about **Logo Design and Brand Identity**, including how to create a logo for the Expense Tracker and establish a complete brand identity.

## Exercises

### Exercise 1: Create Color Tokens

For a project of your choice:
1. Identify 5-10 colors used
2. Group them into categories (primary, semantic, neutral)
3. Name them semantically
4. Create a color token file

### Exercise 2: Build a Button Component

Create a primary button component:
1. Define specifications (colors, spacing, typography)
2. Create all states (default, hover, pressed, disabled)
3. Write documentation
4. Create visual examples

### Exercise 3: Document a Pattern

Pick a common pattern (e.g., form, list, dashboard):
1. Break it down into components
2. Document layout guidelines
3. Create visual examples
4. Write usage guidelines

## Further Reading

- **Design Systems Handbook**: [designbetter.co/design-systems-handbook](https://www.designbetter.co/design-systems-handbook)
- **Building Design Systems**: [smashingmagazine.com/design-systems-book](https://www.smashingmagazine.com/design-systems-book)
- **Material Design System**: [material.io/design](https://material.io/design)

---

**Previous Lesson**: [Lesson 1.1: Design Systems Fundamentals](./LESSON_1_1_DESIGN_SYSTEMS_FUNDAMENTALS.md)  
**Next Lesson**: [Lesson 2.1: Logo Design and Brand Identity](./LESSON_2_1_LOGO_BRAND_IDENTITY.md)


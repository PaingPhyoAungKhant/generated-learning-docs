# Lesson 4.1: Figma Implementation

## Learning Objectives

By the end of this lesson, you will understand:

- How to set up a design system in Figma
- Creating and organizing design tokens
- Building component libraries
- Using Figma features (variants, auto-layout, components)
- Maintaining and versioning design systems
- Collaborating with teams in Figma
- Best practices for Figma design systems

## Introduction

Figma is a powerful design tool that makes it easy to create and maintain design systems. In this lesson, we'll learn how to implement the Expense Tracker design system in Figma, step by step.

## Setting Up Figma for Design Systems

### Creating the Design System File

**Step 1: Create New File**
- Open Figma
- Create new file: "Expense Tracker Design System"
- This will be your single source of truth

**Step 2: Organize Pages**

**Recommended Page Structure**:
```
Pages:
├── 🎨 Design Tokens
│   ├── Colors
│   ├── Typography
│   ├── Spacing
│   └── Effects
├── 🧩 Components
│   ├── Atoms
│   ├── Molecules
│   └── Organisms
├── 📐 Patterns
│   ├── Layouts
│   └── Interactions
└── 📖 Documentation
    ├── Getting Started
    └── Usage Guidelines
```

**Expense Tracker File Structure**:
- **Design Tokens**: All tokens (colors, typography, spacing)
- **Components**: Component library
- **Patterns**: Layout patterns, flows
- **Documentation**: How to use the system

### File Settings

**Settings to Configure**:
- **Grid**: Enable grid (8px or 4px)
- **Snap to Grid**: Enable for consistency
- **Rulers**: Enable for measurements
- **Layout Grids**: Set up for responsive design

## Creating Design Tokens in Figma

### Color Tokens (Variables)

**Figma Variables** (formerly Styles):
- Create reusable color tokens
- Update once, changes everywhere
- Support for light/dark modes

**Step 1: Create Color Variables**

**Expense Tracker Color Variables**:

1. **Primary Colors**:
   - `color/primary/base`: #3B82F6
   - `color/primary/dark`: #2563EB
   - `color/primary/light`: #60A5FA

2. **Semantic Colors**:
   - `color/semantic/success`: #10B981
   - `color/semantic/error`: #EF4444
   - `color/semantic/warning`: #F59E0B

3. **Neutral Colors**:
   - `color/neutral/background`: #FFFFFF
   - `color/neutral/surface`: #F9FAFB
   - `color/neutral/text/primary`: #111827
   - `color/neutral/text/secondary`: #6B7280

**How to Create**:
1. Open Variables panel (right sidebar)
2. Click "+" to create variable
3. Set name (e.g., `color/primary/base`)
4. Set value (#3B82F6)
5. Set mode (if using light/dark)

**Step 2: Apply to Elements**

**Using Color Variables**:
- Select element
- Choose fill/stroke
- Select variable from dropdown
- Element now uses token

**Benefits**:
- Change token value → All elements update
- Consistent colors everywhere
- Easy to maintain

### Typography Tokens (Text Styles)

**Text Styles in Figma**:
- Create reusable text styles
- Consistent typography
- Easy to update

**Step 1: Create Text Styles**

**Expense Tracker Text Styles**:

1. **Headings**:
   - `text/h1`: Roboto, 32sp, Bold, Line Height 1.2
   - `text/h2`: Roboto, 24sp, Bold, Line Height 1.2
   - `text/h3`: Roboto, 20sp, Bold, Line Height 1.2

2. **Body**:
   - `text/body/large`: Roboto, 16sp, Regular, Line Height 1.5
   - `text/body`: Roboto, 14sp, Regular, Line Height 1.5
   - `text/body/small`: Roboto, 12sp, Regular, Line Height 1.5

3. **Labels**:
   - `text/caption`: Roboto, 10sp, Regular, Line Height 1.4

**How to Create**:
1. Create text element
2. Set font, size, weight, line height
3. Click "Text" in right sidebar
4. Click "+" next to styles
5. Name style (e.g., `text/h1`)
6. Style is saved

**Step 2: Apply Text Styles**

**Using Text Styles**:
- Select text element
- Choose style from dropdown
- Text updates to style
- Consistent typography

### Spacing Tokens

**Spacing in Figma**:
- Use consistent spacing values
- Document spacing scale
- Use auto-layout for spacing

**Expense Tracker Spacing Scale**:
- XS: 4dp
- S: 8dp
- M: 16dp
- L: 24dp
- XL: 32dp
- XXL: 48dp

**How to Apply**:
- Use auto-layout padding
- Set consistent gaps
- Document in spacing page

### Effect Tokens (Shadows)

**Effect Styles in Figma**:
- Create reusable shadows
- Consistent elevation
- Easy to update

**Expense Tracker Effect Styles**:

1. **Elevation 0**: No shadow
2. **Elevation 1**: Light shadow (dividers)
3. **Elevation 2**: Medium shadow (cards, buttons)
4. **Elevation 4**: Strong shadow (raised buttons)
5. **Elevation 8**: Very strong shadow (modals)

**How to Create**:
1. Select element with shadow
2. Open Effects panel
3. Set shadow values
4. Click "+" next to effects
5. Name effect (e.g., `elevation/2`)
6. Effect is saved

## Building Component Libraries

### Creating Components

**What are Components?**
Reusable design elements that can be instantiated.

**Step 1: Create Base Component**

**Expense Tracker Button Component**:

1. **Create Button**:
   - Rectangle: 120dp width, 48dp height
   - Fill: `color/primary/base`
   - Border Radius: 8dp
   - Text: "Button", `text/body`, white
   - Effect: `elevation/2`

2. **Make Component**:
   - Select button
   - Right-click → "Create Component" (or Cmd/Ctrl + Alt + K)
   - Component is created (purple frame)

3. **Name Component**:
   - Name: `Button/Primary`
   - Description: "Primary action button"

**Step 2: Create Variants**

**Component Variants**:
- Different states of same component
- All in one component
- Easy to switch

**Expense Tracker Button Variants**:

**Create Variants**:
1. Select component
2. Click "Variants" in right sidebar
3. Add property: "State"
4. Values: Default, Hover, Pressed, Disabled
5. Duplicate component for each state
6. Modify each state:
   - Default: Blue, elevation 2
   - Hover: Darker blue, elevation 4
   - Pressed: Darker blue, elevation 1
   - Disabled: Gray, no elevation

**Result**:
- One component with 4 variants
- Switch variants easily
- Consistent button states

### Component Properties

**Component Properties**:
- Make components flexible
- Change text, icons, states
- Instance swapping

**Expense Tracker Button Properties**:

**Text Property**:
1. Select text in component
2. Click "Create Property" in right sidebar
3. Type: Text
4. Name: "Label"
5. Default: "Button"

**Icon Property**:
1. Add icon to component
2. Create property: "Icon"
3. Type: Instance Swap
4. Link to icon component

**State Property**:
1. Already created (from variants)
2. Can switch states

**Using Properties**:
- Select instance
- Change properties in right sidebar
- Component updates instantly

### Auto-Layout

**What is Auto-Layout?**
Automatic spacing and sizing for components.

**Benefits**:
- Responsive components
- Consistent spacing
- Easy to maintain

**Expense Tracker Button with Auto-Layout**:

**Step 1: Enable Auto-Layout**:
1. Select button frame
2. Click "Auto Layout" in right sidebar
3. Direction: Horizontal
4. Padding: 16dp (horizontal), 12dp (vertical)
5. Gap: 8dp (if icon + text)

**Step 2: Configure**:
- **Padding**: Space inside component
- **Gap**: Space between children
- **Alignment**: How children align
- **Constraints**: How component resizes

**Benefits**:
- Button resizes with text
- Consistent padding
- Easy to add/remove elements

### Organizing Components

**Component Organization**:

**Expense Tracker Component Structure**:
```
Components:
├── Atoms
│   ├── Button
│   │   ├── Primary
│   │   ├── Secondary
│   │   └── Text
│   ├── Input
│   │   ├── Text
│   │   ├── Number
│   │   └── Date
│   └── Icon
├── Molecules
│   ├── Form Field
│   ├── Search Bar
│   └── Category Chip
└── Organisms
    ├── Expense Card
    ├── Analytics Card
    └── Navigation Bar
```

**Naming Convention**:
- Category/Component/Variant
- Example: `Atoms/Button/Primary`
- Easy to find and organize

## Advanced Figma Features

### Component Variants (Advanced)

**Multiple Properties**:
- Combine multiple properties
- Create comprehensive variants

**Expense Tracker Button Variants**:

**Properties**:
- State: Default, Hover, Pressed, Disabled
- Size: Small, Medium, Large
- Icon: None, Left, Right

**Result**:
- 4 states × 3 sizes × 3 icon positions = 36 variants
- All in one component
- Easy to use

### Instance Swapping

**What is Instance Swapping?**
Replace component instance with different variant.

**Expense Tracker Example**:
- Button instance: Primary, Default
- Swap to: Primary, Hover
- Or swap to: Secondary, Default

**How to Use**:
1. Select instance
2. Right sidebar → Instance section
3. Click component name
4. Choose different variant
5. Instance updates

### Constraints

**What are Constraints?**
How elements resize when frame resizes.

**Constraint Types**:
- **Left/Right/Top/Bottom**: Pin to edge
- **Left & Right**: Stretch horizontally
- **Top & Bottom**: Stretch vertically
- **Center**: Stay centered
- **Scale**: Scale with frame

**Expense Tracker Constraints**:
- Button in card: Pin to bottom, center horizontally
- Icon in button: Pin to left
- Text in button: Stretch horizontally

### Prototyping

**Figma Prototyping**:
- Create interactive prototypes
- Test user flows
- Share with stakeholders

**Expense Tracker Prototype**:

**Receipt Scanning Flow**:
1. Home Screen → Tap "Scan Receipt" → Camera Screen
2. Camera Screen → Tap Capture → Preview Screen
3. Preview Screen → Tap "Use Photo" → Processing Screen
4. Processing Screen → Review Screen
5. Review Screen → Tap "Save" → Success Screen

**How to Create**:
1. Select frame
2. Click "Prototype" tab
3. Click element (button, card)
4. Drag connection to target frame
5. Set interaction (on click, navigate to)
6. Set animation (slide, fade)

## Maintaining Design Systems

### Version Control

**Figma Version History**:
- Track changes over time
- Revert to previous versions
- See what changed

**How to Use**:
1. File → Version History
2. See all versions
3. Restore previous version if needed
4. Add version notes

**Best Practice**:
- Add version notes for major changes
- "v1.0.0: Initial design system"
- "v1.1.0: Added dark mode tokens"
- "v1.2.0: New button variants"

### Change Management

**Process for Changes**:
1. **Propose**: Suggest change
2. **Review**: Team reviews
3. **Approve**: Get approval
4. **Implement**: Make change
5. **Document**: Update documentation
6. **Notify**: Tell team about change

**Expense Tracker Change Process**:
- Designer proposes: "Change primary color to darker blue"
- Team reviews: "Does this affect brand?"
- Approved: "Yes, update token"
- Implement: Change `color/primary/base` variable
- Document: Update color documentation
- Notify: Announce in team channel

### Team Collaboration

**Figma Collaboration Features**:
- Real-time collaboration
- Comments
- Sharing
- Permissions

**Expense Tracker Collaboration**:
- **Designers**: Edit access (can modify system)
- **Developers**: View access (can inspect, comment)
- **Stakeholders**: View access (can review, comment)

**Comments**:
- Add comments to designs
- Tag team members
- Resolve when addressed
- Keep conversation in context

## Best Practices

### 1. Naming Conventions

**Consistent Naming**:
- Use clear, descriptive names
- Follow hierarchy: Category/Component/Variant
- Use consistent terminology

**Expense Tracker Naming**:
- ✅ `Atoms/Button/Primary`
- ✅ `Molecules/FormField/Default`
- ❌ `button1`
- ❌ `My Button`

### 2. Documentation

**Document Everything**:
- Component usage
- When to use/not use
- Examples
- Code references

**Expense Tracker Documentation**:
- Component page with examples
- Usage guidelines
- Do's and don'ts
- Code snippets

### 3. Organization

**Keep Organized**:
- Clear page structure
- Logical grouping
- Easy to find components
- Regular cleanup

**Expense Tracker Organization**:
- Design Tokens page: All tokens
- Components page: All components
- Patterns page: Layout patterns
- Documentation page: Guidelines

### 4. Consistency

**Maintain Consistency**:
- Use tokens everywhere
- Use components (don't recreate)
- Follow spacing scale
- Consistent naming

**Expense Tracker Consistency**:
- All buttons use Button component
- All colors use color variables
- All text uses text styles
- All spacing follows scale

## Expense Tracker: Complete Figma Setup

### File Structure

```
Expense Tracker Design System
├── 🎨 Design Tokens
│   ├── Colors (Variables)
│   ├── Typography (Text Styles)
│   ├── Spacing (Documentation)
│   └── Effects (Effect Styles)
├── 🧩 Components
│   ├── Atoms
│   │   ├── Button (Primary, Secondary, Text)
│   │   ├── Input (Text, Number, Date)
│   │   └── Icon (All icons)
│   ├── Molecules
│   │   ├── FormField
│   │   ├── SearchBar
│   │   └── CategoryChip
│   └── Organisms
│       ├── ExpenseCard
│       ├── AnalyticsCard
│       └── NavigationBar
├── 📐 Patterns
│   ├── Layouts (Dashboard, Form, List)
│   └── Flows (Receipt Scanning, etc.)
└── 📖 Documentation
    ├── Getting Started
    ├── Usage Guidelines
    └── Component Specs
```

### Component Library Summary

**Atoms** (15 components):
- Buttons: 3 variants × 4 states = 12
- Inputs: 3 types
- Icons: 20+ icons

**Molecules** (10 components):
- Form Fields
- Search Bars
- Chips

**Organisms** (8 components):
- Cards
- Navigation
- Forms

## Key Takeaways

1. **Organize well**: Clear structure makes system usable
2. **Use tokens**: Variables, styles, effects for consistency
3. **Build components**: Reusable, maintainable
4. **Document everything**: Undocumented systems are useless
5. **Maintain regularly**: Design systems are living documents
6. **Collaborate**: Get team input, share knowledge

## Common Pitfalls

1. **Poor organization**: Hard to find components
2. **Not using tokens**: Inconsistent values
3. **Over-complicating**: Too many variants
4. **No documentation**: Team doesn't know how to use
5. **Not maintaining**: System becomes outdated

## Next Steps

You've now learned the complete UI/UX design workflow! Practice by:
1. Creating your own design system in Figma
2. Building component libraries
3. Documenting your system
4. Getting feedback from team

## Exercises

### Exercise 1: Create Color Tokens

In Figma:
1. Create 5 color variables
2. Apply to elements
3. Change one color
4. See all elements update

### Exercise 2: Build Button Component

Create a button component:
1. Design button (base)
2. Create component
3. Add variants (states)
4. Add properties (text, icon)
5. Test in prototype

### Exercise 3: Organize Component Library

Organize components:
1. Create page structure
2. Group related components
3. Name consistently
4. Add documentation
5. Share with team

## Further Reading

- **Figma Learn**: [figma.com/learn](https://www.figma.com/learn)
- **Figma Design Systems**: [figma.com/design-systems](https://www.figma.com/design-systems)
- **Figma Community**: [figma.com/community](https://www.figma.com/community)

---

**Previous Lesson**: [Lesson 3.3: Mobile vs Website Design](./LESSON_3_3_MOBILE_VS_WEBSITE.md)  
**Congratulations!** You've completed the UI/UX Design Systems and Process course!


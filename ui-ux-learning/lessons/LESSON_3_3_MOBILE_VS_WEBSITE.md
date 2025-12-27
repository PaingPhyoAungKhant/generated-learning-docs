# Lesson 3.3: Mobile vs Website Design

## Learning Objectives

By the end of this lesson, you will understand:

- Key differences between mobile and web design
- When to prioritize mobile vs web
- How to adapt designs for different platforms
- Platform-specific considerations
- Design decisions for multi-platform products
- How the same feature differs across platforms

## Introduction

Mobile apps and websites serve the same purpose but have fundamentally different constraints and opportunities. Understanding these differences is crucial for creating effective designs. In this lesson, we'll compare mobile and web design using the Expense Tracker as our example.

## Screen Real Estate

### Mobile: Limited Space

**Constraints**:
- Small screens (typically 320-480dp width)
- Vertical orientation primary
- One thing at a time
- Scrolling is primary navigation

**Expense Tracker Mobile**:
```
┌─────────────────────┐
│ Total: 150,000 MMK  │ ← One main element
│                     │
│ [Scan Receipt]      │ ← Primary action
│                     │
│ Recent Expenses     │ ← Secondary content
│ (scrollable)        │
└─────────────────────┘
```

**Design Approach**:
- Single column layout
- Stacked elements
- Focus on one task
- Progressive disclosure

### Web: More Space

**Opportunities**:
- Larger screens (typically 1024px+ width)
- Horizontal and vertical space
- Multiple columns
- More information visible

**Expense Tracker Web**:
```
┌─────────────────────────────────────────┐
│ Total: 150,000 MMK  │  Quick Stats     │
│                     │  ┌─────┬─────┐   │
│ [Add Expense]       │  │ 23  │ 5   │   │
│ [Upload Receipt]    │  │Exp. │Cat. │   │
│                     │  └─────┴─────┘   │
│ Recent Expenses     │  Analytics        │
│ ┌─────────────────┐ │  [Chart]         │
│ │ Expense Card    │ │                  │
│ └─────────────────┘ │                  │
└─────────────────────────────────────────┘
```

**Design Approach**:
- Multi-column layouts
- Side-by-side content
- More information density
- Better use of horizontal space

## Interaction Methods

### Mobile: Touch Interactions

**Primary Input**: Fingers (thumbs)

**Characteristics**:
- Larger touch targets needed (44dp minimum)
- Gestures (swipe, pinch, long press)
- Haptic feedback
- One-handed operation

**Expense Tracker Mobile Interactions**:
- **Tap**: Primary interaction (buttons, cards)
- **Swipe**: Delete expense (swipe left)
- **Long Press**: Multi-select mode
- **Pull to Refresh**: Refresh expense list
- **Pinch**: Zoom receipt image

**Design Considerations**:
- Touch targets: 44dp minimum
- Thumb zone optimization
- Gesture support
- Haptic feedback

### Web: Mouse, Keyboard, Touch

**Primary Input**: Mouse, keyboard (touch secondary)

**Characteristics**:
- Precise pointing (mouse)
- Keyboard navigation
- Hover states
- Right-click context menus

**Expense Tracker Web Interactions**:
- **Click**: Primary interaction
- **Hover**: Show tooltips, highlight
- **Keyboard**: Tab navigation, shortcuts
- **Right-click**: Context menu
- **Scroll**: Mouse wheel, trackpad

**Design Considerations**:
- Smaller click targets (but still accessible)
- Hover states for feedback
- Keyboard navigation
- Context menus

## Navigation Patterns

### Mobile: Bottom Navigation, Drawers

**Common Patterns**:
- Bottom navigation (primary)
- Hamburger menu (secondary)
- Tab navigation
- Floating action button

**Expense Tracker Mobile Navigation**:
```
┌─────────────────────┐
│   Main Content      │
│                     │
├─────────────────────┤
│ [Home] [Expenses]   │ ← Bottom Nav
│ [Analytics] [More]  │
└─────────────────────┘
```

**Why Bottom Navigation?**
- Thumb zone (easy to reach)
- Always visible
- Clear primary actions

### Web: Header Navigation, Sidebars

**Common Patterns**:
- Header navigation (horizontal)
- Sidebar navigation (vertical)
- Breadcrumbs
- Footer navigation

**Expense Tracker Web Navigation**:
```
┌─────────────────────────────────────────┐
│ [Logo]  Features  Pricing  About  [Login]│ ← Header Nav
└─────────────────────────────────────────┘

Dashboard:
┌──────┬─────────────────────────────┐
│ Side │  Main Content                │
│ Nav  │                              │
│      │                              │
└──────┴─────────────────────────────┘
```

**Why Header/Sidebar?**
- More space available
- Traditional web pattern
- Can show more options
- Better for complex navigation

## Content Density

### Mobile: Simplified, Focused

**Approach**: Less is more

**Expense Tracker Mobile**:
- **Home Screen**: Total spending, primary action, recent expenses
- **Expense List**: Amount, merchant, category, date
- **Details**: Full information on separate screen

**Why Simplified?**
- Small screen space
- Attention span
- One task at a time
- Faster scanning

### Web: More Information

**Approach**: More content visible

**Expense Tracker Web**:
- **Dashboard**: Total, stats, recent expenses, analytics (all visible)
- **Expense List**: More columns (amount, merchant, category, date, actions)
- **Details**: Side panel or modal (don't leave page)

**Why More Information?**
- More screen space
- Users expect more
- Better for analysis
- Multi-tasking

## Performance Considerations

### Mobile: Data, Battery, Network

**Constraints**:
- Limited data plans
- Battery life
- Network reliability
- Device performance

**Expense Tracker Mobile Optimization**:
- **Image Compression**: Smaller images for mobile
- **Lazy Loading**: Load as user scrolls
- **Offline Support**: Queue actions offline
- **Battery Efficient**: Minimize background processing

### Web: Bandwidth, Caching

**Considerations**:
- Faster connections (typically)
- Better caching
- More resources available
- CDN support

**Expense Tracker Web Optimization**:
- **Larger Images**: Better quality (faster connection)
- **CDN**: Fast asset delivery
- **Caching**: Browser caching
- **Code Splitting**: Load only what's needed

## Platform-Specific Patterns

### Mobile: Platform Guidelines

**Android (Material Design)**:
- Material surfaces (elevation)
- Bottom navigation
- Floating action button
- Material colors

**iOS (Human Interface Guidelines)**:
- Top navigation bar
- Tab bar (bottom)
- System colors
- Native feel

**Expense Tracker**: Android-first, follows Material Design

### Web: Browser Considerations

**Cross-Browser Compatibility**:
- Different browsers (Chrome, Firefox, Safari, Edge)
- Different rendering engines
- Feature support varies

**Expense Tracker Web**:
- Test in major browsers
- Progressive enhancement
- Fallbacks for unsupported features

## Expense Tracker: Platform Comparison

### Feature: Receipt Scanning

**Mobile App**:
```
Flow:
1. Tap "Scan Receipt" FAB
2. Camera opens (full screen)
3. Capture photo
4. Processing (progress bar)
5. Review screen (full screen)
6. Save

Design:
- Full-screen flows
- Large touch targets
- Clear progress feedback
- Optimized for one-handed use
```

**Web Dashboard**:
```
Flow:
1. Click "Upload Receipt" button
2. File picker opens
3. Select image
4. Processing (progress indicator)
5. Review in modal/side panel
6. Save

Design:
- Modal/overlay (doesn't leave page)
- File upload (not camera)
- Can work in background
- Multi-tasking friendly
```

### Feature: Expense List

**Mobile App**:
```
Layout:
┌─────────────────────┐
│ Expenses            │
│                     │
│ ┌─────────────────┐ │
│ │ 5,000 MMK       │ │ ← Card (simple)
│ │ Coffee Shop     │ │
│ │ Meals • Jan 15  │ │
│ └─────────────────┘ │
│                     │
│ (Scrollable)         │
└─────────────────────┘

Features:
- Swipe to delete
- Tap to view details
- Pull to refresh
- Simple, focused
```

**Web Dashboard**:
```
Layout:
┌─────────────────────────────────────────┐
│ Expenses  [Filter] [Sort] [Search]      │
├─────────────────────────────────────────┤
│ Amount  │ Merchant │ Category │ Date   │ ← Table
│─────────┼──────────┼──────────┼────────│
│ 5,000   │ Coffee   │ Meals    │ Jan 15  │
│ 10,000  │ Taxi     │ Transport│ Jan 14  │
│ 25,000  │ Office   │ Supplies │ Jan 13  │
└─────────────────────────────────────────┘

Features:
- Table view (more data)
- Sortable columns
- Filters
- Bulk actions
- Export options
```

### Feature: Analytics

**Mobile App**:
```
Layout:
┌─────────────────────┐
│ Analytics           │
│                     │
│ Total: 150,000 MMK │ ← Large number
│                     │
│ [Pie Chart]         │ ← Simple chart
│                     │
│ Top Categories      │ ← List
│ 1. Meals - 50,000   │
│ 2. Travel - 40,000  │
└─────────────────────┘

Design:
- Simplified charts
- Large, readable numbers
- Scrollable content
- Touch-friendly
```

**Web Dashboard**:
```
Layout:
┌─────────────────────────────────────────┐
│ Analytics                               │
├─────────────────────────────────────────┤
│ Total: 150,000 MMK  │  Quick Stats     │
│                     │  ┌─────┬─────┐   │
│ [Pie Chart]         │  │ 23  │ 5   │   │
│                     │  │Exp. │Cat. │   │
│ [Line Chart]        │  └─────┴─────┘   │
│                     │                  │
│ [Bar Chart]         │  Top Categories  │
│                     │  1. Meals        │
│                     │  2. Travel       │
└─────────────────────────────────────────┘

Design:
- Multiple charts
- More detailed data
- Interactive charts
- Export options
```

## When to Prioritize Mobile vs Web

### Prioritize Mobile When:

- **Primary use case is on-the-go**: Expense tracking happens when receiving receipts
- **Target audience is mobile-first**: Myanmar market, mobile-heavy usage
- **Core feature requires device features**: Camera for receipt scanning
- **Simpler is better**: Focused, task-oriented

**Expense Tracker**: Mobile-first because:
- Receipt scanning requires camera
- Users track expenses on-the-go
- Myanmar market is mobile-heavy

### Prioritize Web When:

- **Data analysis is primary**: Need to see lots of data
- **Multi-tasking**: Users work with multiple tools
- **Complex workflows**: Many steps, need context
- **Desktop is primary device**: Office workers, analysts

**Expense Tracker Web**: Secondary because:
- Useful for viewing reports
- Better for data analysis
- Export functionality
- But mobile is primary use case

## Design Adaptation Strategies

### Strategy 1: Mobile-First

**Approach**: Design mobile first, enhance for web

**Expense Tracker Approach**:
1. Design mobile app (core features)
2. Adapt for web (add features, more data)
3. Maintain consistency (same design system)

**Benefits**:
- Forces focus on essentials
- Easier to scale up
- Mobile is primary

### Strategy 2: Responsive Design

**Approach**: One design that adapts to all screen sizes

**Expense Tracker Web**:
- Same codebase
- Responsive breakpoints
- Adapts layout for screen size

**Benefits**:
- One codebase
- Consistent experience
- Easier maintenance

### Strategy 3: Platform-Specific

**Approach**: Optimize for each platform's strengths

**Expense Tracker**:
- **Mobile**: Camera, quick entry, on-the-go
- **Web**: Reports, analysis, bulk operations

**Benefits**:
- Best experience on each platform
- Leverages platform strengths
- More development effort

## Key Takeaways

1. **Different constraints**: Mobile has limited space, web has more
2. **Different interactions**: Touch vs mouse/keyboard
3. **Different navigation**: Bottom nav vs header/sidebar
4. **Different content density**: Simple vs detailed
5. **Different priorities**: Choose based on use case
6. **Consistent design system**: Same tokens, different layouts

## Common Pitfalls

1. **Copying mobile to web**: Doesn't work, needs adaptation
2. **Ignoring platform guidelines**: Feels wrong
3. **Same content density**: Too much on mobile, too little on web
4. **Not considering interactions**: Touch vs mouse
5. **Inconsistent design system**: Different look and feel

## Next Steps

In the final lesson, we'll learn about **Figma Implementation**, covering how to set up and maintain a design system in Figma.

## Exercises

### Exercise 1: Platform Comparison

Pick a feature (e.g., settings screen):
1. Design mobile version
2. Design web version
3. Compare differences
4. Explain design decisions

### Exercise 2: Navigation Adaptation

Design navigation for:
1. Mobile app (bottom nav)
2. Web dashboard (sidebar)
3. Show how same content adapts
4. Explain why each works

### Exercise 3: Content Density

Take a screen with lots of information:
1. Design mobile version (simplified)
2. Design web version (detailed)
3. Show what you removed/added
4. Explain trade-offs

## Further Reading

- **Mobile vs Web Design**: [uxdesign.cc/mobile-vs-web](https://uxdesign.cc/mobile-vs-web)
- **Responsive Design Patterns**: [bradfrost.com/blog/post/responsive-design-patterns](https://bradfrost.com/blog/post/responsive-design-patterns)

---

**Previous Lesson**: [Lesson 3.2: Website UI/UX Design](./LESSON_3_2_WEBSITE_UI_UX.md)  
**Next Lesson**: [Lesson 4.1: Figma Implementation](./LESSON_4_1_FIGMA_IMPLEMENTATION.md)


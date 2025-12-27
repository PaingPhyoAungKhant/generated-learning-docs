# Exercise 2.1: Advanced Hooks Practice

## Objective

Build a comprehensive task management application that demonstrates advanced React hooks, custom hooks, and performance optimization techniques.

## Requirements

Create a task management application with the following features:

### Core Features
1. **Task Management**
   - Create, edit, delete tasks
   - Mark tasks as complete/incomplete
   - Set task priorities and due dates
   - Add task categories and tags

2. **Advanced Features**
   - Task filtering and sorting
   - Search functionality
   - Bulk operations (select multiple tasks)
   - Task statistics and analytics
   - Dark/light theme toggle

3. **Performance Features**
   - Virtual scrolling for large task lists
   - Debounced search
   - Optimized re-renders
   - Lazy loading of components

### Technical Requirements

#### Project Setup
```bash
npx create-next-app@latest task-manager --typescript --tailwind --eslint --app
cd task-manager
npm install @tanstack/react-query zustand date-fns
```

#### File Structure
```
app/
├── layout.tsx
├── page.tsx
├── components/
│   ├── hooks/
│   │   ├── useTasks.ts
│   │   ├── useTaskFilters.ts
│   │   ├── useTaskSearch.ts
│   │   ├── useTaskStats.ts
│   │   └── useTheme.ts
│   ├── ui/
│   │   ├── TaskItem.tsx
│   │   ├── TaskForm.tsx
│   │   ├── TaskList.tsx
│   │   ├── TaskFilters.tsx
│   │   ├── TaskSearch.tsx
│   │   ├── TaskStats.tsx
│   │   └── ThemeToggle.tsx
│   └── layout/
│       ├── Header.tsx
│       ├── Sidebar.tsx
│       └── Layout.tsx
├── lib/
│   ├── types.ts
│   ├── utils.ts
│   └── store.ts
└── styles/
    └── globals.css
```

## Implementation Requirements

### 1. Custom Hooks Implementation

#### useTasks Hook
```tsx
// app/components/hooks/useTasks.ts
import { useState, useCallback, useMemo } from 'react'
import { useTaskStore } from '@/lib/store'

interface Task {
  id: string
  title: string
  description: string
  completed: boolean
  priority: 'low' | 'medium' | 'high'
  category: string
  tags: string[]
  dueDate: Date | null
  createdAt: Date
  updatedAt: Date
}

interface UseTasksReturn {
  tasks: Task[]
  loading: boolean
  error: string | null
  addTask: (task: Omit<Task, 'id' | 'createdAt' | 'updatedAt'>) => void
  updateTask: (id: string, updates: Partial<Task>) => void
  deleteTask: (id: string) => void
  toggleTask: (id: string) => void
  bulkUpdate: (ids: string[], updates: Partial<Task>) => void
  bulkDelete: (ids: string[]) => void
}

export function useTasks(): UseTasksReturn {
  const { tasks, setTasks, loading, error } = useTaskStore()
  
  const addTask = useCallback((taskData: Omit<Task, 'id' | 'createdAt' | 'updatedAt'>) => {
    const newTask: Task = {
      ...taskData,
      id: Date.now().toString(),
      createdAt: new Date(),
      updatedAt: new Date()
    }
    setTasks(prev => [...prev, newTask])
  }, [setTasks])

  const updateTask = useCallback((id: string, updates: Partial<Task>) => {
    setTasks(prev => prev.map(task => 
      task.id === id 
        ? { ...task, ...updates, updatedAt: new Date() }
        : task
    ))
  }, [setTasks])

  const deleteTask = useCallback((id: string) => {
    setTasks(prev => prev.filter(task => task.id !== id))
  }, [setTasks])

  const toggleTask = useCallback((id: string) => {
    setTasks(prev => prev.map(task => 
      task.id === id 
        ? { ...task, completed: !task.completed, updatedAt: new Date() }
        : task
    ))
  }, [setTasks])

  const bulkUpdate = useCallback((ids: string[], updates: Partial<Task>) => {
    setTasks(prev => prev.map(task => 
      ids.includes(task.id)
        ? { ...task, ...updates, updatedAt: new Date() }
        : task
    ))
  }, [setTasks])

  const bulkDelete = useCallback((ids: string[]) => {
    setTasks(prev => prev.filter(task => !ids.includes(task.id)))
  }, [setTasks])

  return {
    tasks,
    loading,
    error,
    addTask,
    updateTask,
    deleteTask,
    toggleTask,
    bulkUpdate,
    bulkDelete
  }
}
```

#### useTaskFilters Hook
```tsx
// app/components/hooks/useTaskFilters.ts
import { useState, useMemo, useCallback } from 'react'

interface TaskFilters {
  status: 'all' | 'completed' | 'pending'
  priority: 'all' | 'low' | 'medium' | 'high'
  category: string
  tags: string[]
  dueDate: 'all' | 'overdue' | 'today' | 'thisWeek' | 'thisMonth'
}

interface UseTaskFiltersReturn {
  filters: TaskFilters
  setFilter: <K extends keyof TaskFilters>(key: K, value: TaskFilters[K]) => void
  clearFilters: () => void
  filteredTasks: Task[]
}

export function useTaskFilters(tasks: Task[]): UseTaskFiltersReturn {
  const [filters, setFilters] = useState<TaskFilters>({
    status: 'all',
    priority: 'all',
    category: '',
    tags: [],
    dueDate: 'all'
  })

  const setFilter = useCallback(<K extends keyof TaskFilters>(
    key: K, 
    value: TaskFilters[K]
  ) => {
    setFilters(prev => ({ ...prev, [key]: value }))
  }, [])

  const clearFilters = useCallback(() => {
    setFilters({
      status: 'all',
      priority: 'all',
      category: '',
      tags: [],
      dueDate: 'all'
    })
  }, [])

  const filteredTasks = useMemo(() => {
    return tasks.filter(task => {
      // Status filter
      if (filters.status === 'completed' && !task.completed) return false
      if (filters.status === 'pending' && task.completed) return false

      // Priority filter
      if (filters.priority !== 'all' && task.priority !== filters.priority) return false

      // Category filter
      if (filters.category && task.category !== filters.category) return false

      // Tags filter
      if (filters.tags.length > 0) {
        const hasMatchingTag = filters.tags.some(tag => task.tags.includes(tag))
        if (!hasMatchingTag) return false
      }

      // Due date filter
      if (filters.dueDate !== 'all' && task.dueDate) {
        const now = new Date()
        const taskDate = new Date(task.dueDate)
        
        switch (filters.dueDate) {
          case 'overdue':
            if (taskDate >= now) return false
            break
          case 'today':
            if (!isSameDay(taskDate, now)) return false
            break
          case 'thisWeek':
            if (!isThisWeek(taskDate)) return false
            break
          case 'thisMonth':
            if (!isThisMonth(taskDate)) return false
            break
        }
      }

      return true
    })
  }, [tasks, filters])

  return {
    filters,
    setFilter,
    clearFilters,
    filteredTasks
  }
}
```

#### useTaskSearch Hook
```tsx
// app/components/hooks/useTaskSearch.ts
import { useState, useMemo, useCallback } from 'react'
import { useDebounce } from '@/lib/hooks/useDebounce'

interface UseTaskSearchReturn {
  query: string
  setQuery: (query: string) => void
  clearSearch: () => void
  searchResults: Task[]
  isSearching: boolean
}

export function useTaskSearch(tasks: Task[]): UseTaskSearchReturn {
  const [query, setQuery] = useState('')
  const debouncedQuery = useDebounce(query, 300)
  const [isSearching, setIsSearching] = useState(false)

  const searchResults = useMemo(() => {
    if (!debouncedQuery.trim()) return tasks

    setIsSearching(true)
    
    const results = tasks.filter(task => {
      const searchText = `${task.title} ${task.description} ${task.category} ${task.tags.join(' ')}`.toLowerCase()
      return searchText.includes(debouncedQuery.toLowerCase())
    })

    setIsSearching(false)
    return results
  }, [tasks, debouncedQuery])

  const clearSearch = useCallback(() => {
    setQuery('')
  }, [])

  return {
    query,
    setQuery,
    clearSearch,
    searchResults,
    isSearching
  }
}
```

#### useTaskStats Hook
```tsx
// app/components/hooks/useTaskStats.ts
import { useMemo } from 'react'

interface TaskStats {
  total: number
  completed: number
  pending: number
  overdue: number
  completionRate: number
  priorityDistribution: {
    low: number
    medium: number
    high: number
  }
  categoryDistribution: Record<string, number>
  averageCompletionTime: number
}

export function useTaskStats(tasks: Task[]): TaskStats {
  return useMemo(() => {
    const now = new Date()
    
    const stats = tasks.reduce((acc, task) => {
      acc.total++
      
      if (task.completed) {
        acc.completed++
      } else {
        acc.pending++
        
        if (task.dueDate && new Date(task.dueDate) < now) {
          acc.overdue++
        }
      }

      // Priority distribution
      acc.priorityDistribution[task.priority]++

      // Category distribution
      acc.categoryDistribution[task.category] = (acc.categoryDistribution[task.category] || 0) + 1

      return acc
    }, {
      total: 0,
      completed: 0,
      pending: 0,
      overdue: 0,
      priorityDistribution: { low: 0, medium: 0, high: 0 },
      categoryDistribution: {}
    })

    return {
      ...stats,
      completionRate: stats.total > 0 ? (stats.completed / stats.total) * 100 : 0,
      averageCompletionTime: 0 // Calculate based on completed tasks
    }
  }, [tasks])
}
```

#### useTheme Hook
```tsx
// app/components/hooks/useTheme.ts
import { useState, useEffect, useCallback } from 'react'

type Theme = 'light' | 'dark'

interface UseThemeReturn {
  theme: Theme
  toggleTheme: () => void
  setTheme: (theme: Theme) => void
}

export function useTheme(): UseThemeReturn {
  const [theme, setThemeState] = useState<Theme>(() => {
    if (typeof window !== 'undefined') {
      const saved = localStorage.getItem('theme')
      if (saved) return saved as Theme
      
      const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
      return prefersDark ? 'dark' : 'light'
    }
    return 'light'
  })

  const setTheme = useCallback((newTheme: Theme) => {
    setThemeState(newTheme)
    localStorage.setItem('theme', newTheme)
    
    if (newTheme === 'dark') {
      document.documentElement.classList.add('dark')
    } else {
      document.documentElement.classList.remove('dark')
    }
  }, [])

  const toggleTheme = useCallback(() => {
    setTheme(theme === 'light' ? 'dark' : 'light')
  }, [theme, setTheme])

  useEffect(() => {
    setTheme(theme)
  }, [theme, setTheme])

  return {
    theme,
    toggleTheme,
    setTheme
  }
}
```

### 2. Performance Optimization Hooks

#### useDebounce Hook
```tsx
// app/lib/hooks/useDebounce.ts
import { useState, useEffect } from 'react'

export function useDebounce<T>(value: T, delay: number): T {
  const [debouncedValue, setDebouncedValue] = useState<T>(value)

  useEffect(() => {
    const handler = setTimeout(() => {
      setDebouncedValue(value)
    }, delay)

    return () => {
      clearTimeout(handler)
    }
  }, [value, delay])

  return debouncedValue
}
```

#### useVirtualScroll Hook
```tsx
// app/lib/hooks/useVirtualScroll.ts
import { useState, useEffect, useRef, useCallback } from 'react'

interface UseVirtualScrollProps {
  itemHeight: number
  containerHeight: number
  items: any[]
  overscan?: number
}

interface UseVirtualScrollReturn {
  visibleItems: Array<{ item: any; index: number }>
  scrollTop: number
  setScrollTop: (scrollTop: number) => void
  containerRef: React.RefObject<HTMLDivElement>
}

export function useVirtualScroll({
  itemHeight,
  containerHeight,
  items,
  overscan = 5
}: UseVirtualScrollProps): UseVirtualScrollReturn {
  const [scrollTop, setScrollTop] = useState(0)
  const containerRef = useRef<HTMLDivElement>(null)

  const visibleItems = useMemo(() => {
    const startIndex = Math.floor(scrollTop / itemHeight)
    const endIndex = Math.min(
      startIndex + Math.ceil(containerHeight / itemHeight) + overscan,
      items.length
    )

    return items.slice(startIndex, endIndex).map((item, index) => ({
      item,
      index: startIndex + index
    }))
  }, [scrollTop, itemHeight, containerHeight, items, overscan])

  const handleScroll = useCallback((e: React.UIEvent<HTMLDivElement>) => {
    setScrollTop(e.currentTarget.scrollTop)
  }, [])

  return {
    visibleItems,
    scrollTop,
    setScrollTop,
    containerRef: {
      ...containerRef,
      onScroll: handleScroll
    }
  }
}
```

### 3. Component Implementation

#### TaskItem Component
```tsx
// app/components/ui/TaskItem.tsx
import { memo, useState } from 'react'
import { Task } from '@/lib/types'

interface TaskItemProps {
  task: Task
  onToggle: (id: string) => void
  onEdit: (id: string, updates: Partial<Task>) => void
  onDelete: (id: string) => void
  isSelected: boolean
  onSelect: (id: string) => void
}

export const TaskItem = memo<TaskItemProps>(({
  task,
  onToggle,
  onEdit,
  onDelete,
  isSelected,
  onSelect
}) => {
  const [isEditing, setIsEditing] = useState(false)
  const [editTitle, setEditTitle] = useState(task.title)

  const handleSave = () => {
    if (editTitle.trim()) {
      onEdit(task.id, { title: editTitle.trim() })
      setIsEditing(false)
    }
  }

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') {
      handleSave()
    } else if (e.key === 'Escape') {
      setEditTitle(task.title)
      setIsEditing(false)
    }
  }

  return (
    <div className={`task-item ${isSelected ? 'selected' : ''}`}>
      <input
        type="checkbox"
        checked={task.completed}
        onChange={() => onToggle(task.id)}
      />
      
      {isEditing ? (
        <input
          type="text"
          value={editTitle}
          onChange={(e) => setEditTitle(e.target.value)}
          onBlur={handleSave}
          onKeyDown={handleKeyPress}
          autoFocus
        />
      ) : (
        <span
          className={`task-title ${task.completed ? 'completed' : ''}`}
          onDoubleClick={() => setIsEditing(true)}
        >
          {task.title}
        </span>
      )}
      
      <div className="task-meta">
        <span className={`priority priority-${task.priority}`}>
          {task.priority}
        </span>
        {task.dueDate && (
          <span className={`due-date ${isOverdue(task.dueDate) ? 'overdue' : ''}`}>
            {formatDate(task.dueDate)}
          </span>
        )}
      </div>
      
      <div className="task-actions">
        <button onClick={() => onSelect(task.id)}>
          {isSelected ? 'Deselect' : 'Select'}
        </button>
        <button onClick={() => onDelete(task.id)}>Delete</button>
      </div>
    </div>
  )
})
```

#### TaskList Component
```tsx
// app/components/ui/TaskList.tsx
import { memo, useState, useCallback } from 'react'
import { TaskItem } from './TaskItem'
import { useVirtualScroll } from '@/lib/hooks/useVirtualScroll'

interface TaskListProps {
  tasks: Task[]
  onToggle: (id: string) => void
  onEdit: (id: string, updates: Partial<Task>) => void
  onDelete: (id: string) => void
  onBulkDelete: (ids: string[]) => void
}

export const TaskList = memo<TaskListProps>(({
  tasks,
  onToggle,
  onEdit,
  onDelete,
  onBulkDelete
}) => {
  const [selectedTasks, setSelectedTasks] = useState<Set<string>>(new Set())
  const ITEM_HEIGHT = 60
  const CONTAINER_HEIGHT = 400

  const { visibleItems, containerRef } = useVirtualScroll({
    itemHeight: ITEM_HEIGHT,
    containerHeight: CONTAINER_HEIGHT,
    items: tasks
  })

  const handleSelect = useCallback((id: string) => {
    setSelectedTasks(prev => {
      const newSet = new Set(prev)
      if (newSet.has(id)) {
        newSet.delete(id)
      } else {
        newSet.add(id)
      }
      return newSet
    })
  }, [])

  const handleBulkDelete = useCallback(() => {
    onBulkDelete(Array.from(selectedTasks))
    setSelectedTasks(new Set())
  }, [selectedTasks, onBulkDelete])

  return (
    <div className="task-list">
      <div className="task-list-header">
        <span>{selectedTasks.size} selected</span>
        {selectedTasks.size > 0 && (
          <button onClick={handleBulkDelete}>
            Delete Selected
          </button>
        )}
      </div>
      
      <div
        ref={containerRef}
        className="task-list-container"
        style={{ height: CONTAINER_HEIGHT, overflow: 'auto' }}
      >
        <div style={{ height: tasks.length * ITEM_HEIGHT, position: 'relative' }}>
          {visibleItems.map(({ item: task, index }) => (
            <div
              key={task.id}
              style={{
                position: 'absolute',
                top: index * ITEM_HEIGHT,
                left: 0,
                right: 0,
                height: ITEM_HEIGHT
              }}
            >
              <TaskItem
                task={task}
                onToggle={onToggle}
                onEdit={onEdit}
                onDelete={onDelete}
                isSelected={selectedTasks.has(task.id)}
                onSelect={handleSelect}
              />
            </div>
          ))}
        </div>
      </div>
    </div>
  )
})
```

#### TaskStats Component
```tsx
// app/components/ui/TaskStats.tsx
import { memo } from 'react'
import { useTaskStats } from '../hooks/useTaskStats'

interface TaskStatsProps {
  tasks: Task[]
}

export const TaskStats = memo<TaskStatsProps>(({ tasks }) => {
  const stats = useTaskStats(tasks)

  return (
    <div className="task-stats">
      <div className="stats-grid">
        <div className="stat-card">
          <h3>Total Tasks</h3>
          <p className="stat-value">{stats.total}</p>
        </div>
        
        <div className="stat-card">
          <h3>Completed</h3>
          <p className="stat-value">{stats.completed}</p>
        </div>
        
        <div className="stat-card">
          <h3>Pending</h3>
          <p className="stat-value">{stats.pending}</p>
        </div>
        
        <div className="stat-card">
          <h3>Overdue</h3>
          <p className="stat-value">{stats.overdue}</p>
        </div>
        
        <div className="stat-card">
          <h3>Completion Rate</h3>
          <p className="stat-value">{stats.completionRate.toFixed(1)}%</p>
        </div>
      </div>
      
      <div className="priority-distribution">
        <h3>Priority Distribution</h3>
        <div className="priority-bars">
          <div className="priority-bar">
            <span>Low</span>
            <div className="bar">
              <div 
                className="bar-fill low" 
                style={{ width: `${(stats.priorityDistribution.low / stats.total) * 100}%` }}
              />
            </div>
            <span>{stats.priorityDistribution.low}</span>
          </div>
          
          <div className="priority-bar">
            <span>Medium</span>
            <div className="bar">
              <div 
                className="bar-fill medium" 
                style={{ width: `${(stats.priorityDistribution.medium / stats.total) * 100}%` }}
              />
            </div>
            <span>{stats.priorityDistribution.medium}</span>
          </div>
          
          <div className="priority-bar">
            <span>High</span>
            <div className="bar">
              <div 
                className="bar-fill high" 
                style={{ width: `${(stats.priorityDistribution.high / stats.total) * 100}%` }}
              />
            </div>
            <span>{stats.priorityDistribution.high}</span>
          </div>
        </div>
      </div>
    </div>
  )
})
```

### 4. Main Application Component

#### Main App Component
```tsx
// app/page.tsx
import { TaskList } from '@/components/ui/TaskList'
import { TaskForm } from '@/components/ui/TaskForm'
import { TaskFilters } from '@/components/ui/TaskFilters'
import { TaskSearch } from '@/components/ui/TaskSearch'
import { TaskStats } from '@/components/ui/TaskStats'
import { ThemeToggle } from '@/components/ui/ThemeToggle'
import { useTasks } from '@/components/hooks/useTasks'
import { useTaskFilters } from '@/components/hooks/useTaskFilters'
import { useTaskSearch } from '@/components/hooks/useTaskSearch'
import { useTheme } from '@/components/hooks/useTheme'

export default function HomePage() {
  const { theme } = useTheme()
  const {
    tasks,
    addTask,
    updateTask,
    deleteTask,
    toggleTask,
    bulkDelete
  } = useTasks()

  const { filteredTasks, filters, setFilter, clearFilters } = useTaskFilters(tasks)
  const { searchResults, query, setQuery, clearSearch } = useTaskSearch(filteredTasks)

  const displayTasks = query ? searchResults : filteredTasks

  return (
    <div className={`app ${theme}`}>
      <header className="app-header">
        <h1>Task Manager</h1>
        <ThemeToggle />
      </header>
      
      <main className="app-main">
        <aside className="sidebar">
          <TaskStats tasks={tasks} />
        </aside>
        
        <div className="content">
          <div className="toolbar">
            <TaskSearch
              query={query}
              onQueryChange={setQuery}
              onClear={clearSearch}
            />
            <TaskFilters
              filters={filters}
              onFilterChange={setFilter}
              onClearFilters={clearFilters}
            />
          </div>
          
          <TaskForm onSubmit={addTask} />
          <TaskList
            tasks={displayTasks}
            onToggle={toggleTask}
            onEdit={updateTask}
            onDelete={deleteTask}
            onBulkDelete={bulkDelete}
          />
        </div>
      </main>
    </div>
  )
}
```

## Evaluation Criteria

### Custom Hooks Implementation (30 points)
- [ ] useTasks hook with CRUD operations
- [ ] useTaskFilters hook with filtering logic
- [ ] useTaskSearch hook with debounced search
- [ ] useTaskStats hook with analytics
- [ ] useTheme hook with persistence

### Performance Optimization (25 points)
- [ ] Virtual scrolling implementation
- [ ] Debounced search functionality
- [ ] Memoized components
- [ ] Optimized re-renders
- [ ] Lazy loading

### Component Architecture (20 points)
- [ ] Proper component separation
- [ ] Reusable components
- [ ] Clean code structure
- [ ] TypeScript implementation

### User Experience (15 points)
- [ ] Responsive design
- [ ] Accessibility
- [ ] Loading states
- [ ] Error handling

### Advanced Features (10 points)
- [ ] Bulk operations
- [ ] Theme switching
- [ ] Statistics and analytics
- [ ] Search and filtering

## Tips for Success

### 1. Start with Custom Hooks
- Create reusable hooks for common logic
- Use proper TypeScript types
- Implement error handling

### 2. Optimize Performance
- Use React.memo for components
- Implement virtual scrolling
- Add debounced search

### 3. Test Thoroughly
- Test all user interactions
- Test performance with large datasets
- Test responsive design

### 4. Follow Best Practices
- Use proper state management
- Implement accessibility
- Add proper error handling

## Common Mistakes to Avoid

1. **Not memoizing components** - Use React.memo for expensive components
2. **Creating new objects on every render** - Use useMemo and useCallback
3. **Not implementing virtual scrolling** - Essential for large lists
4. **Poor error handling** - Handle all error scenarios
5. **Ignoring accessibility** - Test with screen readers

## Submission Requirements

Submit your work as:

1. **Working application** with all features functional
2. **Git repository** with commit history
3. **README.md** with setup instructions
4. **Component documentation** with usage examples
5. **Performance analysis** with optimization notes

## Next Steps

After completing this exercise:
1. Deploy your application
2. Test with real users
3. Gather feedback and iterate
4. Move on to Exercise 2.2: State Management Patterns

## Resources

- [React Hooks](https://react.dev/reference/react)
- [Custom Hooks](https://react.dev/learn/reusing-logic-with-custom-hooks)
- [Performance Optimization](https://react.dev/learn/render-and-commit)
- [Virtual Scrolling](https://react-window.now.sh/)
- [Debouncing](https://lodash.com/docs/4.17.15#debounce)

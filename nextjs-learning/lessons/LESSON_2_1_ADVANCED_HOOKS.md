# Lesson 2.1: Advanced Hooks

## Learning Objectives

By the end of this lesson, you will understand:
- Advanced React hooks and their use cases
- Custom hooks for reusable logic
- Performance optimization with hooks
- State management patterns
- Error handling and debugging

## Advanced Hooks Overview

React provides several advanced hooks for complex scenarios:
1. **useReducer** - Complex state management
2. **useCallback** - Function memoization
3. **useMemo** - Value memoization
4. **useRef** - Direct DOM access and mutable values
5. **useLayoutEffect** - Synchronous effects
6. **useImperativeHandle** - Exposing imperative APIs
7. **useDebugValue** - Debugging custom hooks

## useReducer Hook

useReducer is useful for managing complex state logic that involves multiple sub-values or when the next state depends on the previous one.

### Basic useReducer Pattern
```tsx
import { useReducer } from 'react'

interface State {
  count: number
  step: number
}

type Action = 
  | { type: 'increment' }
  | { type: 'decrement' }
  | { type: 'reset' }
  | { type: 'setStep'; step: number }

function reducer(state: State, action: Action): State {
  switch (action.type) {
    case 'increment':
      return { ...state, count: state.count + state.step }
    case 'decrement':
      return { ...state, count: state.count - state.step }
    case 'reset':
      return { ...state, count: 0 }
    case 'setStep':
      return { ...state, step: action.step }
    default:
      return state
  }
}

function Counter() {
  const [state, dispatch] = useReducer(reducer, { count: 0, step: 1 })

  return (
    <div>
      <p>Count: {state.count}</p>
      <p>Step: {state.step}</p>
      <button onClick={() => dispatch({ type: 'increment' })}>
        +{state.step}
      </button>
      <button onClick={() => dispatch({ type: 'decrement' })}>
        -{state.step}
      </button>
      <button onClick={() => dispatch({ type: 'reset' })}>
        Reset
      </button>
      <input
        type="number"
        value={state.step}
        onChange={(e) => dispatch({ type: 'setStep', step: Number(e.target.value) })}
      />
    </div>
  )
}
```

### Complex State Management
```tsx
interface TodoState {
  todos: Todo[]
  filter: 'all' | 'active' | 'completed'
  loading: boolean
  error: string | null
}

type TodoAction =
  | { type: 'ADD_TODO'; text: string }
  | { type: 'TOGGLE_TODO'; id: string }
  | { type: 'DELETE_TODO'; id: string }
  | { type: 'SET_FILTER'; filter: 'all' | 'active' | 'completed' }
  | { type: 'SET_LOADING'; loading: boolean }
  | { type: 'SET_ERROR'; error: string | null }

function todoReducer(state: TodoState, action: TodoAction): TodoState {
  switch (action.type) {
    case 'ADD_TODO':
      return {
        ...state,
        todos: [...state.todos, { id: Date.now().toString(), text: action.text, completed: false }]
      }
    case 'TOGGLE_TODO':
      return {
        ...state,
        todos: state.todos.map(todo =>
          todo.id === action.id ? { ...todo, completed: !todo.completed } : todo
        )
      }
    case 'DELETE_TODO':
      return {
        ...state,
        todos: state.todos.filter(todo => todo.id !== action.id)
      }
    case 'SET_FILTER':
      return { ...state, filter: action.filter }
    case 'SET_LOADING':
      return { ...state, loading: action.loading }
    case 'SET_ERROR':
      return { ...state, error: action.error }
    default:
      return state
  }
}

function TodoApp() {
  const [state, dispatch] = useReducer(todoReducer, {
    todos: [],
    filter: 'all',
    loading: false,
    error: null
  })

  const filteredTodos = state.todos.filter(todo => {
    if (state.filter === 'active') return !todo.completed
    if (state.filter === 'completed') return todo.completed
    return true
  })

  return (
    <div>
      <h1>Todo App</h1>
      {state.error && <div className="error">{state.error}</div>}
      <TodoForm onAdd={(text) => dispatch({ type: 'ADD_TODO', text })} />
      <TodoFilter
        filter={state.filter}
        onFilterChange={(filter) => dispatch({ type: 'SET_FILTER', filter })}
      />
      <TodoList
        todos={filteredTodos}
        onToggle={(id) => dispatch({ type: 'TOGGLE_TODO', id })}
        onDelete={(id) => dispatch({ type: 'DELETE_TODO', id })}
      />
    </div>
  )
}
```

## useCallback Hook

useCallback returns a memoized version of the callback that only changes if one of the dependencies has changed.

### Basic useCallback Pattern
```tsx
import { useState, useCallback } from 'react'

function ExpensiveComponent({ onClick }: { onClick: () => void }) {
  console.log('ExpensiveComponent rendered')
  return <button onClick={onClick}>Click me</button>
}

function Parent() {
  const [count, setCount] = useState(0)
  const [name, setName] = useState('')

  // Without useCallback - creates new function on every render
  const handleClick = () => {
    console.log('Button clicked')
  }

  // With useCallback - only creates new function when dependencies change
  const handleClickMemoized = useCallback(() => {
    console.log('Button clicked')
  }, [])

  return (
    <div>
      <input
        value={name}
        onChange={(e) => setName(e.target.value)}
        placeholder="Name"
      />
      <p>Count: {count}</p>
      <button onClick={() => setCount(count + 1)}>Increment</button>
      <ExpensiveComponent onClick={handleClickMemoized} />
    </div>
  )
}
```

### useCallback with Dependencies
```tsx
function ProductList({ products, onProductSelect }: {
  products: Product[]
  onProductSelect: (product: Product) => void
}) {
  const [searchTerm, setSearchTerm] = useState('')
  const [sortBy, setSortBy] = useState<'name' | 'price'>('name')

  // Memoized search function
  const handleSearch = useCallback((term: string) => {
    setSearchTerm(term)
  }, [])

  // Memoized sort function
  const handleSort = useCallback((field: 'name' | 'price') => {
    setSortBy(field)
  }, [])

  // Memoized product selection
  const handleProductSelect = useCallback((product: Product) => {
    onProductSelect(product)
  }, [onProductSelect])

  const filteredProducts = products
    .filter(product => product.name.toLowerCase().includes(searchTerm.toLowerCase()))
    .sort((a, b) => {
      if (sortBy === 'name') return a.name.localeCompare(b.name)
      return a.price - b.price
    })

  return (
    <div>
      <SearchInput onSearch={handleSearch} />
      <SortButtons onSort={handleSort} sortBy={sortBy} />
      <ProductGrid
        products={filteredProducts}
        onProductSelect={handleProductSelect}
      />
    </div>
  )
}
```

## useMemo Hook

useMemo returns a memoized value that only changes if one of the dependencies has changed.

### Basic useMemo Pattern
```tsx
import { useState, useMemo } from 'react'

function ExpensiveCalculation({ numbers }: { numbers: number[] }) {
  // Without useMemo - recalculates on every render
  const sum = numbers.reduce((acc, num) => acc + num, 0)
  
  // With useMemo - only recalculates when numbers change
  const memoizedSum = useMemo(() => {
    console.log('Calculating sum...')
    return numbers.reduce((acc, num) => acc + num, 0)
  }, [numbers])

  return <div>Sum: {memoizedSum}</div>
}

function Parent() {
  const [count, setCount] = useState(0)
  const [numbers, setNumbers] = useState([1, 2, 3, 4, 5])

  return (
    <div>
      <p>Count: {count}</p>
      <button onClick={() => setCount(count + 1)}>Increment</button>
      <button onClick={() => setNumbers([...numbers, Math.random()])}>
        Add Random Number
      </button>
      <ExpensiveCalculation numbers={numbers} />
    </div>
  )
}
```

### Complex useMemo Pattern
```tsx
function ProductList({ products, filters }: {
  products: Product[]
  filters: {
    category: string
    priceRange: [number, number]
    inStock: boolean
  }
}) {
  const [sortBy, setSortBy] = useState<'name' | 'price' | 'rating'>('name')

  // Memoized filtered and sorted products
  const processedProducts = useMemo(() => {
    console.log('Processing products...')
    
    let filtered = products.filter(product => {
      if (filters.category && product.category !== filters.category) return false
      if (product.price < filters.priceRange[0] || product.price > filters.priceRange[1]) return false
      if (filters.inStock && !product.inStock) return false
      return true
    })

    return filtered.sort((a, b) => {
      switch (sortBy) {
        case 'name':
          return a.name.localeCompare(b.name)
        case 'price':
          return a.price - b.price
        case 'rating':
          return b.rating - a.rating
        default:
          return 0
      }
    })
  }, [products, filters, sortBy])

  return (
    <div>
      <SortSelector value={sortBy} onChange={setSortBy} />
      <ProductGrid products={processedProducts} />
    </div>
  )
}
```

## useRef Hook

useRef returns a mutable ref object whose .current property is initialized to the passed argument.

### DOM Access with useRef
```tsx
import { useRef, useEffect } from 'react'

function FocusInput() {
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    // Focus the input when component mounts
    inputRef.current?.focus()
  }, [])

  const handleClick = () => {
    // Focus the input when button is clicked
    inputRef.current?.focus()
  }

  return (
    <div>
      <input ref={inputRef} placeholder="Type something..." />
      <button onClick={handleClick}>Focus Input</button>
    </div>
  )
}
```

### Mutable Values with useRef
```tsx
function Timer() {
  const [count, setCount] = useState(0)
  const intervalRef = useRef<NodeJS.Timeout | null>(null)

  const startTimer = () => {
    if (intervalRef.current) return // Already running
    
    intervalRef.current = setInterval(() => {
      setCount(prev => prev + 1)
    }, 1000)
  }

  const stopTimer = () => {
    if (intervalRef.current) {
      clearInterval(intervalRef.current)
      intervalRef.current = null
    }
  }

  const resetTimer = () => {
    stopTimer()
    setCount(0)
  }

  useEffect(() => {
    return () => {
      // Cleanup on unmount
      if (intervalRef.current) {
        clearInterval(intervalRef.current)
      }
    }
  }, [])

  return (
    <div>
      <p>Count: {count}</p>
      <button onClick={startTimer}>Start</button>
      <button onClick={stopTimer}>Stop</button>
      <button onClick={resetTimer}>Reset</button>
    </div>
  )
}
```

### Previous Value Tracking
```tsx
function usePrevious<T>(value: T): T | undefined {
  const ref = useRef<T>()
  
  useEffect(() => {
    ref.current = value
  })
  
  return ref.current
}

function Counter() {
  const [count, setCount] = useState(0)
  const prevCount = usePrevious(count)

  return (
    <div>
      <p>Current: {count}</p>
      <p>Previous: {prevCount}</p>
      <button onClick={() => setCount(count + 1)}>Increment</button>
    </div>
  )
}
```

## useLayoutEffect Hook

useLayoutEffect is identical to useEffect, but it fires synchronously after all DOM mutations.

### useLayoutEffect for DOM Measurements
```tsx
function Tooltip({ children, content }: { children: React.ReactNode; content: string }) {
  const [isVisible, setIsVisible] = useState(false)
  const [position, setPosition] = useState({ top: 0, left: 0 })
  const triggerRef = useRef<HTMLDivElement>(null)
  const tooltipRef = useRef<HTMLDivElement>(null)

  const handleMouseEnter = () => {
    setIsVisible(true)
  }

  const handleMouseLeave = () => {
    setIsVisible(false)
  }

  useLayoutEffect(() => {
    if (isVisible && triggerRef.current && tooltipRef.current) {
      const triggerRect = triggerRef.current.getBoundingClientRect()
      const tooltipRect = tooltipRef.current.getBoundingClientRect()
      
      // Position tooltip above the trigger
      setPosition({
        top: triggerRect.top - tooltipRect.height - 8,
        left: triggerRect.left + (triggerRect.width - tooltipRect.width) / 2
      })
    }
  }, [isVisible])

  return (
    <div
      ref={triggerRef}
      onMouseEnter={handleMouseEnter}
      onMouseLeave={handleMouseLeave}
      className="relative inline-block"
    >
      {children}
      {isVisible && (
        <div
          ref={tooltipRef}
          style={{
            position: 'fixed',
            top: position.top,
            left: position.left,
            zIndex: 1000
          }}
          className="bg-black text-white px-2 py-1 rounded text-sm"
        >
          {content}
        </div>
      )}
    </div>
  )
}
```

## Custom Hooks

Custom hooks allow you to extract component logic into reusable functions.

### Basic Custom Hook
```tsx
function useCounter(initialValue: number = 0) {
  const [count, setCount] = useState(initialValue)

  const increment = useCallback(() => {
    setCount(prev => prev + 1)
  }, [])

  const decrement = useCallback(() => {
    setCount(prev => prev - 1)
  }, [])

  const reset = useCallback(() => {
    setCount(initialValue)
  }, [initialValue])

  return { count, increment, decrement, reset }
}

function Counter() {
  const { count, increment, decrement, reset } = useCounter(0)

  return (
    <div>
      <p>Count: {count}</p>
      <button onClick={increment}>+</button>
      <button onClick={decrement}>-</button>
      <button onClick={reset}>Reset</button>
    </div>
  )
}
```

### Data Fetching Custom Hook
```tsx
function useApi<T>(url: string) {
  const [data, setData] = useState<T | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true)
        setError(null)
        const response = await fetch(url)
        
        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`)
        }
        
        const result = await response.json()
        setData(result)
      } catch (err) {
        setError(err instanceof Error ? err.message : 'An error occurred')
      } finally {
        setLoading(false)
      }
    }

    fetchData()
  }, [url])

  return { data, loading, error }
}

function UserProfile({ userId }: { userId: string }) {
  const { data: user, loading, error } = useApi<User>(`/api/users/${userId}`)

  if (loading) return <div>Loading...</div>
  if (error) return <div>Error: {error}</div>
  if (!user) return <div>User not found</div>

  return (
    <div>
      <h1>{user.name}</h1>
      <p>{user.email}</p>
    </div>
  )
}
```

### Local Storage Custom Hook
```tsx
function useLocalStorage<T>(key: string, initialValue: T) {
  const [storedValue, setStoredValue] = useState<T>(() => {
    try {
      const item = window.localStorage.getItem(key)
      return item ? JSON.parse(item) : initialValue
    } catch (error) {
      console.error(`Error reading localStorage key "${key}":`, error)
      return initialValue
    }
  })

  const setValue = useCallback((value: T | ((val: T) => T)) => {
    try {
      const valueToStore = value instanceof Function ? value(storedValue) : value
      setStoredValue(valueToStore)
      window.localStorage.setItem(key, JSON.stringify(valueToStore))
    } catch (error) {
      console.error(`Error setting localStorage key "${key}":`, error)
    }
  }, [key, storedValue])

  return [storedValue, setValue] as const
}

function Settings() {
  const [theme, setTheme] = useLocalStorage('theme', 'light')
  const [language, setLanguage] = useLocalStorage('language', 'en')

  return (
    <div>
      <label>
        Theme:
        <select value={theme} onChange={(e) => setTheme(e.target.value)}>
          <option value="light">Light</option>
          <option value="dark">Dark</option>
        </select>
      </label>
      <label>
        Language:
        <select value={language} onChange={(e) => setLanguage(e.target.value)}>
          <option value="en">English</option>
          <option value="es">Spanish</option>
          <option value="fr">French</option>
        </select>
      </label>
    </div>
  )
}
```

## Performance Optimization

### Memoization Best Practices
```tsx
function ProductList({ products, onProductSelect }: {
  products: Product[]
  onProductSelect: (product: Product) => void
}) {
  // Memoize expensive calculations
  const expensiveValue = useMemo(() => {
    return products.reduce((acc, product) => acc + product.price, 0)
  }, [products])

  // Memoize callbacks to prevent unnecessary re-renders
  const handleProductSelect = useCallback((product: Product) => {
    onProductSelect(product)
  }, [onProductSelect])

  // Memoize filtered products
  const filteredProducts = useMemo(() => {
    return products.filter(product => product.inStock)
  }, [products])

  return (
    <div>
      <p>Total Value: ${expensiveValue}</p>
      {filteredProducts.map(product => (
        <ProductItem
          key={product.id}
          product={product}
          onSelect={handleProductSelect}
        />
      ))}
    </div>
  )
}
```

### Dependency Optimization
```tsx
function useExpensiveCalculation(data: any[], config: Config) {
  return useMemo(() => {
    // Expensive calculation
    return data.map(item => processItem(item, config))
  }, [data, config.param1, config.param2]) // Only depend on specific config properties
}
```

## Error Handling with Hooks

### Error Boundary Hook
```tsx
function useErrorHandler() {
  const [error, setError] = useState<Error | null>(null)

  const handleError = useCallback((error: Error) => {
    setError(error)
    console.error('Error caught by useErrorHandler:', error)
  }, [])

  const clearError = useCallback(() => {
    setError(null)
  }, [])

  if (error) {
    throw error // Re-throw to be caught by Error Boundary
  }

  return { handleError, clearError }
}

function RiskyComponent() {
  const { handleError } = useErrorHandler()

  const handleAsyncOperation = async () => {
    try {
      await riskyAsyncOperation()
    } catch (error) {
      handleError(error as Error)
    }
  }

  return (
    <button onClick={handleAsyncOperation}>
      Risky Operation
    </button>
  )
}
```

## Key Takeaways

1. **useReducer** for complex state management
2. **useCallback** for function memoization
3. **useMemo** for value memoization
4. **useRef** for DOM access and mutable values
5. **useLayoutEffect** for synchronous effects
6. **Custom hooks** for reusable logic
7. **Performance optimization** with proper memoization

## Next Steps

- Practice advanced hooks patterns
- Create custom hooks for common logic
- Learn about performance optimization
- Move on to Lesson 2.2: State Management

## Resources

- [React Hooks](https://react.dev/reference/react)
- [useReducer](https://react.dev/reference/react/useReducer)
- [useCallback](https://react.dev/reference/react/useCallback)
- [useMemo](https://react.dev/reference/react/useMemo)
- [useRef](https://react.dev/reference/react/useRef)
- [Custom Hooks](https://react.dev/learn/reusing-logic-with-custom-hooks)

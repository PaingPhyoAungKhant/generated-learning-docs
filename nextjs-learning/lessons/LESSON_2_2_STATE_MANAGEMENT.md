# Lesson 2.2: State Management

## Learning Objectives

By the end of this lesson, you will understand:
- Different state management patterns in React
- When to use each state management solution
- How to implement global state management
- Performance optimization with state management
- Best practices for state architecture

## State Management Overview

State management in React applications can be categorized into:
1. **Local State** - Component-level state
2. **Lifted State** - Shared state between components
3. **Global State** - Application-wide state
4. **Server State** - Data from external sources

## Local State Management

### useState Hook
```tsx
import { useState } from 'react'

function Counter() {
  const [count, setCount] = useState(0)
  const [name, setName] = useState('')

  const increment = () => setCount(prev => prev + 1)
  const decrement = () => setCount(prev => prev - 1)
  const reset = () => setCount(0)

  return (
    <div>
      <h1>Counter: {count}</h1>
      <input
        value={name}
        onChange={(e) => setName(e.target.value)}
        placeholder="Enter name"
      />
      <button onClick={increment}>+</button>
      <button onClick={decrement}>-</button>
      <button onClick={reset}>Reset</button>
    </div>
  )
}
```

### useReducer for Complex Local State
```tsx
import { useReducer } from 'react'

interface FormState {
  values: Record<string, any>
  errors: Record<string, string>
  touched: Record<string, boolean>
  isSubmitting: boolean
}

type FormAction =
  | { type: 'SET_VALUE'; field: string; value: any }
  | { type: 'SET_ERROR'; field: string; error: string }
  | { type: 'SET_TOUCHED'; field: string }
  | { type: 'SET_SUBMITTING'; isSubmitting: boolean }
  | { type: 'RESET' }

function formReducer(state: FormState, action: FormAction): FormState {
  switch (action.type) {
    case 'SET_VALUE':
      return {
        ...state,
        values: { ...state.values, [action.field]: action.value },
        errors: { ...state.errors, [action.field]: '' }
      }
    case 'SET_ERROR':
      return {
        ...state,
        errors: { ...state.errors, [action.field]: action.error }
      }
    case 'SET_TOUCHED':
      return {
        ...state,
        touched: { ...state.touched, [action.field]: true }
      }
    case 'SET_SUBMITTING':
      return { ...state, isSubmitting: action.isSubmitting }
    case 'RESET':
      return {
        values: {},
        errors: {},
        touched: {},
        isSubmitting: false
      }
    default:
      return state
  }
}

function ContactForm() {
  const [state, dispatch] = useReducer(formReducer, {
    values: {},
    errors: {},
    touched: {},
    isSubmitting: false
  })

  const handleChange = (field: string, value: any) => {
    dispatch({ type: 'SET_VALUE', field, value })
  }

  const handleBlur = (field: string) => {
    dispatch({ type: 'SET_TOUCHED', field })
    // Validate field
    if (!state.values[field]) {
      dispatch({ type: 'SET_ERROR', field, error: 'This field is required' })
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    dispatch({ type: 'SET_SUBMITTING', isSubmitting: true })
    
    try {
      await submitForm(state.values)
      dispatch({ type: 'RESET' })
    } catch (error) {
      console.error('Form submission failed:', error)
    } finally {
      dispatch({ type: 'SET_SUBMITTING', isSubmitting: false })
    }
  }

  return (
    <form onSubmit={handleSubmit}>
      <input
        value={state.values.name || ''}
        onChange={(e) => handleChange('name', e.target.value)}
        onBlur={() => handleBlur('name')}
        placeholder="Name"
      />
      {state.touched.name && state.errors.name && (
        <span className="error">{state.errors.name}</span>
      )}
      
      <input
        value={state.values.email || ''}
        onChange={(e) => handleChange('email', e.target.value)}
        onBlur={() => handleBlur('email')}
        placeholder="Email"
      />
      {state.touched.email && state.errors.email && (
        <span className="error">{state.errors.email}</span>
      )}
      
      <button type="submit" disabled={state.isSubmitting}>
        {state.isSubmitting ? 'Submitting...' : 'Submit'}
      </button>
    </form>
  )
}
```

## Lifted State Management

### Prop Drilling Pattern
```tsx
// ❌ Bad: Prop drilling
function App() {
  const [user, setUser] = useState(null)
  const [theme, setTheme] = useState('light')
  
  return (
    <div>
      <Header user={user} theme={theme} />
      <Main user={user} theme={theme} />
      <Footer user={user} theme={theme} />
    </div>
  )
}

function Header({ user, theme }: { user: any; theme: string }) {
  return (
    <header>
      <Navigation user={user} theme={theme} />
    </header>
  )
}

function Navigation({ user, theme }: { user: any; theme: string }) {
  return (
    <nav>
      <UserMenu user={user} theme={theme} />
    </nav>
  )
}

function UserMenu({ user, theme }: { user: any; theme: string }) {
  return <div>User: {user?.name}</div>
}
```

### Context API Pattern
```tsx
// ✅ Good: Context API
import { createContext, useContext, useState, ReactNode } from 'react'

interface User {
  id: string
  name: string
  email: string
}

interface AppState {
  user: User | null
  theme: string
  setUser: (user: User | null) => void
  setTheme: (theme: string) => void
}

const AppContext = createContext<AppState | undefined>(undefined)

function AppProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [theme, setTheme] = useState('light')

  const value = {
    user,
    theme,
    setUser,
    setTheme
  }

  return (
    <AppContext.Provider value={value}>
      {children}
    </AppContext.Provider>
  )
}

function useApp() {
  const context = useContext(AppContext)
  if (context === undefined) {
    throw new Error('useApp must be used within an AppProvider')
  }
  return context
}

function App() {
  return (
    <AppProvider>
      <div>
        <Header />
        <Main />
        <Footer />
      </div>
    </AppProvider>
  )
}

function Header() {
  return (
    <header>
      <Navigation />
    </header>
  )
}

function Navigation() {
  return (
    <nav>
      <UserMenu />
    </nav>
  )
}

function UserMenu() {
  const { user } = useApp()
  return <div>User: {user?.name}</div>
}
```

## Global State Management

### Zustand State Management
```tsx
import { create } from 'zustand'
import { devtools, persist } from 'zustand/middleware'

interface User {
  id: string
  name: string
  email: string
}

interface AppStore {
  user: User | null
  theme: string
  cart: CartItem[]
  setUser: (user: User | null) => void
  setTheme: (theme: string) => void
  addToCart: (item: CartItem) => void
  removeFromCart: (itemId: string) => void
  clearCart: () => void
}

export const useAppStore = create<AppStore>()(
  devtools(
    persist(
      (set, get) => ({
        user: null,
        theme: 'light',
        cart: [],
        
        setUser: (user) => set({ user }),
        setTheme: (theme) => set({ theme }),
        
        addToCart: (item) => set((state) => ({
          cart: [...state.cart, item]
        })),
        
        removeFromCart: (itemId) => set((state) => ({
          cart: state.cart.filter(item => item.id !== itemId)
        })),
        
        clearCart: () => set({ cart: [] })
      }),
      {
        name: 'app-storage',
        partialize: (state) => ({ 
          user: state.user, 
          theme: state.theme 
        })
      }
    )
  )
)

// Usage in components
function UserProfile() {
  const { user, setUser } = useAppStore()
  
  const handleLogout = () => {
    setUser(null)
  }

  if (!user) return <div>Please log in</div>

  return (
    <div>
      <h1>Welcome, {user.name}</h1>
      <button onClick={handleLogout}>Logout</button>
    </div>
  )
}

function ShoppingCart() {
  const { cart, removeFromCart, clearCart } = useAppStore()
  
  return (
    <div>
      <h2>Shopping Cart ({cart.length} items)</h2>
      {cart.map(item => (
        <div key={item.id}>
          {item.name} - ${item.price}
          <button onClick={() => removeFromCart(item.id)}>Remove</button>
        </div>
      ))}
      <button onClick={clearCart}>Clear Cart</button>
    </div>
  )
}
```

### Redux Toolkit State Management
```tsx
import { createSlice, configureStore } from '@reduxjs/toolkit'
import { useSelector, useDispatch } from 'react-redux'

interface User {
  id: string
  name: string
  email: string
}

interface AppState {
  user: User | null
  theme: string
  cart: CartItem[]
}

const initialState: AppState = {
  user: null,
  theme: 'light',
  cart: []
}

const appSlice = createSlice({
  name: 'app',
  initialState,
  reducers: {
    setUser: (state, action) => {
      state.user = action.payload
    },
    setTheme: (state, action) => {
      state.theme = action.payload
    },
    addToCart: (state, action) => {
      state.cart.push(action.payload)
    },
    removeFromCart: (state, action) => {
      state.cart = state.cart.filter(item => item.id !== action.payload)
    },
    clearCart: (state) => {
      state.cart = []
    }
  }
})

export const { setUser, setTheme, addToCart, removeFromCart, clearCart } = appSlice.actions

const store = configureStore({
  reducer: {
    app: appSlice.reducer
  }
})

export type RootState = ReturnType<typeof store.getState>
export type AppDispatch = typeof store.dispatch

// Usage in components
function UserProfile() {
  const user = useSelector((state: RootState) => state.app.user)
  const dispatch = useDispatch()
  
  const handleLogout = () => {
    dispatch(setUser(null))
  }

  if (!user) return <div>Please log in</div>

  return (
    <div>
      <h1>Welcome, {user.name}</h1>
      <button onClick={handleLogout}>Logout</button>
    </div>
  )
}
```

## Server State Management

### React Query for Server State
```tsx
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'

function UserProfile({ userId }: { userId: string }) {
  const queryClient = useQueryClient()

  const { data: user, isLoading, error } = useQuery({
    queryKey: ['user', userId],
    queryFn: () => fetch(`/api/users/${userId}`).then(res => res.json()),
    staleTime: 5 * 60 * 1000, // 5 minutes
  })

  const updateUserMutation = useMutation({
    mutationFn: (userData: Partial<User>) =>
      fetch(`/api/users/${userId}`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(userData)
      }).then(res => res.json()),
    onSuccess: (updatedUser) => {
      queryClient.setQueryData(['user', userId], updatedUser)
    }
  })

  const handleUpdate = (userData: Partial<User>) => {
    updateUserMutation.mutate(userData)
  }

  if (isLoading) return <div>Loading...</div>
  if (error) return <div>Error loading user</div>
  if (!user) return <div>User not found</div>

  return (
    <div>
      <h1>{user.name}</h1>
      <p>{user.email}</p>
      <button onClick={() => handleUpdate({ name: 'New Name' })}>
        Update Name
      </button>
    </div>
  )
}
```

### SWR for Server State
```tsx
import useSWR from 'swr'
import useSWRMutation from 'swr/mutation'

function UserProfile({ userId }: { userId: string }) {
  const { data: user, error, isLoading } = useSWR(
    `/api/users/${userId}`,
    (url) => fetch(url).then(res => res.json())
  )

  const { trigger: updateUser } = useSWRMutation(
    `/api/users/${userId}`,
    async (url, { arg }: { arg: Partial<User> }) => {
      const response = await fetch(url, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(arg)
      })
      return response.json()
    }
  )

  const handleUpdate = (userData: Partial<User>) => {
    updateUser(userData)
  }

  if (isLoading) return <div>Loading...</div>
  if (error) return <div>Error loading user</div>
  if (!user) return <div>User not found</div>

  return (
    <div>
      <h1>{user.name}</h1>
      <p>{user.email}</p>
      <button onClick={() => handleUpdate({ name: 'New Name' })}>
        Update Name
      </button>
    </div>
  )
}
```

## State Management Patterns

### State Machine Pattern
```tsx
import { useReducer } from 'react'

type LoadingState = 'idle' | 'loading' | 'success' | 'error'

interface LoadingStateMachine {
  state: LoadingState
  data: any
  error: string | null
}

type LoadingAction =
  | { type: 'START_LOADING' }
  | { type: 'LOADING_SUCCESS'; data: any }
  | { type: 'LOADING_ERROR'; error: string }
  | { type: 'RESET' }

function loadingReducer(state: LoadingStateMachine, action: LoadingAction): LoadingStateMachine {
  switch (action.type) {
    case 'START_LOADING':
      return { ...state, state: 'loading', error: null }
    case 'LOADING_SUCCESS':
      return { ...state, state: 'success', data: action.data }
    case 'LOADING_ERROR':
      return { ...state, state: 'error', error: action.error }
    case 'RESET':
      return { state: 'idle', data: null, error: null }
    default:
      return state
  }
}

function useLoadingState() {
  const [state, dispatch] = useReducer(loadingReducer, {
    state: 'idle',
    data: null,
    error: null
  })

  const startLoading = () => dispatch({ type: 'START_LOADING' })
  const setSuccess = (data: any) => dispatch({ type: 'LOADING_SUCCESS', data })
  const setError = (error: string) => dispatch({ type: 'LOADING_ERROR', error })
  const reset = () => dispatch({ type: 'RESET' })

  return {
    ...state,
    startLoading,
    setSuccess,
    setError,
    reset
  }
}
```

### Command Pattern for State Updates
```tsx
interface Command {
  execute(): void
  undo(): void
}

class SetUserCommand implements Command {
  constructor(
    private store: any,
    private newUser: User | null,
    private previousUser: User | null
  ) {}

  execute() {
    this.store.setUser(this.newUser)
  }

  undo() {
    this.store.setUser(this.previousUser)
  }
}

class CommandManager {
  private history: Command[] = []
  private currentIndex = -1

  execute(command: Command) {
    command.execute()
    this.history = this.history.slice(0, this.currentIndex + 1)
    this.history.push(command)
    this.currentIndex++
  }

  undo() {
    if (this.currentIndex >= 0) {
      this.history[this.currentIndex].undo()
      this.currentIndex--
    }
  }

  redo() {
    if (this.currentIndex < this.history.length - 1) {
      this.currentIndex++
      this.history[this.currentIndex].execute()
    }
  }
}
```

## Performance Optimization

### State Normalization
```tsx
interface NormalizedState {
  users: Record<string, User>
  posts: Record<string, Post>
  comments: Record<string, Comment>
  userPosts: Record<string, string[]>
  postComments: Record<string, string[]>
}

function useNormalizedState() {
  const [state, setState] = useState<NormalizedState>({
    users: {},
    posts: {},
    comments: {},
    userPosts: {},
    postComments: {}
  })

  const addUser = (user: User) => {
    setState(prev => ({
      ...prev,
      users: { ...prev.users, [user.id]: user }
    }))
  }

  const addPost = (post: Post) => {
    setState(prev => ({
      ...prev,
      posts: { ...prev.posts, [post.id]: post },
      userPosts: {
        ...prev.userPosts,
        [post.userId]: [...(prev.userPosts[post.userId] || []), post.id]
      }
    }))
  }

  const getUserPosts = (userId: string) => {
    const postIds = state.userPosts[userId] || []
    return postIds.map(id => state.posts[id])
  }

  return {
    state,
    addUser,
    addPost,
    getUserPosts
  }
}
```

### State Selectors
```tsx
import { useMemo } from 'react'

function useUserPosts(userId: string) {
  const { state } = useNormalizedState()
  
  return useMemo(() => {
    const postIds = state.userPosts[userId] || []
    return postIds.map(id => state.posts[id]).filter(Boolean)
  }, [state.userPosts, state.posts, userId])
}

function usePostComments(postId: string) {
  const { state } = useNormalizedState()
  
  return useMemo(() => {
    const commentIds = state.postComments[postId] || []
    return commentIds.map(id => state.comments[id]).filter(Boolean)
  }, [state.postComments, state.comments, postId])
}
```

## Best Practices

### 1. Choose the Right Solution
- **Local State**: Component-specific data
- **Context API**: Shared state between related components
- **Global State**: Application-wide state
- **Server State**: Data from external sources

### 2. State Structure
```tsx
// ✅ Good: Flat state structure
interface AppState {
  user: User | null
  theme: string
  cart: CartItem[]
  ui: {
    loading: boolean
    error: string | null
    modal: string | null
  }
}

// ❌ Bad: Nested state structure
interface AppState {
  user: {
    profile: {
      name: string
      email: string
    }
    preferences: {
      theme: string
      language: string
    }
  }
}
```

### 3. State Updates
```tsx
// ✅ Good: Immutable updates
const addToCart = (item: CartItem) => {
  setState(prev => ({
    ...prev,
    cart: [...prev.cart, item]
  }))
}

// ❌ Bad: Mutating state
const addToCart = (item: CartItem) => {
  state.cart.push(item) // Mutating!
  setState(state)
}
```

### 4. Error Handling
```tsx
interface AppState {
  data: any
  loading: boolean
  error: string | null
}

function useAsyncState() {
  const [state, setState] = useState<AppState>({
    data: null,
    loading: false,
    error: null
  })

  const execute = async (asyncFn: () => Promise<any>) => {
    setState(prev => ({ ...prev, loading: true, error: null }))
    
    try {
      const data = await asyncFn()
      setState({ data, loading: false, error: null })
    } catch (error) {
      setState(prev => ({
        ...prev,
        loading: false,
        error: error instanceof Error ? error.message : 'An error occurred'
      }))
    }
  }

  return { ...state, execute }
}
```

## Common Mistakes

### 1. Overusing Global State
```tsx
// ❌ Bad: Everything in global state
const useAppStore = create((set) => ({
  user: null,
  theme: 'light',
  cart: [],
  // Don't put everything here!
  currentPage: 1,
  searchQuery: '',
  selectedCategory: null,
  // ... many more
}))

// ✅ Good: Separate concerns
const useUserStore = create((set) => ({
  user: null,
  setUser: (user) => set({ user })
}))

const useCartStore = create((set) => ({
  cart: [],
  addToCart: (item) => set((state) => ({ cart: [...state.cart, item] }))
}))
```

### 2. Not Handling Loading States
```tsx
// ❌ Bad: No loading state
function UserProfile() {
  const [user, setUser] = useState(null)
  
  useEffect(() => {
    fetchUser().then(setUser)
  }, [])
  
  return <div>{user?.name}</div> // user might be null
}

// ✅ Good: Proper loading state
function UserProfile() {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)
  
  useEffect(() => {
    fetchUser()
      .then(setUser)
      .finally(() => setLoading(false))
  }, [])
  
  if (loading) return <div>Loading...</div>
  if (!user) return <div>User not found</div>
  
  return <div>{user.name}</div>
}
```

## Key Takeaways

1. **Choose appropriate state management** for your use case
2. **Keep state structure flat** and normalized
3. **Handle loading and error states** properly
4. **Use immutable updates** for state changes
5. **Separate concerns** between different state stores
6. **Optimize performance** with proper memoization

## Next Steps

- Practice different state management patterns
- Learn about performance optimization
- Understand error handling
- Move on to Lesson 2.3: Performance Optimization

## Resources

- [React State Management](https://react.dev/learn/managing-state)
- [Zustand](https://zustand-demo.pmnd.rs/)
- [Redux Toolkit](https://redux-toolkit.js.org/)
- [React Query](https://tanstack.com/query/latest)
- [SWR](https://swr.vercel.app/)
- [State Management Patterns](https://kentcdodds.com/blog/application-state-management-with-react)

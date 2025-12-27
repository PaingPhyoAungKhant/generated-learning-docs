# Lesson 1.2: Server Components vs Client Components

## Learning Objectives

By the end of this lesson, you will understand:
- The fundamental differences between Server and Client Components
- When to use each type of component
- How to optimize performance with the right component type
- Best practices for component architecture
- How to handle data fetching and user interactions

## What are Server Components?

Server Components are React components that render on the server and send HTML to the client. They run during the build process or on each request.

**Key Characteristics:**
- **Run on the server**: Execute in a Node.js environment
- **No browser APIs**: Cannot use `window`, `document`, or browser-specific APIs
- **No event handlers**: Cannot use `onClick`, `onChange`, etc.
- **No hooks**: Cannot use `useState`, `useEffect`, etc.
- **Direct database access**: Can access databases and APIs directly
- **Better performance**: Smaller JavaScript bundle sent to client

## What are Client Components?

Client Components are React components that render in the browser and can use browser APIs and interact with users.

**Key Characteristics:**
- **Run in the browser**: Execute in the browser environment
- **Browser APIs available**: Can use `window`, `document`, etc.
- **Event handlers**: Can use `onClick`, `onChange`, etc.
- **Hooks available**: Can use `useState`, `useEffect`, etc.
- **User interactions**: Can handle clicks, form submissions, etc.
- **Larger bundle**: More JavaScript sent to client

## When to Use Server Components

### 1. Data Fetching
```tsx
// ✅ Good: Server Component for data fetching
async function BlogPost({ slug }: { slug: string }) {
  // This runs on the server
  const post = await fetch(`https://api.example.com/posts/${slug}`)
    .then(res => res.json())

  return (
    <article>
      <h1>{post.title}</h1>
      <p>{post.content}</p>
    </article>
  )
}
```

### 2. Static Content
```tsx
// ✅ Good: Server Component for static content
function AboutPage() {
  return (
    <div>
      <h1>About Us</h1>
      <p>We are a company that builds amazing products.</p>
    </div>
  )
}
```

### 3. SEO-Critical Content
```tsx
// ✅ Good: Server Component for SEO
async function ProductPage({ id }: { id: string }) {
  const product = await getProduct(id)
  
  return (
    <div>
      <h1>{product.name}</h1>
      <p>{product.description}</p>
      <meta name="description" content={product.description} />
    </div>
  )
}
```

### 4. Database Operations
```tsx
// ✅ Good: Server Component for database access
async function UserProfile({ userId }: { userId: string }) {
  const user = await db.user.findUnique({
    where: { id: userId }
  })

  return (
    <div>
      <h1>{user.name}</h1>
      <p>{user.email}</p>
    </div>
  )
}
```

## When to Use Client Components

### 1. User Interactions
```tsx
'use client'

// ✅ Good: Client Component for interactions
function Counter() {
  const [count, setCount] = useState(0)

  return (
    <div>
      <p>Count: {count}</p>
      <button onClick={() => setCount(count + 1)}>
        Increment
      </button>
    </div>
  )
}
```

### 2. Browser APIs
```tsx
'use client'

// ✅ Good: Client Component for browser APIs
function WindowSize() {
  const [size, setSize] = useState({ width: 0, height: 0 })

  useEffect(() => {
    const updateSize = () => {
      setSize({ width: window.innerWidth, height: window.innerHeight })
    }
    
    window.addEventListener('resize', updateSize)
    updateSize()
    
    return () => window.removeEventListener('resize', updateSize)
  }, [])

  return <p>Window size: {size.width} x {size.height}</p>
}
```

### 3. Form Handling
```tsx
'use client'

// ✅ Good: Client Component for forms
function ContactForm() {
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    message: ''
  })

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    // Handle form submission
  }

  return (
    <form onSubmit={handleSubmit}>
      <input
        value={formData.name}
        onChange={(e) => setFormData({...formData, name: e.target.value})}
        placeholder="Name"
      />
      <button type="submit">Submit</button>
    </form>
  )
}
```

### 4. Third-Party Libraries
```tsx
'use client'

// ✅ Good: Client Component for third-party libraries
import { Chart } from 'react-chartjs-2'

function AnalyticsChart({ data }: { data: any[] }) {
  return <Chart data={data} />
}
```

## Component Composition Patterns

### 1. Server Component with Client Children
```tsx
// Server Component (parent)
async function BlogPost({ slug }: { slug: string }) {
  const post = await getPost(slug)
  
  return (
    <article>
      <h1>{post.title}</h1>
      <p>{post.content}</p>
      {/* Client Component for interactions */}
      <LikeButton postId={post.id} />
    </article>
  )
}

// Client Component (child)
'use client'
function LikeButton({ postId }: { postId: string }) {
  const [likes, setLikes] = useState(0)
  
  return (
    <button onClick={() => setLikes(likes + 1)}>
      Like ({likes})
    </button>
  )
}
```

### 2. Client Component with Server Children
```tsx
'use client'
// Client Component (parent)
function BlogLayout({ children }: { children: React.ReactNode }) {
  const [theme, setTheme] = useState('light')
  
  return (
    <div className={theme}>
      <button onClick={() => setTheme(theme === 'light' ? 'dark' : 'light')}>
        Toggle Theme
      </button>
      {children}
    </div>
  )
}

// Server Component (child)
async function BlogPost({ slug }: { slug: string }) {
  const post = await getPost(slug)
  
  return (
    <article>
      <h1>{post.title}</h1>
      <p>{post.content}</p>
    </article>
  )
}
```

## Data Fetching Patterns

### 1. Server Component Data Fetching
```tsx
// ✅ Good: Direct data fetching in Server Components
async function ProductList() {
  const products = await fetch('https://api.example.com/products')
    .then(res => res.json())

  return (
    <ul>
      {products.map(product => (
        <li key={product.id}>{product.name}</li>
      ))}
    </ul>
  )
}
```

### 2. Client Component Data Fetching
```tsx
'use client'
// ✅ Good: Data fetching in Client Components
function ProductList() {
  const [products, setProducts] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetch('/api/products')
      .then(res => res.json())
      .then(data => {
        setProducts(data)
        setLoading(false)
      })
  }, [])

  if (loading) return <div>Loading...</div>

  return (
    <ul>
      {products.map(product => (
        <li key={product.id}>{product.name}</li>
      ))}
    </ul>
  )
}
```

### 3. Hybrid Approach with React Query
```tsx
'use client'
import { useQuery } from '@tanstack/react-query'

function ProductList() {
  const { data: products, isLoading } = useQuery({
    queryKey: ['products'],
    queryFn: () => fetch('/api/products').then(res => res.json())
  })

  if (isLoading) return <div>Loading...</div>

  return (
    <ul>
      {products?.map(product => (
        <li key={product.id}>{product.name}</li>
      ))}
    </ul>
  )
}
```

## Performance Optimization

### 1. Minimize Client Components
```tsx
// ❌ Bad: Unnecessary Client Component
'use client'
function StaticContent() {
  return <p>This is static content</p>
}

// ✅ Good: Server Component for static content
function StaticContent() {
  return <p>This is static content</p>
}
```

### 2. Use Server Components for Data
```tsx
// ❌ Bad: Client Component fetching data
'use client'
function ProductList() {
  const [products, setProducts] = useState([])
  
  useEffect(() => {
    fetch('/api/products')
      .then(res => res.json())
      .then(setProducts)
  }, [])
  
  return <ul>{products.map(p => <li key={p.id}>{p.name}</li>)}</ul>
}

// ✅ Good: Server Component fetching data
async function ProductList() {
  const products = await fetch('/api/products').then(res => res.json())
  
  return <ul>{products.map(p => <li key={p.id}>{p.name}</li>)}</ul>
}
```

### 3. Optimize Bundle Size
```tsx
// ❌ Bad: Large Client Component
'use client'
function HeavyComponent() {
  const [data, setData] = useState(null)
  
  useEffect(() => {
    // Heavy computation
    const result = heavyComputation()
    setData(result)
  }, [])
  
  return <div>{data}</div>
}

// ✅ Good: Split into Server and Client parts
async function HeavyComponent() {
  const data = await heavyComputation()
  
  return (
    <div>
      <StaticContent data={data} />
      <InteractivePart />
    </div>
  )
}

'use client'
function InteractivePart() {
  const [state, setState] = useState(0)
  return <button onClick={() => setState(state + 1)}>Click me</button>
}
```

## Common Patterns

### 1. Server Component with Client Wrapper
```tsx
// Server Component
async function BlogPost({ slug }: { slug: string }) {
  const post = await getPost(slug)
  
  return (
    <article>
      <h1>{post.title}</h1>
      <p>{post.content}</p>
      <ClientWrapper>
        <LikeButton postId={post.id} />
        <ShareButton postId={post.id} />
      </ClientWrapper>
    </article>
  )
}

// Client Wrapper
'use client'
function ClientWrapper({ children }: { children: React.ReactNode }) {
  return <div className="interactive-elements">{children}</div>
}
```

### 2. Conditional Client Components
```tsx
'use client'
function ConditionalClient({ showInteractive }: { showInteractive: boolean }) {
  if (!showInteractive) {
    return <div>Static content</div>
  }
  
  const [state, setState] = useState(0)
  return (
    <div>
      <p>Interactive content</p>
      <button onClick={() => setState(state + 1)}>Click me</button>
    </div>
  )
}
```

### 3. Server Component with Client State
```tsx
// Server Component
async function UserProfile({ userId }: { userId: string }) {
  const user = await getUser(userId)
  
  return (
    <div>
      <h1>{user.name}</h1>
      <p>{user.email}</p>
      <ClientStateProvider>
        <UserSettings userId={userId} />
      </ClientStateProvider>
    </div>
  )
}

// Client State Provider
'use client'
function ClientStateProvider({ children }: { children: React.ReactNode }) {
  return (
    <UserContext.Provider value={userState}>
      {children}
    </UserContext.Provider>
  )
}
```

## Best Practices

### 1. Start with Server Components
- Default to Server Components
- Only add 'use client' when necessary
- Keep Client Components small and focused

### 2. Minimize Client JavaScript
- Use Server Components for static content
- Use Server Components for data fetching
- Only use Client Components for interactions

### 3. Optimize Component Boundaries
- Keep Server and Client boundaries clear
- Minimize data passed between boundaries
- Use composition over complex prop drilling

### 4. Handle Loading States
```tsx
// Server Component with loading
async function ProductPage({ id }: { id: string }) {
  const product = await getProduct(id)
  
  return (
    <div>
      <h1>{product.name}</h1>
      <Suspense fallback={<ProductSkeleton />}>
        <ProductDetails product={product} />
      </Suspense>
    </div>
  )
}
```

## Common Mistakes

### 1. Unnecessary Client Components
```tsx
// ❌ Bad: Client Component for static content
'use client'
function StaticHeader() {
  return <h1>Welcome to our site</h1>
}

// ✅ Good: Server Component for static content
function StaticHeader() {
  return <h1>Welcome to our site</h1>
}
```

### 2. Server Component with Hooks
```tsx
// ❌ Bad: Hooks in Server Component
async function ProductList() {
  const [products, setProducts] = useState([]) // ❌ This won't work
  
  return <ul>{products.map(p => <li key={p.id}>{p.name}</li>)}</ul>
}

// ✅ Good: Data fetching in Server Component
async function ProductList() {
  const products = await getProducts()
  
  return <ul>{products.map(p => <li key={p.id}>{p.name}</li>)}</ul>
}
```

### 3. Browser APIs in Server Components
```tsx
// ❌ Bad: Browser API in Server Component
async function UserProfile() {
  const userAgent = window.navigator.userAgent // ❌ This won't work
  
  return <div>User Agent: {userAgent}</div>
}

// ✅ Good: Browser API in Client Component
'use client'
function UserProfile() {
  const [userAgent, setUserAgent] = useState('')
  
  useEffect(() => {
    setUserAgent(window.navigator.userAgent)
  }, [])
  
  return <div>User Agent: {userAgent}</div>
}
```

## Key Takeaways

1. **Server Components are the default** - Use them for static content and data fetching
2. **Client Components are for interactions** - Use them for user interactions and browser APIs
3. **Minimize Client Components** - Keep JavaScript bundle small
4. **Use composition** - Combine Server and Client Components effectively
5. **Optimize boundaries** - Keep Server/Client boundaries clear and minimal

## Next Steps

- Practice creating Server and Client Components
- Learn about data fetching patterns
- Understand component composition
- Move on to Lesson 1.3: Data Fetching Patterns

## Resources

- [Next.js Server Components](https://nextjs.org/docs/app/building-your-application/rendering/server-components)
- [React Server Components](https://react.dev/blog/2023/03/22/react-labs-what-we-have-been-working-on-march-2023)
- [Next.js Client Components](https://nextjs.org/docs/app/building-your-application/rendering/client-components)
- [Server vs Client Components](https://nextjs.org/docs/app/building-your-application/rendering/composition-patterns)

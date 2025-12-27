# Lesson 1.3: Data Fetching Patterns

## Learning Objectives

By the end of this lesson, you will understand:
- Different data fetching patterns in Next.js
- When to use each pattern
- How to optimize data fetching performance
- Error handling and loading states
- Caching strategies and revalidation

## Data Fetching Patterns Overview

Next.js provides several data fetching patterns:
1. **Static Generation (SSG)** - Build-time data fetching
2. **Server-Side Rendering (SSR)** - Request-time data fetching
3. **Incremental Static Regeneration (ISR)** - Hybrid approach
4. **Client-Side Data Fetching** - Browser-based data fetching

## Static Generation (SSG)

Static Generation fetches data at build time and generates static HTML files.

### Basic SSG Pattern
```tsx
// ✅ Good: Static Generation
async function BlogPost({ params }: { params: { slug: string } }) {
  const post = await fetch(`https://api.example.com/posts/${params.slug}`)
    .then(res => res.json())

  return (
    <article>
      <h1>{post.title}</h1>
      <p>{post.content}</p>
    </article>
  )
}

// Generate static params
export async function generateStaticParams() {
  const posts = await fetch('https://api.example.com/posts')
    .then(res => res.json())

  return posts.map((post: any) => ({
    slug: post.slug,
  }))
}
```

### SSG with External Data
```tsx
// ✅ Good: SSG with external API
async function ProductList() {
  const products = await fetch('https://api.example.com/products', {
    next: { revalidate: 3600 } // Revalidate every hour
  }).then(res => res.json())

  return (
    <ul>
      {products.map(product => (
        <li key={product.id}>{product.name}</li>
      ))}
    </ul>
  )
}
```

### SSG with Database
```tsx
// ✅ Good: SSG with database
import { db } from '@/lib/db'

async function UserList() {
  const users = await db.user.findMany({
    select: {
      id: true,
      name: true,
      email: true
    }
  })

  return (
    <ul>
      {users.map(user => (
        <li key={user.id}>{user.name}</li>
      ))}
    </ul>
  )
}
```

## Server-Side Rendering (SSR)

Server-Side Rendering fetches data on each request and generates HTML dynamically.

### Basic SSR Pattern
```tsx
// ✅ Good: Server-Side Rendering
async function UserProfile({ params }: { params: { id: string } }) {
  const user = await fetch(`https://api.example.com/users/${params.id}`, {
    cache: 'no-store' // Disable caching for SSR
  }).then(res => res.json())

  return (
    <div>
      <h1>{user.name}</h1>
      <p>{user.email}</p>
    </div>
  )
}
```

### SSR with Dynamic Data
```tsx
// ✅ Good: SSR for dynamic content
async function ProductPage({ params }: { params: { id: string } }) {
  const product = await fetch(`https://api.example.com/products/${params.id}`, {
    cache: 'no-store'
  }).then(res => res.json())

  return (
    <div>
      <h1>{product.name}</h1>
      <p>Price: ${product.price}</p>
      <p>Stock: {product.stock}</p>
    </div>
  )
}
```

### SSR with Authentication
```tsx
// ✅ Good: SSR with user-specific data
async function Dashboard() {
  const session = await getServerSession()
  
  if (!session) {
    redirect('/login')
  }

  const userData = await fetch(`https://api.example.com/users/${session.user.id}`, {
    headers: {
      'Authorization': `Bearer ${session.accessToken}`
    },
    cache: 'no-store'
  }).then(res => res.json())

  return (
    <div>
      <h1>Welcome, {userData.name}</h1>
      <p>Email: {userData.email}</p>
    </div>
  )
}
```

## Incremental Static Regeneration (ISR)

ISR allows you to update static content without rebuilding the entire site.

### Basic ISR Pattern
```tsx
// ✅ Good: ISR with revalidation
async function BlogPost({ params }: { params: { slug: string } }) {
  const post = await fetch(`https://api.example.com/posts/${params.slug}`, {
    next: { revalidate: 60 } // Revalidate every 60 seconds
  }).then(res => res.json())

  return (
    <article>
      <h1>{post.title}</h1>
      <p>{post.content}</p>
    </article>
  )
}
```

### ISR with On-Demand Revalidation
```tsx
// ✅ Good: ISR with on-demand revalidation
async function ProductPage({ params }: { params: { id: string } }) {
  const product = await fetch(`https://api.example.com/products/${params.id}`, {
    next: { revalidate: 3600 } // Revalidate every hour
  }).then(res => res.json())

  return (
    <div>
      <h1>{product.name}</h1>
      <p>Price: ${product.price}</p>
    </div>
  )
}

// API route for on-demand revalidation
export async function POST(request: Request) {
  const { productId } = await request.json()
  
  await revalidatePath(`/products/${productId}`)
  
  return Response.json({ revalidated: true })
}
```

### ISR with Tag-based Revalidation
```tsx
// ✅ Good: ISR with tag-based revalidation
async function ProductList() {
  const products = await fetch('https://api.example.com/products', {
    next: { 
      revalidate: 3600,
      tags: ['products'] // Tag for revalidation
    }
  }).then(res => res.json())

  return (
    <ul>
      {products.map(product => (
        <li key={product.id}>{product.name}</li>
      ))}
    </ul>
  )
}

// API route for tag-based revalidation
export async function POST(request: Request) {
  const { tag } = await request.json()
  
  await revalidateTag(tag)
  
  return Response.json({ revalidated: true })
}
```

## Client-Side Data Fetching

Client-side data fetching happens in the browser and is useful for user interactions.

### Basic Client-Side Fetching
```tsx
'use client'
// ✅ Good: Client-side data fetching
function UserList() {
  const [users, setUsers] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetch('/api/users')
      .then(res => res.json())
      .then(data => {
        setUsers(data)
        setLoading(false)
      })
  }, [])

  if (loading) return <div>Loading...</div>

  return (
    <ul>
      {users.map(user => (
        <li key={user.id}>{user.name}</li>
      ))}
    </ul>
  )
}
```

### Client-Side Fetching with React Query
```tsx
'use client'
import { useQuery } from '@tanstack/react-query'

function ProductList() {
  const { data: products, isLoading, error } = useQuery({
    queryKey: ['products'],
    queryFn: () => fetch('/api/products').then(res => res.json())
  })

  if (isLoading) return <div>Loading...</div>
  if (error) return <div>Error loading products</div>

  return (
    <ul>
      {products?.map(product => (
        <li key={product.id}>{product.name}</li>
      ))}
    </ul>
  )
}
```

### Client-Side Fetching with SWR
```tsx
'use client'
import useSWR from 'swr'

function UserProfile({ userId }: { userId: string }) {
  const { data: user, error, isLoading } = useSWR(
    `/api/users/${userId}`,
    (url) => fetch(url).then(res => res.json())
  )

  if (isLoading) return <div>Loading...</div>
  if (error) return <div>Error loading user</div>

  return (
    <div>
      <h1>{user.name}</h1>
      <p>{user.email}</p>
    </div>
  )
}
```

## Error Handling and Loading States

### Error Boundaries
```tsx
// ✅ Good: Error boundary for data fetching
'use client'
function ErrorBoundary({ children }: { children: React.ReactNode }) {
  const [hasError, setHasError] = useState(false)

  useEffect(() => {
    const handleError = () => setHasError(true)
    window.addEventListener('error', handleError)
    return () => window.removeEventListener('error', handleError)
  }, [])

  if (hasError) {
    return <div>Something went wrong</div>
  }

  return <>{children}</>
}
```

### Loading States
```tsx
// ✅ Good: Loading states with Suspense
async function ProductList() {
  const products = await getProducts()

  return (
    <ul>
      {products.map(product => (
        <li key={product.id}>{product.name}</li>
      ))}
    </ul>
  )
}

// Usage with Suspense
function ProductPage() {
  return (
    <div>
      <h1>Products</h1>
      <Suspense fallback={<ProductSkeleton />}>
        <ProductList />
      </Suspense>
    </div>
  )
}
```

### Error Handling in Server Components
```tsx
// ✅ Good: Error handling in Server Components
async function BlogPost({ slug }: { slug: string }) {
  try {
    const post = await fetch(`https://api.example.com/posts/${slug}`)
      .then(res => {
        if (!res.ok) throw new Error('Post not found')
        return res.json()
      })

    return (
      <article>
        <h1>{post.title}</h1>
        <p>{post.content}</p>
      </article>
    )
  } catch (error) {
    return <div>Post not found</div>
  }
}
```

## Caching Strategies

### Cache Control
```tsx
// ✅ Good: Cache control for different scenarios
async function getData() {
  // Static data - cache for 1 hour
  const staticData = await fetch('https://api.example.com/static', {
    next: { revalidate: 3600 }
  }).then(res => res.json())

  // Dynamic data - no cache
  const dynamicData = await fetch('https://api.example.com/dynamic', {
    cache: 'no-store'
  }).then(res => res.json())

  // User-specific data - cache for 5 minutes
  const userData = await fetch('https://api.example.com/user', {
    next: { revalidate: 300 }
  }).then(res => res.json())

  return { staticData, dynamicData, userData }
}
```

### Request Deduplication
```tsx
// ✅ Good: Request deduplication
async function getProduct(id: string) {
  const product = await fetch(`https://api.example.com/products/${id}`, {
    next: { revalidate: 3600 }
  }).then(res => res.json())

  return product
}

// Multiple components can call this function
// Next.js will deduplicate the requests
async function ProductPage({ params }: { params: { id: string } }) {
  const product = await getProduct(params.id)
  
  return (
    <div>
      <h1>{product.name}</h1>
      <ProductDetails product={product} />
    </div>
  )
}

async function ProductDetails({ product }: { product: any }) {
  // This will use the cached result from the parent
  const details = await getProduct(product.id)
  
  return <div>{details.description}</div>
}
```

## Performance Optimization

### Parallel Data Fetching
```tsx
// ✅ Good: Parallel data fetching
async function ProductPage({ params }: { params: { id: string } }) {
  // Fetch data in parallel
  const [product, reviews, relatedProducts] = await Promise.all([
    fetch(`https://api.example.com/products/${params.id}`).then(res => res.json()),
    fetch(`https://api.example.com/products/${params.id}/reviews`).then(res => res.json()),
    fetch(`https://api.example.com/products/${params.id}/related`).then(res => res.json())
  ])

  return (
    <div>
      <h1>{product.name}</h1>
      <Reviews reviews={reviews} />
      <RelatedProducts products={relatedProducts} />
    </div>
  )
}
```

### Sequential Data Fetching
```tsx
// ✅ Good: Sequential data fetching when needed
async function UserProfile({ params }: { params: { id: string } }) {
  // First, get the user
  const user = await fetch(`https://api.example.com/users/${params.id}`)
    .then(res => res.json())

  // Then, get user's posts (depends on user data)
  const posts = await fetch(`https://api.example.com/users/${user.id}/posts`)
    .then(res => res.json())

  return (
    <div>
      <h1>{user.name}</h1>
      <ul>
        {posts.map(post => (
          <li key={post.id}>{post.title}</li>
        ))}
      </ul>
    </div>
  )
}
```

### Data Fetching with Streaming
```tsx
// ✅ Good: Streaming with Suspense
async function BlogPost({ slug }: { slug: string }) {
  const post = await getPost(slug)

  return (
    <article>
      <h1>{post.title}</h1>
      <p>{post.content}</p>
      <Suspense fallback={<CommentsSkeleton />}>
        <Comments postId={post.id} />
      </Suspense>
    </article>
  )
}

async function Comments({ postId }: { postId: string }) {
  const comments = await getComments(postId)
  
  return (
    <div>
      {comments.map(comment => (
        <div key={comment.id}>{comment.text}</div>
      ))}
    </div>
  )
}
```

## Best Practices

### 1. Choose the Right Pattern
- **SSG** for static content that doesn't change often
- **SSR** for dynamic content that needs to be fresh
- **ISR** for content that changes occasionally
- **Client-side** for user interactions and real-time data

### 2. Optimize Caching
- Use appropriate cache settings
- Implement revalidation strategies
- Consider cache invalidation patterns

### 3. Handle Errors Gracefully
- Implement error boundaries
- Provide fallback UI
- Log errors for debugging

### 4. Monitor Performance
- Use performance monitoring tools
- Track Core Web Vitals
- Optimize slow queries

## Common Mistakes

### 1. Over-fetching Data
```tsx
// ❌ Bad: Fetching unnecessary data
async function UserList() {
  const users = await fetch('https://api.example.com/users')
    .then(res => res.json())

  return (
    <ul>
      {users.map(user => (
        <li key={user.id}>{user.name}</li>
      ))}
    </ul>
  )
}

// ✅ Good: Fetch only needed data
async function UserList() {
  const users = await fetch('https://api.example.com/users?fields=id,name')
    .then(res => res.json())

  return (
    <ul>
      {users.map(user => (
        <li key={user.id}>{user.name}</li>
      ))}
    </ul>
  )
}
```

### 2. Not Handling Loading States
```tsx
// ❌ Bad: No loading state
async function ProductList() {
  const products = await getProducts()
  
  return (
    <ul>
      {products.map(product => (
        <li key={product.id}>{product.name}</li>
      ))}
    </ul>
  )
}

// ✅ Good: With loading state
function ProductList() {
  return (
    <Suspense fallback={<ProductSkeleton />}>
      <ProductListContent />
    </Suspense>
  )
}

async function ProductListContent() {
  const products = await getProducts()
  
  return (
    <ul>
      {products.map(product => (
        <li key={product.id}>{product.name}</li>
      ))}
    </ul>
  )
}
```

### 3. Not Handling Errors
```tsx
// ❌ Bad: No error handling
async function BlogPost({ slug }: { slug: string }) {
  const post = await fetch(`https://api.example.com/posts/${slug}`)
    .then(res => res.json())

  return (
    <article>
      <h1>{post.title}</h1>
      <p>{post.content}</p>
    </article>
  )
}

// ✅ Good: With error handling
async function BlogPost({ slug }: { slug: string }) {
  try {
    const post = await fetch(`https://api.example.com/posts/${slug}`)
      .then(res => {
        if (!res.ok) throw new Error('Post not found')
        return res.json()
      })

    return (
      <article>
        <h1>{post.title}</h1>
        <p>{post.content}</p>
      </article>
    )
  } catch (error) {
    return <div>Post not found</div>
  }
}
```

## Key Takeaways

1. **Choose the right pattern** for your use case
2. **Optimize caching** for better performance
3. **Handle errors gracefully** with proper error boundaries
4. **Use loading states** to improve user experience
5. **Monitor performance** and optimize slow queries

## Next Steps

- Practice different data fetching patterns
- Learn about caching strategies
- Understand error handling
- Move on to Lesson 2.1: Advanced Hooks

## Resources

- [Next.js Data Fetching](https://nextjs.org/docs/app/building-your-application/data-fetching)
- [React Query](https://tanstack.com/query/latest)
- [SWR](https://swr.vercel.app/)
- [Next.js Caching](https://nextjs.org/docs/app/building-your-application/caching)

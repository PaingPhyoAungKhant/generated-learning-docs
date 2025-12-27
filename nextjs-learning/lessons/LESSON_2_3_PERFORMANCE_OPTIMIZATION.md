# Lesson 2.3: Performance Optimization

## Learning Objectives

By the end of this lesson, you will understand:
- Performance optimization techniques in React and Next.js
- How to identify performance bottlenecks
- Code splitting and lazy loading strategies
- Image optimization and Core Web Vitals
- Monitoring and measuring performance

## Performance Optimization Overview

Performance optimization in React and Next.js involves:
1. **Bundle Optimization** - Reducing JavaScript bundle size
2. **Rendering Optimization** - Minimizing unnecessary re-renders
3. **Loading Optimization** - Faster initial page loads
4. **Runtime Optimization** - Better user experience during interactions
5. **Network Optimization** - Reducing network requests and data transfer

## Bundle Optimization

### Code Splitting
```tsx
import { lazy, Suspense } from 'react'

// Lazy load components
const HeavyComponent = lazy(() => import('./HeavyComponent'))
const AdminPanel = lazy(() => import('./AdminPanel'))
const Analytics = lazy(() => import('./Analytics'))

function App() {
  const [showAdmin, setShowAdmin] = useState(false)
  const [showAnalytics, setShowAnalytics] = useState(false)

  return (
    <div>
      <h1>Main App</h1>
      
      {/* Always render heavy component */}
      <Suspense fallback={<div>Loading heavy component...</div>}>
        <HeavyComponent />
      </Suspense>
      
      {/* Conditionally render admin panel */}
      <button onClick={() => setShowAdmin(!showAdmin)}>
        Toggle Admin
      </button>
      {showAdmin && (
        <Suspense fallback={<div>Loading admin panel...</div>}>
          <AdminPanel />
        </Suspense>
      )}
      
      {/* Conditionally render analytics */}
      <button onClick={() => setShowAnalytics(!showAnalytics)}>
        Toggle Analytics
      </button>
      {showAnalytics && (
        <Suspense fallback={<div>Loading analytics...</div>}>
          <Analytics />
        </Suspense>
      )}
    </div>
  )
}
```

### Dynamic Imports
```tsx
// Dynamic import with loading state
function useDynamicImport<T>(importFn: () => Promise<T>) {
  const [Component, setComponent] = useState<T | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<Error | null>(null)

  const loadComponent = useCallback(async () => {
    setLoading(true)
    setError(null)
    
    try {
      const component = await importFn()
      setComponent(component)
    } catch (err) {
      setError(err as Error)
    } finally {
      setLoading(false)
    }
  }, [importFn])

  return { Component, loading, error, loadComponent }
}

// Usage
function LazyComponent() {
  const { Component, loading, error, loadComponent } = useDynamicImport(
    () => import('./HeavyComponent')
  )

  if (loading) return <div>Loading...</div>
  if (error) return <div>Error: {error.message}</div>
  if (!Component) return <button onClick={loadComponent}>Load Component</button>

  return <Component />
}
```

### Route-based Code Splitting
```tsx
// app/layout.tsx
import { Suspense } from 'react'

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="en">
      <body>
        <Suspense fallback={<div>Loading page...</div>}>
          {children}
        </Suspense>
      </body>
    </html>
  )
}

// app/dashboard/page.tsx
import { lazy } from 'react'

const Dashboard = lazy(() => import('./Dashboard'))

export default function DashboardPage() {
  return (
    <Suspense fallback={<div>Loading dashboard...</div>}>
      <Dashboard />
    </Suspense>
  )
}
```

## Rendering Optimization

### React.memo for Component Memoization
```tsx
import { memo } from 'react'

interface UserCardProps {
  user: User
  onEdit: (user: User) => void
  onDelete: (userId: string) => void
}

// Memoized component - only re-renders when props change
const UserCard = memo<UserCardProps>(({ user, onEdit, onDelete }) => {
  console.log(`Rendering UserCard for ${user.name}`)
  
  return (
    <div className="user-card">
      <h3>{user.name}</h3>
      <p>{user.email}</p>
      <button onClick={() => onEdit(user)}>Edit</button>
      <button onClick={() => onDelete(user.id)}>Delete</button>
    </div>
  )
})

// Custom comparison function for complex props
const UserCardWithCustomComparison = memo<UserCardProps>(
  ({ user, onEdit, onDelete }) => {
    return (
      <div className="user-card">
        <h3>{user.name}</h3>
        <p>{user.email}</p>
        <button onClick={() => onEdit(user)}>Edit</button>
        <button onClick={() => onDelete(user.id)}>Delete</button>
      </div>
    )
  },
  (prevProps, nextProps) => {
    // Only re-render if user data actually changed
    return (
      prevProps.user.id === nextProps.user.id &&
      prevProps.user.name === nextProps.user.name &&
      prevProps.user.email === nextProps.user.email
    )
  }
)
```

### useMemo for Expensive Calculations
```tsx
import { useMemo } from 'react'

function ProductList({ products, filters, sortBy }: {
  products: Product[]
  filters: ProductFilters
  sortBy: string
}) {
  // Memoize expensive filtering and sorting
  const processedProducts = useMemo(() => {
    console.log('Processing products...')
    
    let filtered = products.filter(product => {
      if (filters.category && product.category !== filters.category) return false
      if (filters.priceRange && (product.price < filters.priceRange[0] || product.price > filters.priceRange[1])) return false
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

  // Memoize derived values
  const totalValue = useMemo(() => {
    return processedProducts.reduce((sum, product) => sum + product.price, 0)
  }, [processedProducts])

  const averageRating = useMemo(() => {
    if (processedProducts.length === 0) return 0
    const totalRating = processedProducts.reduce((sum, product) => sum + product.rating, 0)
    return totalRating / processedProducts.length
  }, [processedProducts])

  return (
    <div>
      <div className="stats">
        <p>Total Value: ${totalValue.toFixed(2)}</p>
        <p>Average Rating: {averageRating.toFixed(1)}</p>
      </div>
      <div className="product-grid">
        {processedProducts.map(product => (
          <ProductCard key={product.id} product={product} />
        ))}
      </div>
    </div>
  )
}
```

### useCallback for Function Memoization
```tsx
import { useCallback } from 'react'

function UserList({ users, onUserSelect, onUserEdit, onUserDelete }: {
  users: User[]
  onUserSelect: (user: User) => void
  onUserEdit: (user: User) => void
  onUserDelete: (userId: string) => void
}) {
  // Memoize event handlers to prevent unnecessary re-renders
  const handleUserSelect = useCallback((user: User) => {
    onUserSelect(user)
  }, [onUserSelect])

  const handleUserEdit = useCallback((user: User) => {
    onUserEdit(user)
  }, [onUserEdit])

  const handleUserDelete = useCallback((userId: string) => {
    onUserDelete(userId)
  }, [onUserDelete])

  return (
    <div>
      {users.map(user => (
        <UserCard
          key={user.id}
          user={user}
          onSelect={handleUserSelect}
          onEdit={handleUserEdit}
          onDelete={handleUserDelete}
        />
      ))}
    </div>
  )
}
```

## Loading Optimization

### Image Optimization
```tsx
import Image from 'next/image'

function OptimizedImageGallery({ images }: { images: string[] }) {
  return (
    <div className="image-gallery">
      {images.map((src, index) => (
        <Image
          key={src}
          src={src}
          alt={`Gallery image ${index + 1}`}
          width={300}
          height={200}
          placeholder="blur"
          blurDataURL="data:image/jpeg;base64,/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAYEBQYFBAYGBQYHBwYIChAKCgkJChQODwwQFxQYGBcUFhYaHSUfGhsjHBYWICwgIyYnKSopGR8tMC0oMCUoKSj/2wBDAQcHBwoIChMKChMoGhYaKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCj/wAARCAABAAEDASIAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAv/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFQEBAQAAAAAAAAAAAAAAAAAAAAX/xAAUEQEAAAAAAAAAAAAAAAAAAAAA/9oADAMBAAIRAxEAPwCdABmX/9k="
          loading={index < 3 ? "eager" : "lazy"}
          sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw"
        />
      ))}
    </div>
  )
}
```

### Preloading Critical Resources
```tsx
import { useEffect } from 'react'

function usePreloadResources() {
  useEffect(() => {
    // Preload critical images
    const criticalImages = [
      '/images/hero-bg.jpg',
      '/images/logo.png',
      '/images/avatar-placeholder.jpg'
    ]

    criticalImages.forEach(src => {
      const link = document.createElement('link')
      link.rel = 'preload'
      link.as = 'image'
      link.href = src
      document.head.appendChild(link)
    })

    // Preload critical fonts
    const fontLink = document.createElement('link')
    fontLink.rel = 'preload'
    fontLink.as = 'font'
    fontLink.type = 'font/woff2'
    fontLink.href = '/fonts/inter.woff2'
    fontLink.crossOrigin = 'anonymous'
    document.head.appendChild(fontLink)

    // Preload critical API endpoints
    fetch('/api/critical-data', { method: 'HEAD' })
  }, [])
}

function App() {
  usePreloadResources()
  
  return (
    <div>
      {/* App content */}
    </div>
  )
}
```

### Resource Hints
```tsx
// app/layout.tsx
export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="en">
      <head>
        {/* DNS prefetch for external domains */}
        <link rel="dns-prefetch" href="//fonts.googleapis.com" />
        <link rel="dns-prefetch" href="//api.example.com" />
        
        {/* Preconnect to critical origins */}
        <link rel="preconnect" href="https://fonts.googleapis.com" />
        <link rel="preconnect" href="https://api.example.com" />
        
        {/* Preload critical resources */}
        <link rel="preload" href="/fonts/inter.woff2" as="font" type="font/woff2" crossOrigin="anonymous" />
        <link rel="preload" href="/images/hero-bg.jpg" as="image" />
      </head>
      <body>
        {children}
      </body>
    </html>
  )
}
```

## Runtime Optimization

### Virtual Scrolling
```tsx
import { useState, useEffect, useRef, useMemo } from 'react'

interface VirtualListProps {
  items: any[]
  itemHeight: number
  containerHeight: number
  renderItem: (item: any, index: number) => React.ReactNode
}

function VirtualList({ items, itemHeight, containerHeight, renderItem }: VirtualListProps) {
  const [scrollTop, setScrollTop] = useState(0)
  const containerRef = useRef<HTMLDivElement>(null)

  const visibleItems = useMemo(() => {
    const startIndex = Math.floor(scrollTop / itemHeight)
    const endIndex = Math.min(
      startIndex + Math.ceil(containerHeight / itemHeight) + 1,
      items.length
    )

    return items.slice(startIndex, endIndex).map((item, index) => ({
      item,
      index: startIndex + index
    }))
  }, [items, scrollTop, itemHeight, containerHeight])

  const totalHeight = items.length * itemHeight
  const offsetY = Math.floor(scrollTop / itemHeight) * itemHeight

  const handleScroll = (e: React.UIEvent<HTMLDivElement>) => {
    setScrollTop(e.currentTarget.scrollTop)
  }

  return (
    <div
      ref={containerRef}
      style={{ height: containerHeight, overflow: 'auto' }}
      onScroll={handleScroll}
    >
      <div style={{ height: totalHeight, position: 'relative' }}>
        <div style={{ transform: `translateY(${offsetY}px)` }}>
          {visibleItems.map(({ item, index }) => (
            <div key={index} style={{ height: itemHeight }}>
              {renderItem(item, index)}
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
```

### Debounced Search
```tsx
import { useState, useEffect, useCallback } from 'react'

function useDebounce<T>(value: T, delay: number): T {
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

function SearchInput({ onSearch }: { onSearch: (query: string) => void }) {
  const [query, setQuery] = useState('')
  const debouncedQuery = useDebounce(query, 300)

  useEffect(() => {
    if (debouncedQuery) {
      onSearch(debouncedQuery)
    }
  }, [debouncedQuery, onSearch])

  return (
    <input
      type="text"
      value={query}
      onChange={(e) => setQuery(e.target.value)}
      placeholder="Search..."
    />
  )
}
```

### Intersection Observer for Lazy Loading
```tsx
import { useState, useEffect, useRef, useCallback } from 'react'

function useIntersectionObserver(
  options: IntersectionObserverInit = {}
) {
  const [isIntersecting, setIsIntersecting] = useState(false)
  const [hasIntersected, setHasIntersected] = useState(false)
  const ref = useRef<HTMLElement>(null)

  const callback = useCallback((entries: IntersectionObserverEntry[]) => {
    const [entry] = entries
    setIsIntersecting(entry.isIntersecting)
    
    if (entry.isIntersecting && !hasIntersected) {
      setHasIntersected(true)
    }
  }, [hasIntersected])

  useEffect(() => {
    const element = ref.current
    if (!element) return

    const observer = new IntersectionObserver(callback, options)
    observer.observe(element)

    return () => {
      observer.unobserve(element)
    }
  }, [callback, options])

  return { ref, isIntersecting, hasIntersected }
}

function LazyImage({ src, alt, ...props }: any) {
  const { ref, hasIntersected } = useIntersectionObserver({
    threshold: 0.1,
    rootMargin: '50px'
  })

  return (
    <div ref={ref} {...props}>
      {hasIntersected ? (
        <img src={src} alt={alt} />
      ) : (
        <div style={{ height: '200px', background: '#f0f0f0' }}>
          Loading...
        </div>
      )}
    </div>
  )
}
```

## Network Optimization

### Request Deduplication
```tsx
import { useMemo } from 'react'

// Simple request cache
const requestCache = new Map<string, Promise<any>>()

function useRequestDeduplication<T>(
  key: string,
  fetcher: () => Promise<T>
): Promise<T> {
  return useMemo(() => {
    if (requestCache.has(key)) {
      return requestCache.get(key)!
    }

    const promise = fetcher()
    requestCache.set(key, promise)
    
    // Clean up cache after 5 minutes
    setTimeout(() => {
      requestCache.delete(key)
    }, 5 * 60 * 1000)

    return promise
  }, [key, fetcher])
}

function UserProfile({ userId }: { userId: string }) {
  const userPromise = useRequestDeduplication(
    `user-${userId}`,
    () => fetch(`/api/users/${userId}`).then(res => res.json())
  )

  // Use the promise with React Query or SWR
  const { data: user } = useQuery({
    queryKey: ['user', userId],
    queryFn: () => userPromise
  })

  if (!user) return <div>Loading...</div>

  return <div>{user.name}</div>
}
```

### Batch API Requests
```tsx
import { useMemo } from 'react'

function useBatchRequests<T>(
  requests: Array<{ key: string; fetcher: () => Promise<T> }>
) {
  return useMemo(async () => {
    const results = await Promise.allSettled(
      requests.map(({ fetcher }) => fetcher())
    )

    return requests.reduce((acc, { key }, index) => {
      const result = results[index]
      acc[key] = result.status === 'fulfilled' ? result.value : null
      return acc
    }, {} as Record<string, T | null>)
  }, [requests])
}

function Dashboard() {
  const [userId, setUserId] = useState('1')
  
  const requests = useMemo(() => [
    { key: 'user', fetcher: () => fetch(`/api/users/${userId}`).then(res => res.json()) },
    { key: 'posts', fetcher: () => fetch(`/api/users/${userId}/posts`).then(res => res.json()) },
    { key: 'comments', fetcher: () => fetch(`/api/users/${userId}/comments`).then(res => res.json()) }
  ], [userId])

  const data = useBatchRequests(requests)

  return (
    <div>
      <h1>Dashboard</h1>
      {data.user && <p>User: {data.user.name}</p>}
      {data.posts && <p>Posts: {data.posts.length}</p>}
      {data.comments && <p>Comments: {data.comments.length}</p>}
    </div>
  )
}
```

## Monitoring and Measurement

### Performance Monitoring
```tsx
import { useEffect } from 'react'

function usePerformanceMonitoring() {
  useEffect(() => {
    // Monitor Core Web Vitals
    if ('web-vital' in window) {
      import('web-vitals').then(({ getCLS, getFID, getFCP, getLCP, getTTFB }) => {
        getCLS(console.log)
        getFID(console.log)
        getFCP(console.log)
        getLCP(console.log)
        getTTFB(console.log)
      })
    }

    // Monitor bundle size
    if (process.env.NODE_ENV === 'development') {
      const observer = new PerformanceObserver((list) => {
        list.getEntries().forEach((entry) => {
          if (entry.entryType === 'navigation') {
            console.log('Navigation timing:', entry)
          }
        })
      })
      observer.observe({ entryTypes: ['navigation'] })
    }
  }, [])
}

function App() {
  usePerformanceMonitoring()
  
  return (
    <div>
      {/* App content */}
    </div>
  )
}
```

### Bundle Analysis
```tsx
// next.config.js
const withBundleAnalyzer = require('@next/bundle-analyzer')({
  enabled: process.env.ANALYZE === 'true',
})

module.exports = withBundleAnalyzer({
  // Next.js config
  experimental: {
    optimizeCss: true,
  },
  images: {
    formats: ['image/webp', 'image/avif'],
  },
})
```

## Best Practices

### 1. Measure Before Optimizing
```tsx
// Use React DevTools Profiler
function ProfiledComponent() {
  return (
    <div>
      {/* Component content */}
    </div>
  )
}

// Wrap with Profiler for development
if (process.env.NODE_ENV === 'development') {
  const { Profiler } = require('react')
  
  function App() {
    return (
      <Profiler id="App" onRender={(id, phase, actualDuration) => {
        console.log(`${id} (${phase}): ${actualDuration}ms`)
      }}>
        <ProfiledComponent />
      </Profiler>
    )
  }
}
```

### 2. Optimize Images
```tsx
// Use Next.js Image component
import Image from 'next/image'

function OptimizedImage({ src, alt }: { src: string; alt: string }) {
  return (
    <Image
      src={src}
      alt={alt}
      width={300}
      height={200}
      placeholder="blur"
      blurDataURL="data:image/jpeg;base64,..."
      loading="lazy"
      sizes="(max-width: 768px) 100vw, 50vw"
    />
  )
}
```

### 3. Use Proper Caching
```tsx
// API route with proper caching
export async function GET() {
  const data = await fetchData()
  
  return Response.json(data, {
    headers: {
      'Cache-Control': 'public, s-maxage=3600, stale-while-revalidate=86400'
    }
  })
}
```

## Common Performance Issues

### 1. Unnecessary Re-renders
```tsx
// ❌ Bad: Creating new objects on every render
function BadComponent({ items }: { items: Item[] }) {
  const processedItems = items.map(item => ({
    ...item,
    processed: true
  }))

  return (
    <div>
      {processedItems.map(item => (
        <ItemComponent key={item.id} item={item} />
      ))}
    </div>
  )
}

// ✅ Good: Memoize expensive operations
function GoodComponent({ items }: { items: Item[] }) {
  const processedItems = useMemo(() => 
    items.map(item => ({
      ...item,
      processed: true
    })), [items]
  )

  return (
    <div>
      {processedItems.map(item => (
        <ItemComponent key={item.id} item={item} />
      ))}
    </div>
  )
}
```

### 2. Large Bundle Sizes
```tsx
// ❌ Bad: Importing entire library
import _ from 'lodash'

// ✅ Good: Import only what you need
import { debounce } from 'lodash/debounce'
```

### 3. Blocking Resources
```tsx
// ❌ Bad: Blocking CSS
<link rel="stylesheet" href="/styles.css" />

// ✅ Good: Non-blocking CSS
<link rel="preload" href="/styles.css" as="style" onload="this.onload=null;this.rel='stylesheet'" />
```

## Key Takeaways

1. **Measure performance** before optimizing
2. **Use code splitting** for large applications
3. **Optimize images** and other assets
4. **Implement proper caching** strategies
5. **Monitor Core Web Vitals** for user experience
6. **Use React DevTools** for debugging

## Next Steps

- Practice performance optimization techniques
- Learn about monitoring and measurement
- Understand Core Web Vitals
- Move on to Lesson 3.1: Testing Strategies

## Resources

- [Next.js Performance](https://nextjs.org/docs/app/building-your-application/optimizing)
- [React Performance](https://react.dev/learn/render-and-commit)
- [Web Vitals](https://web.dev/vitals/)
- [Bundle Analyzer](https://www.npmjs.com/package/@next/bundle-analyzer)
- [React DevTools](https://react.dev/learn/react-developer-tools)

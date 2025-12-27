# Exercise 1.3: Data Fetching Patterns

## Objective

Build a comprehensive e-commerce application that demonstrates all data fetching patterns in Next.js, including SSG, SSR, ISR, and client-side fetching with proper caching strategies.

## Requirements

Create an e-commerce application with the following features:

### Pages and Features

1. **Product Catalog** (`/products`)
   - Product listing with filters
   - Search functionality
   - Category navigation
   - Pagination

2. **Product Detail** (`/products/[id]`)
   - Product information
   - Image gallery
   - Reviews and ratings
   - Related products
   - Add to cart functionality

3. **Shopping Cart** (`/cart`)
   - Cart items management
   - Quantity updates
   - Price calculations
   - Checkout process

4. **User Dashboard** (`/dashboard`)
   - Order history
   - Profile management
   - Wishlist
   - Recommendations

### Data Fetching Requirements

#### Static Generation (SSG)

- Product categories (rarely change)
- Static product information
- SEO-optimized product pages
- Sitemap generation

#### Server-Side Rendering (SSR)

- User-specific dashboard data
- Real-time inventory status
- Personalized recommendations
- Order history

#### Incremental Static Regeneration (ISR)

- Product listings (update when products change)
- Category pages (update when categories change)
- Search results (update when new products added)

#### Client-Side Fetching

- Shopping cart updates
- Real-time search suggestions
- User interactions
- Form submissions

## Technical Requirements

### Project Setup

```bash
npx create-next-app@latest ecommerce-app --typescript --tailwind --eslint --app
cd ecommerce-app
npm install @tanstack/react-query swr zustand
```

### File Structure

```
app/
├── layout.tsx
├── page.tsx
├── products/
│   ├── page.tsx
│   └── [id]/
│       └── page.tsx
├── cart/
│   └── page.tsx
├── dashboard/
│   └── page.tsx
├── api/
│   ├── products/
│   │   ├── route.ts
│   │   └── [id]/
│   │       └── route.ts
│   ├── cart/
│   │   └── route.ts
│   └── search/
│       └── route.ts
├── components/
│   ├── server/
│   │   ├── ProductList.tsx
│   │   ├── ProductDetail.tsx
│   │   ├── CategoryList.tsx
│   │   └── OrderHistory.tsx
│   ├── client/
│   │   ├── SearchBar.tsx
│   │   ├── CartItem.tsx
│   │   ├── ProductFilter.tsx
│   │   └── WishlistButton.tsx
│   └── shared/
│       ├── Header.tsx
│       ├── Footer.tsx
│       └── Layout.tsx
└── lib/
    ├── api.ts
    ├── types.ts
    ├── cache.ts
    └── utils.ts
```

## Implementation Requirements

### 1. Static Generation (SSG) Implementation

#### Product Categories (SSG)

```tsx
// app/components/server/CategoryList.tsx
interface Category {
  id: string
  name: string
  slug: string
  description: string
  productCount: number
}

interface CategoryListProps {
  categories: Category[]
}

export async function CategoryList({ categories }: CategoryListProps) {
  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      {categories.map(category => (
        <Link
          key={category.id}
          href={`/products?category=${category.slug}`}
          className="block p-6 border border-gray-200 rounded-lg hover:shadow-lg transition-shadow"
        >
          <h3 className="text-xl font-semibold mb-2">{category.name}</h3>
          <p className="text-gray-600 mb-4">{category.description}</p>
          <p className="text-sm text-blue-600">
            {category.productCount} products
          </p>
        </Link>
      ))}
    </div>
  )
}

// app/categories/page.tsx
import { CategoryList } from '@/components/server/CategoryList'
import { getCategories } from '@/lib/api'

export default async function CategoriesPage() {
  const categories = await getCategories()

  return (
    <div className="max-w-6xl mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-8">Product Categories</h1>
      <CategoryList categories={categories} />
    </div>
  )
}

// Generate static params for category pages
export async function generateStaticParams() {
  const categories = await getCategories()
  
  return categories.map(category => ({
    slug: category.slug
  }))
}
```

#### Product Detail (SSG)

```tsx
// app/products/[id]/page.tsx
import { ProductDetail } from '@/components/server/ProductDetail'
import { getProduct, getRelatedProducts } from '@/lib/api'
import { notFound } from 'next/navigation'

interface ProductPageProps {
  params: { id: string }
}

export default async function ProductPage({ params }: ProductPageProps) {
  const [product, relatedProducts] = await Promise.all([
    getProduct(params.id),
    getRelatedProducts(params.id)
  ])

  if (!product) {
    notFound()
  }

  return (
    <div className="max-w-6xl mx-auto px-4 py-8">
      <ProductDetail product={product} />
      <RelatedProducts products={relatedProducts} />
    </div>
  )
}

// Generate static params for all products
export async function generateStaticParams() {
  const products = await getProducts()
  
  return products.map(product => ({
    id: product.id
  }))
}

// Generate metadata for SEO
export async function generateMetadata({ params }: { params: { id: string } }) {
  const product = await getProduct(params.id)
  
  return {
    title: product?.name,
    description: product?.description,
    openGraph: {
      title: product?.name,
      description: product?.description,
      images: [product?.image],
    },
  }
}
```

### 2. Server-Side Rendering (SSR) Implementation

#### User Dashboard (SSR)

```tsx
// app/dashboard/page.tsx
import { OrderHistory } from '@/components/server/OrderHistory'
import { UserProfile } from '@/components/server/UserProfile'
import { getDashboardData } from '@/lib/api'
import { redirect } from 'next/navigation'

export default async function DashboardPage() {
  const session = await getServerSession()
  
  if (!session) {
    redirect('/login')
  }

  const dashboardData = await getDashboardData(session.user.id)

  return (
    <div className="max-w-6xl mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-8">Dashboard</h1>
      
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div className="lg:col-span-2">
          <OrderHistory orders={dashboardData.orders} />
        </div>
        <div>
          <UserProfile user={dashboardData.user} />
        </div>
      </div>
    </div>
  )
}
```

#### Real-time Inventory (SSR)

```tsx
// app/components/server/ProductInventory.tsx
interface ProductInventoryProps {
  productId: string
}

export async function ProductInventory({ productId }: ProductInventoryProps) {
  const inventory = await getInventory(productId)
  
  return (
    <div className="mb-4">
      <div className="flex items-center space-x-2">
        <span className="text-sm text-gray-600">Stock:</span>
        <span className={`text-sm font-semibold ${
          inventory.quantity > 0 ? 'text-green-600' : 'text-red-600'
        }`}>
          {inventory.quantity > 0 ? `${inventory.quantity} in stock` : 'Out of stock'}
        </span>
      </div>
      
      {inventory.quantity > 0 && inventory.quantity < 10 && (
        <p className="text-sm text-orange-600">
          Only {inventory.quantity} left in stock!
        </p>
      )}
    </div>
  )
}
```

### 3. Incremental Static Regeneration (ISR) Implementation

#### Product Listings (ISR)

```tsx
// app/products/page.tsx
import { ProductList } from '@/components/server/ProductList'
import { ProductFilter } from '@/components/client/ProductFilter'
import { getProducts } from '@/lib/api'

interface ProductsPageProps {
  searchParams: { [key: string]: string | string[] | undefined }
}

export default async function ProductsPage({ searchParams }: ProductsPageProps) {
  const { category, search, page = '1' } = searchParams
  
  const products = await getProducts({
    category: category as string,
    search: search as string,
    page: parseInt(page as string)
  })

  return (
    <div className="max-w-6xl mx-auto px-4 py-8">
      <div className="flex flex-col lg:flex-row gap-8">
        <div className="lg:w-1/4">
          <ProductFilter />
        </div>
        <div className="lg:w-3/4">
          <ProductList products={products} />
        </div>
      </div>
    </div>
  )
}

// ISR configuration
export const revalidate = 3600 // Revalidate every hour
```

#### Category Pages (ISR)

```tsx
// app/categories/[slug]/page.tsx
import { ProductList } from '@/components/server/ProductList'
import { getCategoryProducts } from '@/lib/api'

interface CategoryPageProps {
  params: { slug: string }
  searchParams: { [key: string]: string | string[] | undefined }
}

export default async function CategoryPage({ params, searchParams }: CategoryPageProps) {
  const { page = '1' } = searchParams
  
  const products = await getCategoryProducts(params.slug, {
    page: parseInt(page as string)
  })

  return (
    <div className="max-w-6xl mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-8 capitalize">
        {params.slug.replace('-', ' ')}
      </h1>
      <ProductList products={products} />
    </div>
  )
}

// ISR with on-demand revalidation
export const revalidate = 1800 // Revalidate every 30 minutes
```

### 4. Client-Side Fetching Implementation

#### Shopping Cart (Client-Side)

```tsx
'use client'
// app/components/client/CartItem.tsx
import { useCart } from '@/hooks/useCart'
import { useState } from 'react'

interface CartItemProps {
  item: {
    id: string
    name: string
    price: number
    quantity: number
    image: string
  }
}

export function CartItem({ item }: CartItemProps) {
  const { updateQuantity, removeItem } = useCart()
  const [isUpdating, setIsUpdating] = useState(false)

  const handleQuantityChange = async (newQuantity: number) => {
    if (newQuantity < 1) return
    
    setIsUpdating(true)
    try {
      await updateQuantity(item.id, newQuantity)
    } catch (error) {
      console.error('Failed to update quantity:', error)
    } finally {
      setIsUpdating(false)
    }
  }

  const handleRemove = async () => {
    setIsUpdating(true)
    try {
      await removeItem(item.id)
    } catch (error) {
      console.error('Failed to remove item:', error)
    } finally {
      setIsUpdating(false)
    }
  }

  return (
    <div className="flex items-center space-x-4 p-4 border border-gray-200 rounded-lg">
      <img
        src={item.image}
        alt={item.name}
        className="w-16 h-16 object-cover rounded"
      />
      
      <div className="flex-1">
        <h3 className="font-semibold">{item.name}</h3>
        <p className="text-gray-600">${item.price}</p>
      </div>
      
      <div className="flex items-center space-x-2">
        <button
          onClick={() => handleQuantityChange(item.quantity - 1)}
          disabled={isUpdating}
          className="px-2 py-1 border border-gray-300 rounded disabled:opacity-50"
        >
          -
        </button>
        <span className="px-3 py-1 border border-gray-300 rounded">
          {item.quantity}
        </span>
        <button
          onClick={() => handleQuantityChange(item.quantity + 1)}
          disabled={isUpdating}
          className="px-2 py-1 border border-gray-300 rounded disabled:opacity-50"
        >
          +
        </button>
      </div>
      
      <div className="text-right">
        <p className="font-semibold">${(item.price * item.quantity).toFixed(2)}</p>
        <button
          onClick={handleRemove}
          disabled={isUpdating}
          className="text-red-600 hover:text-red-800 text-sm"
        >
          Remove
        </button>
      </div>
    </div>
  )
}
```

#### Real-time Search (Client-Side)

```tsx
'use client'
// app/components/client/SearchBar.tsx
import { useState, useEffect, useRef } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useRouter } from 'next/navigation'

interface SearchSuggestion {
  id: string
  name: string
  type: 'product' | 'category'
  image?: string
}

export function SearchBar() {
  const [query, setQuery] = useState('')
  const [isOpen, setIsOpen] = useState(false)
  const router = useRouter()
  const inputRef = useRef<HTMLInputElement>(null)

  const { data: suggestions, isLoading } = useQuery({
    queryKey: ['search', query],
    queryFn: () => searchProducts(query),
    enabled: query.length > 2,
    staleTime: 5 * 60 * 1000, // 5 minutes
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (query.trim()) {
      router.push(`/products?search=${encodeURIComponent(query)}`)
      setIsOpen(false)
    }
  }

  const handleSuggestionClick = (suggestion: SearchSuggestion) => {
    setQuery(suggestion.name)
    setIsOpen(false)
    
    if (suggestion.type === 'product') {
      router.push(`/products/${suggestion.id}`)
    } else {
      router.push(`/products?category=${suggestion.id}`)
    }
  }

  return (
    <div className="relative">
      <form onSubmit={handleSubmit} className="flex">
        <input
          ref={inputRef}
          type="text"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onFocus={() => setIsOpen(true)}
          onBlur={() => setTimeout(() => setIsOpen(false), 200)}
          placeholder="Search products..."
          className="w-full px-4 py-2 border border-gray-300 rounded-l-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
        <button
          type="submit"
          className="px-4 py-2 bg-blue-500 text-white rounded-r-lg hover:bg-blue-600"
        >
          Search
        </button>
      </form>
      
      {isOpen && query.length > 2 && (
        <div className="absolute top-full left-0 right-0 bg-white border border-gray-300 rounded-lg shadow-lg z-10">
          {isLoading ? (
            <div className="p-4 text-center">Loading...</div>
          ) : suggestions?.length > 0 ? (
            suggestions.map(suggestion => (
              <button
                key={suggestion.id}
                onClick={() => handleSuggestionClick(suggestion)}
                className="w-full px-4 py-2 text-left hover:bg-gray-100 flex items-center space-x-2"
              >
                {suggestion.image && (
                  <img
                    src={suggestion.image}
                    alt={suggestion.name}
                    className="w-8 h-8 object-cover rounded"
                  />
                )}
                <span>{suggestion.name}</span>
                <span className="text-sm text-gray-500 ml-auto">
                  {suggestion.type}
                </span>
              </button>
            ))
          ) : (
            <div className="p-4 text-gray-500">No results found</div>
          )}
        </div>
      )}
    </div>
  )
}
```

### 5. Caching Strategies Implementation

#### API Route Caching

```tsx
// app/api/products/route.ts
import { NextRequest } from 'next/server'

export async function GET(request: NextRequest) {
  const { searchParams } = new URL(request.url)
  const category = searchParams.get('category')
  const search = searchParams.get('search')
  const page = searchParams.get('page') || '1'

  const products = await getProducts({
    category,
    search,
    page: parseInt(page)
  })

  return Response.json(products, {
    headers: {
      'Cache-Control': 'public, s-maxage=3600, stale-while-revalidate=86400'
    }
  })
}

// app/api/products/[id]/route.ts
export async function GET(
  request: NextRequest,
  { params }: { params: { id: string } }
) {
  const product = await getProduct(params.id)
  
  if (!product) {
    return Response.json({ error: 'Product not found' }, { status: 404 })
  }

  return Response.json(product, {
    headers: {
      'Cache-Control': 'public, s-maxage=1800, stale-while-revalidate=3600'
    }
  })
}
```

#### Client-Side Caching

```tsx
// lib/hooks/useCart.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'

export function useCart() {
  const queryClient = useQueryClient()

  const { data: cart, isLoading } = useQuery({
    queryKey: ['cart'],
    queryFn: () => fetch('/api/cart').then(res => res.json()),
    staleTime: 5 * 60 * 1000, // 5 minutes
  })

  const updateQuantityMutation = useMutation({
    mutationFn: ({ itemId, quantity }: { itemId: string; quantity: number }) =>
      fetch('/api/cart', {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ itemId, quantity })
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['cart'] })
    }
  })

  const removeItemMutation = useMutation({
    mutationFn: (itemId: string) =>
      fetch('/api/cart', {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ itemId })
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['cart'] })
    }
  })

  return {
    cart,
    isLoading,
    updateQuantity: (itemId: string, quantity: number) =>
      updateQuantityMutation.mutate({ itemId, quantity }),
    removeItem: (itemId: string) => removeItemMutation.mutate(itemId)
  }
}
```

## Evaluation Criteria

### Data Fetching Patterns (30 points)

- [ ] SSG implementation for static content
- [ ] SSR implementation for dynamic content
- [ ] ISR implementation for semi-dynamic content
- [ ] Client-side fetching for user interactions

### Caching Strategies (25 points)

- [ ] Appropriate cache headers
- [ ] Client-side caching with React Query
- [ ] Cache invalidation strategies
- [ ] Performance optimization

### Component Architecture (20 points)

- [ ] Proper Server/Client component separation
- [ ] Reusable components
- [ ] Clean code structure
- [ ] TypeScript implementation

### User Experience (15 points)

- [ ] Loading states
- [ ] Error handling
- [ ] Responsive design
- [ ] Accessibility

### Performance (10 points)

- [ ] Bundle size optimization
- [ ] Image optimization
- [ ] Code splitting
- [ ] Core Web Vitals

## Tips for Success

### 1. Choose the Right Pattern

- **SSG** for product details and categories
- **SSR** for user-specific data
- **ISR** for product listings
- **Client-side** for cart and search

### 2. Implement Proper Caching

- Use appropriate cache headers
- Implement client-side caching
- Handle cache invalidation
- Monitor cache performance

### 3. Optimize Performance

- Minimize JavaScript bundle
- Optimize images
- Use code splitting
- Monitor Core Web Vitals

### 4. Handle Edge Cases

- Implement error boundaries
- Handle loading states
- Provide fallback UI
- Test with slow networks

## Common Mistakes to Avoid

1. **Wrong data fetching pattern** - Choose appropriate pattern for use case
2. **Not implementing caching** - Always implement proper caching
3. **Poor error handling** - Handle all error scenarios
4. **Not optimizing performance** - Monitor and optimize performance
5. **Ignoring accessibility** - Test with screen readers

## Submission Requirements

Submit your work as:

1. **Working application** with all features functional
2. **Git repository** with commit history
3. **README.md** with setup instructions
4. **Performance analysis** with optimization notes
5. **Caching strategy documentation**

## Next Steps

After completing this exercise:

1. Deploy your application
2. Monitor performance metrics
3. Optimize based on real usage
4. Move on to Lesson 2.1: Advanced Hooks

## Resources

- [Next.js Data Fetching](https://nextjs.org/docs/app/building-your-application/data-fetching)
- [Next.js Caching](https://nextjs.org/docs/app/building-your-application/caching)
- [React Query](https://tanstack.com/query/latest)
- [SWR](https://swr.vercel.app/)
- [Next.js Performance](https://nextjs.org/docs/app/building-your-application/optimizing)

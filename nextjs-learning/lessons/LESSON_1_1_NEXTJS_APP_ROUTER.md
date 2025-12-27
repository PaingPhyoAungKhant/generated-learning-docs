# Lesson 1.1: Next.js App Router & File-based Routing

## Learning Objectives

By the end of this lesson, you will understand:

- How Next.js App Router works
- File-based routing system for education websites
- Server vs Client Components for LMS applications
- Layout and page structure for educational platforms
- Navigation patterns for learning management systems

## What is the App Router?

The App Router is Next.js 13+ routing system that uses the `app/` directory structure. It provides:

- **Server Components** by default
- **Nested layouts** and loading states
- **Streaming** and **Suspense** support
- **File-based routing** with special files

## File-based Routing

### Basic Structure for Education Platform

```
app/
├── layout.tsx          # Root layout
├── page.tsx           # Public home page (/)
├── courses/
│   ├── page.tsx       # Course catalog (/courses)
│   └── [slug]/
│       └── page.tsx   # Individual course (/courses/[slug])
├── lessons/
│   └── [id]/
│       └── page.tsx   # Lesson content (/lessons/[id])
├── dashboard/
│   ├── layout.tsx     # LMS dashboard layout
│   ├── page.tsx       # Dashboard overview
│   ├── courses/
│   │   └── page.tsx   # Student courses (/dashboard/courses)
│   ├── progress/
│   │   └── page.tsx   # Learning progress (/dashboard/progress)
│   └── profile/
│       └── page.tsx   # User profile (/dashboard/profile)
└── admin/
    ├── layout.tsx     # Admin layout
    ├── page.tsx       # Admin dashboard
    ├── courses/
    │   └── page.tsx   # Course management (/admin/courses)
    └── users/
        └── page.tsx   # User management (/admin/users)
```

### Special Files

| File | Purpose | Example |
|------|---------|---------|
| `layout.tsx` | Shared UI for a segment | Root layout, dashboard layout |
| `page.tsx` | Unique UI of a route | Home page, about page |
| `loading.tsx` | Loading UI | Loading spinner, skeleton |
| `error.tsx` | Error UI | Error boundary, fallback |
| `not-found.tsx` | 404 UI | Custom 404 page |
| `route.ts` | API route | API endpoints |

## Creating Your First App

### 1. Project Setup

```bash
npx create-next-app@latest education-platform --typescript --tailwind --eslint --app
cd education-platform
npm run dev
```

### 2. Root Layout (`app/layout.tsx`)

```tsx
import type { Metadata } from 'next'
import { Inter } from 'next/font/google'
import './globals.css'
import { Header } from '@/components/Header'
import { Footer } from '@/components/Footer'

const inter = Inter({ subsets: ['latin'] })

export const metadata: Metadata = {
  title: 'LearnHub - Online Learning Platform',
  description: 'Master new skills with our comprehensive online courses and interactive learning platform.',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="en">
      <body className={inter.className}>
        <Header />
        <main>{children}</main>
        <Footer />
      </body>
    </html>
  )
}
```

### 3. Home Page (`app/page.tsx`)

```tsx
import { Hero } from '@/components/Hero'
import { FeaturedCourses } from '@/components/FeaturedCourses'
import { Stats } from '@/components/Stats'
import { Testimonials } from '@/components/Testimonials'

export default function Home() {
  return (
    <div>
      <Hero />
      <Stats />
      <FeaturedCourses />
      <Testimonials />
    </div>
  )
}
```

### 4. Course Catalog Page (`app/courses/page.tsx`)

```tsx
import { CourseGrid } from '@/components/CourseGrid'
import { CourseFilters } from '@/components/CourseFilters'
import { CourseSearch } from '@/components/CourseSearch'

export default function CoursesPage() {
  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-8">Course Catalog</h1>
      <CourseSearch />
      <div className="flex gap-8">
        <aside className="w-1/4">
          <CourseFilters />
        </aside>
        <main className="flex-1">
          <CourseGrid />
        </main>
      </div>
    </div>
  )
}
```

## Server vs Client Components

### Server Components (Default)

- Run on the server
- Can access databases and APIs directly
- Cannot use browser APIs or event handlers
- Better for SEO and performance

```tsx
// app/courses/page.tsx - Server Component
async function CoursesPage() {
  // This runs on the server
  const courses = await fetch('https://api.learnhub.com/courses')
    .then(res => res.json())

  return (
    <div>
      <h1>Available Courses</h1>
      {courses.map(course => (
        <article key={course.id}>
          <h2>{course.title}</h2>
          <p>{course.description}</p>
          <span>Instructor: {course.instructor}</span>
          <span>Duration: {course.duration}</span>
        </article>
      ))}
    </div>
  )
}
```

### Client Components

- Run in the browser
- Can use hooks, event handlers, and browser APIs
- Must be marked with `'use client'`

```tsx
'use client'

import { useState } from 'react'

export default function CourseEnrollment() {
  const [isEnrolled, setIsEnrolled] = useState(false)
  const [isLoading, setIsLoading] = useState(false)

  const handleEnroll = async () => {
    setIsLoading(true)
    // Handle enrollment logic
    await enrollInCourse()
    setIsEnrolled(true)
    setIsLoading(false)
  }

  return (
    <div>
      <p>Enrollment Status: {isEnrolled ? 'Enrolled' : 'Not Enrolled'}</p>
      <button 
        onClick={handleEnroll}
        disabled={isLoading || isEnrolled}
      >
        {isLoading ? 'Enrolling...' : 'Enroll in Course'}
      </button>
    </div>
  )
}
```

## Layouts and Nested Routes

### Nested Layout Example

```tsx
// app/dashboard/layout.tsx
import { DashboardSidebar } from '@/components/DashboardSidebar'
import { DashboardHeader } from '@/components/DashboardHeader'

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <div className="dashboard-layout">
      <DashboardSidebar />
      <div className="dashboard-content">
        <DashboardHeader />
        <main>{children}</main>
      </div>
    </div>
  )
}
```

### Loading States

```tsx
// app/dashboard/loading.tsx
export default function Loading() {
  return (
    <div className="flex items-center justify-center">
      <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-gray-900"></div>
    </div>
  )
}
```

### Error Handling

```tsx
// app/dashboard/error.tsx
'use client'

export default function Error({
  error,
  reset,
}: {
  error: Error & { digest?: string }
  reset: () => void
}) {
  return (
    <div>
      <h2>Something went wrong!</h2>
      <button onClick={() => reset()}>
        Try again
      </button>
    </div>
  )
}
```

## Dynamic Routes

### Single Dynamic Segment

```tsx
// app/courses/[slug]/page.tsx
interface CoursePageProps {
  params: { slug: string }
}

export default async function CoursePage({ params }: CoursePageProps) {
  const course = await fetch(`https://api.learnhub.com/courses/${params.slug}`)
    .then(res => res.json())

  return (
    <article>
      <h1>{course.title}</h1>
      <p>{course.description}</p>
      <div className="course-meta">
        <span>Instructor: {course.instructor}</span>
        <span>Duration: {course.duration}</span>
        <span>Level: {course.level}</span>
      </div>
      <div dangerouslySetInnerHTML={{ __html: course.content }} />
    </article>
  )
}
```

### Multiple Dynamic Segments

```tsx
// app/lessons/[...slug]/page.tsx
interface LessonPageProps {
  params: { slug: string[] }
}

export default function LessonPage({ params }: LessonPageProps) {
  const path = params.slug.join('/')
  
  return (
    <div>
      <h1>Lesson: {path}</h1>
      {/* Render lesson content based on path */}
    </div>
  )
}
```

## Navigation

### Using Next.js Link

```tsx
import Link from 'next/link'

export default function Navigation() {
  return (
    <nav>
      <Link href="/">Home</Link>
      <Link href="/courses">Courses</Link>
      <Link href="/dashboard">Dashboard</Link>
      <Link href="/about">About</Link>
    </nav>
  )
}
```

### Programmatic Navigation

```tsx
'use client'

import { useRouter } from 'next/navigation'

export default function CourseEnrollmentForm() {
  const router = useRouter()

  const handleEnroll = async (courseId: string) => {
    // Handle enrollment logic
    await enrollInCourse(courseId)
    router.push('/dashboard/courses')
  }

  return (
    <form onSubmit={(e) => {
      e.preventDefault()
      handleEnroll('course-id')
    }}>
      {/* Enrollment form fields */}
    </form>
  )
}
```

## Metadata and SEO

### Static Metadata

```tsx
// app/courses/page.tsx
import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Course Catalog - LearnHub',
  description: 'Browse our comprehensive collection of online courses and start your learning journey today.',
  keywords: ['courses', 'online learning', 'education', 'skills'],
}

export default function Courses() {
  return <div>Course catalog content</div>
}
```

### Dynamic Metadata

```tsx
// app/courses/[slug]/page.tsx
import type { Metadata } from 'next'

interface CoursePageProps {
  params: { slug: string }
}

export async function generateMetadata({ params }: CoursePageProps): Promise<Metadata> {
  const course = await fetch(`https://api.learnhub.com/courses/${params.slug}`)
    .then(res => res.json())

  return {
    title: `${course.title} - LearnHub`,
    description: course.description,
    keywords: course.tags,
  }
}
```

## Best Practices

### 1. Component Organization

```
app/
├── components/          # Shared components
│   ├── ui/             # Basic UI components
│   ├── course/         # Course-specific components
│   ├── dashboard/      # Dashboard components
│   └── layout/         # Layout components
├── lib/                # Utility functions
├── styles/             # Global styles
└── (routes)/           # Route groups
    ├── (public)/       # Public pages
    ├── (dashboard)/    # Dashboard pages
    └── (admin)/        # Admin pages
```

### 2. Server Component Patterns

```tsx
// Good: Server Component with data fetching
async function CourseDetails({ courseId }: { courseId: string }) {
  const course = await getCourse(courseId)
  
  return (
    <div>
      <h1>{course.title}</h1>
      <p>{course.description}</p>
      <span>Instructor: {course.instructor}</span>
    </div>
  )
}
```

### 3. Client Component Patterns

```tsx
'use client'

// Good: Client Component with interactivity
export function EnrollButton({ courseId }: { courseId: string }) {
  const [isLoading, setIsLoading] = useState(false)
  const [isEnrolled, setIsEnrolled] = useState(false)

  const handleEnroll = async () => {
    setIsLoading(true)
    await enrollInCourse(courseId)
    setIsEnrolled(true)
    setIsLoading(false)
  }

  return (
    <button 
      onClick={handleEnroll} 
      disabled={isLoading || isEnrolled}
      className="enroll-button"
    >
      {isLoading ? 'Enrolling...' : isEnrolled ? 'Enrolled' : 'Enroll Now'}
    </button>
  )
}
```

## Key Takeaways

1. **App Router uses file-based routing** - File structure determines routes
2. **Server Components are default** - Use for data fetching and SEO
3. **Client Components for interactivity** - Use for hooks and event handlers
4. **Layouts provide shared UI** - Use for common page elements
5. **Special files handle edge cases** - loading.tsx, error.tsx, not-found.tsx

## Next Steps

- Practice creating different route structures
- Experiment with Server and Client Components
- Learn about data fetching patterns
- Move on to Lesson 1.2: Server Components vs Client Components

## Resources

- [Next.js App Router Documentation](https://nextjs.org/docs/app)
- [Next.js Examples](https://github.com/vercel/next.js/tree/canary/examples)
- [React Server Components](https://react.dev/blog/2023/03/22/react-labs-what-we-have-been-working-on-march-2023)

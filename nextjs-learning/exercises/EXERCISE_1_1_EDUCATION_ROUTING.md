# Exercise 1.1: Education Platform Routing with Next.js App Router

## Objective

Create a multi-page Next.js application using the App Router to understand file-based routing and component structure for education platforms.

## Requirements

Build an education platform website with the following pages and features:

### Pages to Create

1. **Home Page** (`/`)
   - Hero section with platform introduction
   - Featured courses
   - Call-to-action buttons

2. **About Page** (`/about`)
   - Platform mission and vision
   - Teaching methodology
   - Instructor profiles

3. **Courses Page** (`/courses`)
   - Course catalog
   - Course categories
   - Search and filter options

4. **Course Detail Page** (`/courses/[slug]`)
   - Individual course information
   - Course curriculum
   - Enrollment options

5. **Lessons Page** (`/lessons/[id]`)
   - Lesson content
   - Video player
   - Progress tracking

### Dashboard Routes

6. **Dashboard Home** (`/dashboard`)
   - Student overview
   - Recent courses
   - Learning progress

7. **My Courses** (`/dashboard/courses`)
   - Enrolled courses
   - Course progress
   - Continue learning buttons

8. **Profile Page** (`/dashboard/profile`)
   - User profile information
   - Learning statistics
   - Achievement badges

## Technical Requirements

### Project Setup

```bash
npx create-next-app@latest education-platform --typescript --tailwind --eslint --app
cd education-platform
npm install
```

### File Structure

Create this exact file structure:

```
app/
├── layout.tsx              # Root layout
├── page.tsx               # Home page
├── about/
│   └── page.tsx           # About page
├── courses/
│   ├── page.tsx           # Course catalog
│   └── [slug]/
│       └── page.tsx       # Course detail
├── lessons/
│   └── [id]/
│       └── page.tsx       # Lesson content
├── dashboard/
│   ├── layout.tsx         # Dashboard layout
│   ├── page.tsx           # Dashboard home
│   ├── courses/
│   │   └── page.tsx       # My courses
│   └── profile/
│       └── page.tsx       # User profile
├── components/
│   ├── Header.tsx         # Navigation header
│   ├── Footer.tsx         # Site footer
│   ├── Hero.tsx           # Hero section
│   ├── CourseCard.tsx     # Course card component
│   ├── DashboardSidebar.tsx # Dashboard navigation
│   └── LessonPlayer.tsx   # Video lesson player
└── lib/
    └── utils.ts           # Utility functions
```

## Implementation Guide

### 1. Root Layout (`app/layout.tsx`)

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

### 2. Home Page (`app/page.tsx`)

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

### 3. Course Catalog (`app/courses/page.tsx`)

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

### 4. Course Detail Page (`app/courses/[slug]/page.tsx`)

```tsx
import { CourseDetails } from '@/components/CourseDetails'
import { CourseCurriculum } from '@/components/CourseCurriculum'
import { EnrollButton } from '@/components/EnrollButton'
import { notFound } from 'next/navigation'

interface CoursePageProps {
  params: { slug: string }
}

export default async function CoursePage({ params }: CoursePageProps) {
  const course = await getCourse(params.slug)
  
  if (!course) {
    notFound()
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <CourseDetails course={course} />
      <CourseCurriculum course={course} />
      <EnrollButton courseId={course.id} />
    </div>
  )
}

async function getCourse(slug: string) {
  // Fetch course data from API
  const response = await fetch(`https://api.learnhub.com/courses/${slug}`)
  if (!response.ok) return null
  return response.json()
}
```

### 5. Lesson Page (`app/lessons/[id]/page.tsx`)

```tsx
import { LessonPlayer } from '@/components/LessonPlayer'
import { LessonContent } from '@/components/LessonContent'
import { LessonNavigation } from '@/components/LessonNavigation'

interface LessonPageProps {
  params: { id: string }
}

export default async function LessonPage({ params }: LessonPageProps) {
  const lesson = await getLesson(params.id)
  
  if (!lesson) {
    notFound()
  }

  return (
    <div className="lesson-container">
      <LessonPlayer lesson={lesson} />
      <div className="lesson-content">
        <LessonContent lesson={lesson} />
        <LessonNavigation lesson={lesson} />
      </div>
    </div>
  )
}

async function getLesson(id: string) {
  const response = await fetch(`https://api.learnhub.com/lessons/${id}`)
  if (!response.ok) return null
  return response.json()
}
```

### 6. Dashboard Layout (`app/dashboard/layout.tsx`)

```tsx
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

### 7. Dashboard Home (`app/dashboard/page.tsx`)

```tsx
import { DashboardStats } from '@/components/DashboardStats'
import { RecentCourses } from '@/components/RecentCourses'
import { LearningProgress } from '@/components/LearningProgress'

export default function DashboardPage() {
  return (
    <div className="dashboard-home">
      <h1 className="text-2xl font-bold mb-6">Dashboard</h1>
      <DashboardStats />
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <RecentCourses />
        <LearningProgress />
      </div>
    </div>
  )
}
```

### 8. My Courses (`app/dashboard/courses/page.tsx`)

```tsx
import { EnrolledCourses } from '@/components/EnrolledCourses'
import { CourseProgress } from '@/components/CourseProgress'

export default function MyCoursesPage() {
  return (
    <div className="my-courses">
      <h1 className="text-2xl font-bold mb-6">My Courses</h1>
      <EnrolledCourses />
      <CourseProgress />
    </div>
  )
}
```

### 9. User Profile (`app/dashboard/profile/page.tsx`)

```tsx
import { UserProfile } from '@/components/UserProfile'
import { LearningStats } from '@/components/LearningStats'
import { AchievementBadges } from '@/components/AchievementBadges'

export default function ProfilePage() {
  return (
    <div className="profile-page">
      <h1 className="text-2xl font-bold mb-6">Profile</h1>
      <UserProfile />
      <LearningStats />
      <AchievementBadges />
    </div>
  )
}
```

## Component Implementation

### Header Component (`components/Header.tsx`)

```tsx
import Link from 'next/link'

export function Header() {
  return (
    <header className="bg-white shadow-sm">
      <div className="container mx-auto px-4 py-4">
        <nav className="flex items-center justify-between">
          <Link href="/" className="text-2xl font-bold text-blue-600">
            LearnHub
          </Link>
          <div className="flex space-x-6">
            <Link href="/courses" className="hover:text-blue-600">
              Courses
            </Link>
            <Link href="/about" className="hover:text-blue-600">
              About
            </Link>
            <Link href="/dashboard" className="hover:text-blue-600">
              Dashboard
            </Link>
          </div>
        </nav>
      </div>
    </header>
  )
}
```

### Course Card Component (`components/CourseCard.tsx`)

```tsx
import Link from 'next/link'
import Image from 'next/image'

interface CourseCardProps {
  course: {
    id: string
    title: string
    description: string
    instructor: string
    duration: string
    level: string
    image: string
    price: number
  }
}

export function CourseCard({ course }: CourseCardProps) {
  return (
    <div className="bg-white rounded-lg shadow-md overflow-hidden">
      <Image
        src={course.image}
        alt={course.title}
        width={300}
        height={200}
        className="w-full h-48 object-cover"
      />
      <div className="p-4">
        <h3 className="text-lg font-semibold mb-2">{course.title}</h3>
        <p className="text-gray-600 mb-2">{course.description}</p>
        <div className="flex justify-between items-center mb-2">
          <span className="text-sm text-gray-500">{course.instructor}</span>
          <span className="text-sm text-gray-500">{course.duration}</span>
        </div>
        <div className="flex justify-between items-center">
          <span className="text-sm bg-blue-100 text-blue-800 px-2 py-1 rounded">
            {course.level}
          </span>
          <span className="text-lg font-bold text-green-600">
            ${course.price}
          </span>
        </div>
        <Link
          href={`/courses/${course.id}`}
          className="block w-full mt-4 bg-blue-600 text-white text-center py-2 rounded hover:bg-blue-700"
        >
          View Course
        </Link>
      </div>
    </div>
  )
}
```

### Dashboard Sidebar (`components/DashboardSidebar.tsx`)

```tsx
import Link from 'next/link'
import { usePathname } from 'next/navigation'

export function DashboardSidebar() {
  const pathname = usePathname()

  const navItems = [
    { href: '/dashboard', label: 'Overview', icon: '📊' },
    { href: '/dashboard/courses', label: 'My Courses', icon: '📚' },
    { href: '/dashboard/progress', label: 'Progress', icon: '📈' },
    { href: '/dashboard/profile', label: 'Profile', icon: '👤' },
  ]

  return (
    <aside className="w-64 bg-gray-50 p-4">
      <h2 className="text-lg font-semibold mb-4">Dashboard</h2>
      <nav>
        {navItems.map((item) => (
          <Link
            key={item.href}
            href={item.href}
            className={`flex items-center space-x-2 p-2 rounded ${
              pathname === item.href
                ? 'bg-blue-100 text-blue-600'
                : 'hover:bg-gray-100'
            }`}
          >
            <span>{item.icon}</span>
            <span>{item.label}</span>
          </Link>
        ))}
      </nav>
    </aside>
  )
}
```

## Styling with Tailwind CSS

### Global Styles (`app/globals.css`)

```css
@tailwind base;
@tailwind components;
@tailwind utilities;

.dashboard-layout {
  @apply min-h-screen bg-gray-50;
}

.dashboard-content {
  @apply flex-1 p-6;
}

.lesson-container {
  @apply max-w-6xl mx-auto px-4 py-8;
}

.course-card {
  @apply bg-white rounded-lg shadow-md overflow-hidden hover:shadow-lg transition-shadow;
}

.enroll-button {
  @apply bg-blue-600 text-white px-6 py-2 rounded hover:bg-blue-700 disabled:opacity-50;
}
```

## Navigation Patterns

### Using Next.js Link

```tsx
import Link from 'next/link'

// Static navigation
<Link href="/courses">Courses</Link>

// Dynamic navigation
<Link href={`/courses/${course.slug}`}>View Course</Link>

// With styling
<Link 
  href="/dashboard" 
  className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700"
>
  Go to Dashboard
</Link>
```

### Programmatic Navigation

```tsx
'use client'
import { useRouter } from 'next/navigation'

export function EnrollButton({ courseId }: { courseId: string }) {
  const router = useRouter()

  const handleEnroll = async () => {
    // Handle enrollment logic
    await enrollInCourse(courseId)
    router.push('/dashboard/courses')
  }

  return (
    <button onClick={handleEnroll}>
      Enroll Now
    </button>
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
```

### Dynamic Metadata

```tsx
// app/courses/[slug]/page.tsx
export async function generateMetadata({ params }: { params: { slug: string } }) {
  const course = await getCourse(params.slug)
  
  return {
    title: `${course.title} - LearnHub`,
    description: course.description,
    keywords: course.tags,
  }
}
```

## Evaluation Criteria

### File Structure (25 points)
- [ ] Correct file structure created
- [ ] All required pages implemented
- [ ] Proper component organization
- [ ] TypeScript implementation

### Routing (25 points)
- [ ] Static routes working
- [ ] Dynamic routes implemented
- [ ] Nested layouts functional
- [ ] Navigation working properly

### Components (25 points)
- [ ] Header and Footer components
- [ ] Course-related components
- [ ] Dashboard components
- [ ] Responsive design

### Functionality (25 points)
- [ ] All pages accessible
- [ ] Navigation working
- [ ] Dynamic content loading
- [ ] Proper error handling

## Tips for Success

### 1. Start with File Structure
- Create all required directories first
- Implement basic page components
- Add navigation between pages

### 2. Focus on Education Context
- Use education-specific terminology
- Implement course and lesson structures
- Add learning progress tracking

### 3. Test Navigation
- Test all static routes
- Test dynamic routes with different parameters
- Test nested layouts

### 4. Style Consistently
- Use Tailwind CSS classes
- Maintain consistent design
- Ensure responsive design

## Common Mistakes to Avoid

1. **Wrong file structure** - Follow the exact structure provided
2. **Missing dynamic routes** - Implement [slug] and [id] routes
3. **Poor component organization** - Keep components in proper directories
4. **Not testing navigation** - Test all routes thoroughly
5. **Ignoring responsive design** - Use Tailwind responsive classes

## Submission Requirements

Submit your work as:

1. **Working application** with all routes functional
2. **Git repository** with commit history
3. **README.md** with setup instructions
4. **Screenshots** of all pages
5. **Component documentation**

## Next Steps

After completing this exercise:
1. Test all routes and navigation
2. Add more interactive features
3. Implement data fetching
4. Move on to Exercise 1.2: Component Architecture

## Resources

- [Next.js App Router](https://nextjs.org/docs/app)
- [Next.js Routing](https://nextjs.org/docs/app/building-your-application/routing)
- [Next.js Layouts](https://nextjs.org/docs/app/building-your-application/routing/pages-and-layouts)
- [Next.js Metadata](https://nextjs.org/docs/app/building-your-application/optimizing/metadata)

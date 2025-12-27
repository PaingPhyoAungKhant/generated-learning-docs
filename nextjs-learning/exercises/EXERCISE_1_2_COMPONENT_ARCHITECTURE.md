# Exercise 1.2: Component Architecture

## Objective

Build a comprehensive education platform that demonstrates proper Server and Client Component usage, data fetching patterns, and modern React architecture for learning management systems.

## Requirements

Create an education platform with the following features:

### Pages and Components
1. **Home Page** (`/`)
   - Course catalog with featured courses
   - Search functionality
   - Category filtering
   - Instructor information

2. **Course Detail Page** (`/courses/[slug]`)
   - Individual course information
   - Course curriculum
   - Instructor profile
   - Related courses
   - Enrollment functionality

3. **Lesson Page** (`/lessons/[id]`)
   - Lesson content and video
   - Progress tracking
   - Lesson navigation
   - Notes and bookmarks

4. **Dashboard Page** (`/dashboard`)
   - Student overview
   - Enrolled courses
   - Learning progress
   - Recent activity

### Component Requirements

#### Server Components
- **CourseList**: Display list of courses
- **CourseDetails**: Individual course information
- **InstructorProfile**: Instructor information display
- **RelatedCourses**: Related courses section
- **SearchResults**: Search results display

#### Client Components
- **SearchBar**: Search input with real-time suggestions
- **Pagination**: Page navigation controls
- **EnrollmentForm**: Course enrollment form
- **ProgressTracker**: Learning progress visualization
- **CategoryFilter**: Category filtering dropdown
- **ThemeToggle**: Dark/light mode toggle

## Technical Requirements

### Project Setup
```bash
npx create-next-app@latest education-platform --typescript --tailwind --eslint --app
cd education-platform
npm install @tanstack/react-query swr
```

### File Structure
```
app/
├── layout.tsx
├── page.tsx
├── courses/
│   ├── page.tsx
│   └── [slug]/
│       └── page.tsx
├── lessons/
│   └── [id]/
│       └── page.tsx
├── dashboard/
│   └── page.tsx
├── components/
│   ├── server/
│   │   ├── CourseList.tsx
│   │   ├── CourseDetails.tsx
│   │   ├── InstructorProfile.tsx
│   │   ├── RelatedCourses.tsx
│   │   └── SearchResults.tsx
│   ├── client/
│   │   ├── SearchBar.tsx
│   │   ├── Pagination.tsx
│   │   ├── EnrollmentForm.tsx
│   │   ├── ProgressTracker.tsx
│   │   ├── CategoryFilter.tsx
│   │   └── ThemeToggle.tsx
│   └── shared/
│       ├── Header.tsx
│       ├── Footer.tsx
│       └── Layout.tsx
└── lib/
    ├── api.ts
    ├── types.ts
    └── utils.ts
```

## Implementation Requirements

### 1. Server Components Implementation

#### CourseList Component
```tsx
// app/components/server/CourseList.tsx
interface Course {
  id: string
  title: string
  slug: string
  description: string
  instructor: {
    id: string
    name: string
    avatar: string
  }
  publishedAt: string
  category: string
  duration: number
  level: string
  price: number
}

interface CourseListProps {
  courses: Course[]
  pagination?: {
    currentPage: number
    totalPages: number
    hasNext: boolean
    hasPrev: boolean
  }
}

export async function CourseList({ courses, pagination }: CourseListProps) {
  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      {courses.map(course => (
        <article key={course.id} className="bg-white rounded-lg shadow-md overflow-hidden">
          <div className="p-6">
            <h2 className="text-xl font-bold mb-2">
              <Link href={`/courses/${course.slug}`}>
                {course.title}
              </Link>
            </h2>
            <p className="text-gray-600 mb-4">{course.description}</p>
            <div className="flex items-center justify-between mb-4">
              <div className="flex items-center space-x-2">
                <img
                  src={course.instructor.avatar}
                  alt={course.instructor.name}
                  className="w-6 h-6 rounded-full"
                />
                <span className="text-sm text-gray-500">
                  {course.instructor.name}
                </span>
              </div>
              <span className="text-sm bg-blue-100 text-blue-800 px-2 py-1 rounded">
                {course.level}
              </span>
            </div>
            <div className="flex items-center justify-between">
              <span className="text-sm text-gray-500">
                {course.duration} hours
              </span>
              <span className="text-lg font-bold text-green-600">
                ${course.price}
              </span>
            </div>
          </div>
        </article>
      ))}
      
      {pagination && (
        <Pagination
          currentPage={pagination.currentPage}
          totalPages={pagination.totalPages}
          hasNext={pagination.hasNext}
          hasPrev={pagination.hasPrev}
        />
      )}
    </div>
  )
}
```

#### CourseDetails Component
```tsx
// app/components/server/CourseDetails.tsx
interface CourseDetailsProps {
  course: {
    id: string
    title: string
    description: string
    content: string
    instructor: {
      id: string
      name: string
      avatar: string
      bio: string
    }
    publishedAt: string
    category: string
    duration: number
    level: string
    price: number
    tags: string[]
  }
}

export async function CourseDetails({ course }: CourseDetailsProps) {
  return (
    <article className="max-w-4xl mx-auto">
      <header className="mb-8">
        <h1 className="text-4xl font-bold mb-4">{course.title}</h1>
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center space-x-4">
            <img
              src={course.instructor.avatar}
              alt={course.instructor.name}
              className="w-12 h-12 rounded-full"
            />
            <div>
              <p className="font-semibold">{course.instructor.name}</p>
              <p className="text-sm text-gray-500">{course.publishedAt}</p>
            </div>
          </div>
          <div className="flex items-center space-x-4">
            <span className="text-sm text-gray-500">
              {course.duration} hours
            </span>
            <span className="text-sm text-blue-600">
              {course.level}
            </span>
            <span className="text-lg font-bold text-green-600">
              ${course.price}
            </span>
          </div>
        </div>
        <div className="flex flex-wrap gap-2">
          {course.tags.map(tag => (
            <span
              key={tag}
              className="px-2 py-1 bg-gray-100 text-gray-600 text-sm rounded"
            >
              {tag}
            </span>
          ))}
        </div>
      </header>
      
      <div className="prose max-w-none">
        <div dangerouslySetInnerHTML={{ __html: course.content }} />
      </div>
      
      <footer className="mt-8 pt-6 border-t">
        <InstructorProfile instructor={course.instructor} />
        <RelatedCourses courseId={course.id} />
        <EnrollmentForm courseId={course.id} />
      </footer>
    </article>
  )
}
```

#### InstructorProfile Component
```tsx
// app/components/server/InstructorProfile.tsx
interface InstructorProfileProps {
  instructor: {
    id: string
    name: string
    avatar: string
    bio: string
    experience: string
    specializations: string[]
    socialLinks: {
      twitter?: string
      linkedin?: string
      github?: string
    }
  }
}

export async function InstructorProfile({ instructor }: InstructorProfileProps) {
  return (
    <div className="bg-gray-50 p-6 rounded-lg">
      <div className="flex items-start space-x-4">
        <img
          src={instructor.avatar}
          alt={instructor.name}
          className="w-16 h-16 rounded-full"
        />
        <div className="flex-1">
          <h3 className="text-xl font-semibold mb-2">{instructor.name}</h3>
          <p className="text-gray-600 mb-4">{instructor.bio}</p>
          <p className="text-sm text-gray-500 mb-4">{instructor.experience}</p>
          <div className="flex flex-wrap gap-2 mb-4">
            {instructor.specializations.map(spec => (
              <span
                key={spec}
                className="px-2 py-1 bg-blue-100 text-blue-800 text-sm rounded"
              >
                {spec}
              </span>
            ))}
          </div>
          <div className="flex space-x-4">
            {instructor.socialLinks.twitter && (
              <a
                href={instructor.socialLinks.twitter}
                className="text-blue-500 hover:text-blue-600"
              >
                Twitter
              </a>
            )}
            {instructor.socialLinks.linkedin && (
              <a
                href={instructor.socialLinks.linkedin}
                className="text-blue-500 hover:text-blue-600"
              >
                LinkedIn
              </a>
            )}
            {instructor.socialLinks.github && (
              <a
                href={instructor.socialLinks.github}
                className="text-blue-500 hover:text-blue-600"
              >
                GitHub
              </a>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
```

### 2. Client Components Implementation

#### SearchBar Component
```tsx
'use client'
// app/components/client/SearchBar.tsx
import { useState, useEffect, useRef } from 'react'
import { useRouter } from 'next/navigation'

interface SearchSuggestion {
  id: string
  title: string
  type: 'course' | 'instructor' | 'category'
}

export function SearchBar() {
  const [query, setQuery] = useState('')
  const [suggestions, setSuggestions] = useState<SearchSuggestion[]>([])
  const [isOpen, setIsOpen] = useState(false)
  const router = useRouter()
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    if (query.length > 2) {
      fetchSuggestions(query)
    } else {
      setSuggestions([])
    }
  }, [query])

  const fetchSuggestions = async (searchQuery: string) => {
    try {
      const response = await fetch(`/api/search/suggestions?q=${searchQuery}`)
      const data = await response.json()
      setSuggestions(data.suggestions)
    } catch (error) {
      console.error('Error fetching suggestions:', error)
    }
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (query.trim()) {
      router.push(`/search?q=${encodeURIComponent(query)}`)
      setIsOpen(false)
    }
  }

  const handleSuggestionClick = (suggestion: SearchSuggestion) => {
    setQuery(suggestion.title)
    setIsOpen(false)
    
    if (suggestion.type === 'course') {
      router.push(`/courses/${suggestion.id}`)
    } else if (suggestion.type === 'instructor') {
      router.push(`/instructor/${suggestion.id}`)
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
          placeholder="Search courses, instructors, categories..."
          className="w-full px-4 py-2 border border-gray-300 rounded-l-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
        <button
          type="submit"
          className="px-4 py-2 bg-blue-500 text-white rounded-r-lg hover:bg-blue-600"
        >
          Search
        </button>
      </form>
      
      {isOpen && suggestions.length > 0 && (
        <div className="absolute top-full left-0 right-0 bg-white border border-gray-300 rounded-lg shadow-lg z-10">
          {suggestions.map(suggestion => (
            <button
              key={suggestion.id}
              onClick={() => handleSuggestionClick(suggestion)}
              className="w-full px-4 py-2 text-left hover:bg-gray-100 flex items-center space-x-2"
            >
              <span className="text-sm text-gray-500">
                {suggestion.type === 'course' ? '📚' : 
                 suggestion.type === 'instructor' ? '👨‍🏫' : '🏷️'}
              </span>
              <span>{suggestion.title}</span>
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
```

#### Pagination Component
```tsx
'use client'
// app/components/client/Pagination.tsx
import { useRouter, useSearchParams } from 'next/navigation'

interface PaginationProps {
  currentPage: number
  totalPages: number
  hasNext: boolean
  hasPrev: boolean
}

export function Pagination({ currentPage, totalPages, hasNext, hasPrev }: PaginationProps) {
  const router = useRouter()
  const searchParams = useSearchParams()

  const goToPage = (page: number) => {
    const params = new URLSearchParams(searchParams)
    params.set('page', page.toString())
    router.push(`?${params.toString()}`)
  }

  const goToNext = () => {
    if (hasNext) {
      goToPage(currentPage + 1)
    }
  }

  const goToPrev = () => {
    if (hasPrev) {
      goToPage(currentPage - 1)
    }
  }

  const getPageNumbers = () => {
    const pages = []
    const start = Math.max(1, currentPage - 2)
    const end = Math.min(totalPages, currentPage + 2)

    for (let i = start; i <= end; i++) {
      pages.push(i)
    }
    return pages
  }

  return (
    <div className="flex items-center justify-center space-x-2">
      <button
        onClick={goToPrev}
        disabled={!hasPrev}
        className="px-3 py-2 border border-gray-300 rounded-lg disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-50"
      >
        Previous
      </button>
      
      {getPageNumbers().map(page => (
        <button
          key={page}
          onClick={() => goToPage(page)}
          className={`px-3 py-2 border rounded-lg ${
            page === currentPage
              ? 'bg-blue-500 text-white border-blue-500'
              : 'border-gray-300 hover:bg-gray-50'
          }`}
        >
          {page}
        </button>
      ))}
      
      <button
        onClick={goToNext}
        disabled={!hasNext}
        className="px-3 py-2 border border-gray-300 rounded-lg disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-50"
      >
        Next
      </button>
    </div>
  )
}
```

#### EnrollmentForm Component
```tsx
'use client'
// app/components/client/EnrollmentForm.tsx
import { useState } from 'react'

interface EnrollmentFormProps {
  courseId: string
  onEnrollmentSuccess: () => void
}

export function EnrollmentForm({ courseId, onEnrollmentSuccess }: EnrollmentFormProps) {
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    phone: '',
    paymentMethod: 'credit_card'
  })
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setIsSubmitting(true)
    setError('')

    try {
      const response = await fetch('/api/enrollments', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          courseId,
          ...formData
        })
      })

      if (!response.ok) {
        throw new Error('Failed to enroll in course')
      }

      setFormData({ name: '', email: '', phone: '', paymentMethod: 'credit_card' })
      onEnrollmentSuccess()
    } catch (error) {
      setError('Failed to enroll in course. Please try again.')
    } finally {
      setIsSubmitting(false)
    }
  }

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value
    })
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <h3 className="text-lg font-semibold">Enroll in Course</h3>
      
      {error && (
        <div className="text-red-600 text-sm">{error}</div>
      )}
      
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <input
          type="text"
          name="name"
          value={formData.name}
          onChange={handleChange}
          placeholder="Your Name"
          required
          className="px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
        <input
          type="email"
          name="email"
          value={formData.email}
          onChange={handleChange}
          placeholder="Your Email"
          required
          className="px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
      </div>
      
      <input
        type="tel"
        name="phone"
        value={formData.phone}
        onChange={handleChange}
        placeholder="Your Phone Number"
        required
        className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
      />
      
      <select
        name="paymentMethod"
        value={formData.paymentMethod}
        onChange={handleChange}
        className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
      >
        <option value="credit_card">Credit Card</option>
        <option value="paypal">PayPal</option>
        <option value="bank_transfer">Bank Transfer</option>
      </select>
      
      <button
        type="submit"
        disabled={isSubmitting}
        className="w-full px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        {isSubmitting ? 'Enrolling...' : 'Enroll Now'}
      </button>
    </form>
  )
}
```

### 3. Data Fetching Implementation

#### API Routes
```tsx
// app/api/courses/route.ts
export async function GET(request: Request) {
  const { searchParams } = new URL(request.url)
  const page = searchParams.get('page') || '1'
  const category = searchParams.get('category')
  const search = searchParams.get('search')

  const courses = await getCourses({
    page: parseInt(page),
    category,
    search
  })

  return Response.json(courses)
}

// app/api/courses/[slug]/route.ts
export async function GET(
  request: Request,
  { params }: { params: { slug: string } }
) {
  const course = await getCourse(params.slug)
  
  if (!course) {
    return Response.json({ error: 'Course not found' }, { status: 404 })
  }

  return Response.json(course)
}

// app/api/enrollments/route.ts
export async function POST(request: Request) {
  const { courseId, name, email, phone, paymentMethod } = await request.json()

  const enrollment = await createEnrollment({
    courseId,
    name,
    email,
    phone,
    paymentMethod
  })

  return Response.json(enrollment)
}
```

#### Data Fetching Functions
```tsx
// lib/api.ts
export async function getCourses(options: {
  page: number
  category?: string
  search?: string
}) {
  const params = new URLSearchParams({
    page: options.page.toString(),
    ...(options.category && { category: options.category }),
    ...(options.search && { search: options.search })
  })

  const response = await fetch(`${process.env.API_URL}/courses?${params}`)
  return response.json()
}

export async function getCourse(slug: string) {
  const response = await fetch(`${process.env.API_URL}/courses/${slug}`)
  return response.json()
}

export async function getInstructor(id: string) {
  const response = await fetch(`${process.env.API_URL}/instructors/${id}`)
  return response.json()
}

export async function searchCourses(query: string) {
  const response = await fetch(`${process.env.API_URL}/search?q=${query}`)
  return response.json()
}

export async function createEnrollment(enrollmentData: {
  courseId: string
  name: string
  email: string
  phone: string
  paymentMethod: string
}) {
  const response = await fetch(`${process.env.API_URL}/enrollments`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(enrollmentData)
  })
  return response.json()
}
```

### 4. Page Implementations

#### Home Page
```tsx
// app/page.tsx
import { CourseList } from '@/components/server/CourseList'
import { SearchBar } from '@/components/client/SearchBar'
import { CategoryFilter } from '@/components/client/CategoryFilter'
import { getCourses } from '@/lib/api'

export default async function HomePage() {
  const courses = await getCourses({ page: 1 })

  return (
    <div className="max-w-6xl mx-auto px-4 py-8">
      <div className="mb-8">
        <h1 className="text-4xl font-bold mb-4">Course Catalog</h1>
        <div className="flex flex-col md:flex-row gap-4">
          <div className="flex-1">
            <SearchBar />
          </div>
          <CategoryFilter />
        </div>
      </div>
      
      <CourseList courses={courses.data} pagination={courses.pagination} />
    </div>
  )
}
```

#### Course Detail Page
```tsx
// app/courses/[slug]/page.tsx
import { CourseDetails } from '@/components/server/CourseDetails'
import { EnrollmentForm } from '@/components/client/EnrollmentForm'
import { getCourse } from '@/lib/api'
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
    <div className="max-w-4xl mx-auto px-4 py-8">
      <CourseDetails course={course} />
      
      <div className="mt-12">
        <EnrollmentForm courseId={course.id} onEnrollmentSuccess={() => {}} />
      </div>
    </div>
  )
}
```

## Evaluation Criteria

### Server Component Implementation (25 points)
- [ ] Proper Server Component usage for course data
- [ ] Data fetching in Server Components
- [ ] SEO optimization for course pages
- [ ] Performance optimization

### Client Component Implementation (25 points)
- [ ] Proper Client Component usage for enrollment
- [ ] User interactions working (search, enrollment)
- [ ] State management for course interactions
- [ ] Event handling for enrollment forms

### Component Architecture (20 points)
- [ ] Clear separation of concerns
- [ ] Proper component composition
- [ ] Reusable components for course features
- [ ] Clean code structure

### Data Fetching (15 points)
- [ ] Appropriate data fetching patterns for courses
- [ ] Error handling for enrollment
- [ ] Loading states for course data
- [ ] Caching strategies for course catalog

### User Experience (15 points)
- [ ] Responsive design for course pages
- [ ] Accessibility for learning platform
- [ ] Performance for course loading
- [ ] User interactions for enrollment

## Tips for Success

### 1. Start with Server Components
- Use Server Components for course data fetching
- Use Server Components for static course content
- Only add 'use client' when necessary for enrollment

### 2. Optimize Client Components
- Keep Client Components small and focused on enrollment
- Use proper state management for course interactions
- Handle loading and error states for enrollment

### 3. Test Thoroughly
- Test all course enrollment interactions
- Test course data fetching
- Test responsive design for course pages
- Test accessibility for learning platform

### 4. Follow Best Practices
- Use proper TypeScript types for course data
- Implement error handling for enrollment
- Optimize performance for course loading
- Document your code for course features

## Common Mistakes to Avoid

1. **Overusing Client Components** - Only use when necessary for enrollment
2. **Not handling loading states** - Always provide feedback for course loading
3. **Poor error handling** - Handle errors gracefully for enrollment
4. **Not optimizing performance** - Use appropriate patterns for course data
5. **Ignoring accessibility** - Test with screen readers for learning platform

## Submission Requirements

Submit your work as:

1. **Working education platform** with all features functional
2. **Git repository** with commit history
3. **README.md** with setup instructions
4. **Component documentation** with usage examples for course features
5. **Performance analysis** with optimization notes for course loading

## Next Steps

After completing this exercise:
1. Deploy your education platform
2. Test with real users for course enrollment
3. Gather feedback and iterate on course features
4. Move on to Exercise 1.3: Data Fetching Patterns

## Resources

- [Next.js Server Components](https://nextjs.org/docs/app/building-your-application/rendering/server-components)
- [Next.js Client Components](https://nextjs.org/docs/app/building-your-application/rendering/client-components)
- [React Query](https://tanstack.com/query/latest)
- [SWR](https://swr.vercel.app/)
- [Next.js Data Fetching](https://nextjs.org/docs/app/building-your-application/data-fetching)
- [Education Platform Best Practices](https://docs.edx.org/)
- [LMS Development Guide](https://moodle.org/)

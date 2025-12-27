# Exercise 1.1: Basic Routing with Next.js App Router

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
├── projects/
│   ├── page.tsx           # Projects listing
│   └── [slug]/
│       └── page.tsx       # Project detail
├── blog/
│   ├── page.tsx           # Blog listing
│   └── [slug]/
│       └── page.tsx       # Blog post
├── contact/
│   └── page.tsx           # Contact page
├── globals.css            # Global styles
└── components/            # Shared components
    ├── Header.tsx
    ├── Footer.tsx
    └── Navigation.tsx
```

### Component Requirements

#### 1. Root Layout (`app/layout.tsx`)

```tsx
import type { Metadata } from 'next'
import { Inter } from 'next/font/google'
import './globals.css'
import Header from './components/Header'
import Footer from './components/Footer'

const inter = Inter({ subsets: ['latin'] })

export const metadata: Metadata = {
  title: 'Your Name - Portfolio',
  description: 'Personal portfolio and blog',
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
        <main className="min-h-screen">
          {children}
        </main>
        <Footer />
      </body>
    </html>
  )
}
```

#### 2. Navigation Component (`app/components/Navigation.tsx`)

```tsx
'use client'

import Link from 'next/link'
import { usePathname } from 'next/navigation'

const navItems = [
  { href: '/', label: 'Home' },
  { href: '/about', label: 'About' },
  { href: '/projects', label: 'Projects' },
  { href: '/blog', label: 'Blog' },
  { href: '/contact', label: 'Contact' },
]

export default function Navigation() {
  const pathname = usePathname()

  return (
    <nav className="flex space-x-8">
      {navItems.map((item) => (
        <Link
          key={item.href}
          href={item.href}
          className={`${
            pathname === item.href
              ? 'text-blue-600 font-medium'
              : 'text-gray-600 hover:text-gray-900'
          } transition-colors`}
        >
          {item.label}
        </Link>
      ))}
    </nav>
  )
}
```

#### 3. Home Page (`app/page.tsx`)

```tsx
import Link from 'next/link'

export default function Home() {
  return (
    <div className="container mx-auto px-4 py-8">
      <section className="text-center py-20">
        <h1 className="text-4xl font-bold text-gray-900 mb-4">
          Hi, I'm Your Name
        </h1>
        <p className="text-xl text-gray-600 mb-8">
          Full-Stack Developer & UI/UX Designer
        </p>
        <div className="space-x-4">
          <Link
            href="/projects"
            className="bg-blue-600 text-white px-6 py-3 rounded-lg hover:bg-blue-700 transition-colors"
          >
            View My Work
          </Link>
          <Link
            href="/contact"
            className="border border-blue-600 text-blue-600 px-6 py-3 rounded-lg hover:bg-blue-50 transition-colors"
          >
            Get In Touch
          </Link>
        </div>
      </section>
    </div>
  )
}
```

#### 4. Dynamic Blog Post (`app/blog/[slug]/page.tsx`)

```tsx
import { notFound } from 'next/navigation'
import Link from 'next/link'

// Mock data - in real app, this would come from a CMS or database
const posts = {
  'my-first-post': {
    title: 'My First Blog Post',
    content: 'This is the content of my first blog post...',
    date: '2024-01-15',
    excerpt: 'A brief introduction to my blog...',
  },
  'learning-nextjs': {
    title: 'Learning Next.js',
    content: 'Next.js is a powerful React framework...',
    date: '2024-01-20',
    excerpt: 'My journey learning Next.js...',
  },
}

interface BlogPostProps {
  params: { slug: string }
}

export default function BlogPost({ params }: BlogPostProps) {
  const post = posts[params.slug as keyof typeof posts]

  if (!post) {
    notFound()
  }

  return (
    <article className="max-w-4xl mx-auto px-4 py-8">
      <Link href="/blog" className="text-blue-600 hover:underline mb-4 inline-block">
        ← Back to Blog
      </Link>
      
      <header className="mb-8">
        <h1 className="text-3xl font-bold text-gray-900 mb-2">
          {post.title}
        </h1>
        <p className="text-gray-600">
          Published on {new Date(post.date).toLocaleDateString()}
        </p>
      </header>

      <div className="prose max-w-none">
        <p>{post.content}</p>
      </div>
    </article>
  )
}

// Generate static params for static generation
export async function generateStaticParams() {
  return Object.keys(posts).map((slug) => ({
    slug,
  }))
}
```

#### 5. Projects Listing (`app/projects/page.tsx`)

```tsx
import Link from 'next/link'

const projects = [
  {
    slug: 'ecommerce-app',
    title: 'E-commerce Application',
    description: 'A full-stack e-commerce platform built with Next.js and Stripe',
    technologies: ['Next.js', 'TypeScript', 'Stripe', 'Tailwind CSS'],
    image: '/images/ecommerce-app.jpg',
  },
  {
    slug: 'task-manager',
    title: 'Task Management App',
    description: 'A collaborative task management application with real-time updates',
    technologies: ['React', 'Node.js', 'Socket.io', 'MongoDB'],
    image: '/images/task-manager.jpg',
  },
  {
    slug: 'portfolio-website',
    title: 'Portfolio Website',
    description: 'A responsive portfolio website showcasing my work and skills',
    technologies: ['Next.js', 'Tailwind CSS', 'Framer Motion'],
    image: '/images/portfolio.jpg',
  },
]

export default function Projects() {
  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold text-gray-900 mb-8">My Projects</h1>
      
      <div className="grid md:grid-cols-2 lg:grid-cols-3 gap-8">
        {projects.map((project) => (
          <Link
            key={project.slug}
            href={`/projects/${project.slug}`}
            className="block bg-white rounded-lg shadow-md hover:shadow-lg transition-shadow"
          >
            <div className="p-6">
              <h2 className="text-xl font-semibold text-gray-900 mb-2">
                {project.title}
              </h2>
              <p className="text-gray-600 mb-4">
                {project.description}
              </p>
              <div className="flex flex-wrap gap-2">
                {project.technologies.map((tech) => (
                  <span
                    key={tech}
                    className="bg-blue-100 text-blue-800 text-sm px-2 py-1 rounded"
                  >
                    {tech}
                  </span>
                ))}
              </div>
            </div>
          </Link>
        ))}
      </div>
    </div>
  )
}
```

## Styling Requirements

### Global Styles (`app/globals.css`)

```css
@tailwind base;
@tailwind components;
@tailwind utilities;

@layer base {
  html {
    scroll-behavior: smooth;
  }
  
  body {
    @apply text-gray-900 bg-gray-50;
  }
}

@layer components {
  .container {
    @apply max-w-7xl mx-auto px-4 sm:px-6 lg:px-8;
  }
  
  .btn-primary {
    @apply bg-blue-600 text-white px-6 py-3 rounded-lg hover:bg-blue-700 transition-colors;
  }
  
  .btn-secondary {
    @apply border border-blue-600 text-blue-600 px-6 py-3 rounded-lg hover:bg-blue-50 transition-colors;
  }
}
```

### Tailwind Configuration (`tailwind.config.js`)

```javascript
/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    './pages/**/*.{js,ts,jsx,tsx,mdx}',
    './components/**/*.{js,ts,jsx,tsx,mdx}',
    './app/**/*.{js,ts,jsx,tsx,mdx}',
  ],
  theme: {
    extend: {
      fontFamily: {
        sans: ['Inter', 'sans-serif'],
      },
    },
  },
  plugins: [],
}
```

## Functionality Requirements

### 1. Navigation

- [ ] Active page highlighting
- [ ] Responsive mobile navigation

### 2. Dynamic Routes
- [ ] Blog post pages with unique content
- [ ] Project detail pages with full information
- [ ] 404 handling for non-existent routes

### 3. Metadata

- [ ] Open Graph tags for social sharing

- [ ] Proper SEO structure

### 4. Responsive Design

- [ ] Mobile-first approach
- [ ] Tablet and desktop breakpoints
- [ ] Touch-friendly navigation

## Evaluation Criteria

### Technical Implementation (40 points)
- [ ] Correct file structure and routing

- [ ] Proper use of Server and Client Components
- [ ] Working dynamic routes
- [ ] Clean, readable code

### Functionality (30 points)

- [ ] All pages load correctly
- [ ] Navigation works between pages
- [ ] Dynamic content displays properly
- [ ] Responsive design works
### Code Quality (20 points)

- [ ] TypeScript usage
- [ ] Component organization
- [ ] Consistent styling
- [ ] Error handling


- [ ] Intuitive navigation
- [ ] Fast loading times
- [ ] Good visual hierarchy
- [ ] Mobile-friendly

## Submission Requirements

1. **Working application** with all pages functional

2. **Git repository** with commit history
3. **README.md** with setup instructions
4. **Screenshots** of all pages

5. **Live demo** (deploy to Vercel)

## Bonus Challenges

### 1. Add Loading States

Create `loading.tsx` files for dynamic routes

### 2. Implement Error Boundaries


### 3. Add Search Functionality
Implement search for blog posts and projects

### 4. Add Dark Mode

Implement theme switching with next-themes


After completing this exercise:

1. Deploy your portfolio to Vercel
2. Share it with others for feedback
3. Continue adding content and features
4. Move on to Exercise 1.2: Server Components vs Client Components

## Resources

- [Next.js App Router Documentation](https://nextjs.org/docs/app)
- [Tailwind CSS Documentation](https://tailwindcss.com/docs)
- [Vercel Deployment Guide](https://vercel.com/docs)
- [Next.js Examples](https://github.com/vercel/next.js/tree/canary/examples)

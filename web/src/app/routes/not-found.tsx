import { Link } from 'react-router'

import { buttonVariants } from '@/components/ui/button'

export function NotFoundRoute() {
  return (
    <main className="mx-auto max-w-3xl p-8">
      <h1 className="text-2xl font-semibold">Page not found</h1>
      <Link to="/" className={buttonVariants({ className: 'mt-4' })}>
        Go home
      </Link>
    </main>
  )
}

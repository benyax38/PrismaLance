import type { ReactNode } from 'react'

export default function DefaultLayout({ children }: { children: ReactNode }) {
  return (
    <>
      <header className="header">TenderSecure</header>
      <main className="content">{children}</main>
    </>
  )
}

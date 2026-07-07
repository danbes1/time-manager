import './globals.css'
import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Тайм-Менеджер',
  description: 'Система управления временем и адресной книгой',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="ru">
      <body className="bg-slate-50 text-slate-900 min-h-screen">
        {children}
      </body>
    </html>
  )
}

import { createFileRoute, redirect } from '@tanstack/react-router'
import { authApi } from '@/lib/api/auth'
import { DashboardLayout } from '@/components/layout/dashboard-layout'

export const Route = createFileRoute('/_authenticated')({
  beforeLoad: async () => {
    try {
      await authApi.me()
    } catch {
      throw redirect({ to: '/auth/login' })
    }
  },
  component: DashboardLayout,
})


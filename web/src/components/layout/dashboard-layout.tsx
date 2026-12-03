import { Sidebar } from './sidebar'
import { Link, Outlet } from '@tanstack/react-router'
import { FileText, LogOut, Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/context/auth-context'

export function DashboardLayout() {
    const { logout } = useAuth()

    return (
        <div className="min-h-screen bg-background">
            <Sidebar />
            <main className="min-h-screen md:pl-64">
                <nav aria-label="Modelos" className="sticky top-0 z-40 flex items-center justify-between gap-2 border-b border-border bg-card px-3 py-2 md:hidden">
                    <Link to="/dashboard" className="flex items-center gap-2 font-bold">
                        <FileText size={19} aria-hidden="true" /> DocuForm
                    </Link>
                    <div className="flex gap-1">
                        <Button asChild variant="ghost" size="icon">
                            <Link to="/templates/editor" aria-label="Novo modelo"><Plus aria-hidden="true" /></Link>
                        </Button>
                        <Button variant="ghost" size="icon" onClick={logout} aria-label="Sair">
                            <LogOut aria-hidden="true" />
                        </Button>
                    </div>
                </nav>
                <div className="mx-auto max-w-7xl p-2 md:p-8">
                    <Outlet />
                </div>
            </main>
        </div>
    )
}

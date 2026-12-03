import { useState } from 'react'
import { Outlet } from '@tanstack/react-router'
import { Menu } from 'lucide-react'
import { Sidebar } from './sidebar'
import { useAccountAccess } from '@/hooks/use-account-access'
import { Button } from '@/components/ui/button'

export function DashboardLayout() {
    const [menuOpen, setMenuOpen] = useState(false)
    const account = useAccountAccess()
    return (
        <div className="min-h-screen bg-background">
            <Sidebar />
            {menuOpen && <><button aria-label="Fechar menu" className="fixed inset-0 z-40 bg-black/40" onClick={() => setMenuOpen(false)} /><Sidebar mobile onClose={() => setMenuOpen(false)} /></>}

            {/* Main Content */}
            <main className="md:pl-64 min-h-screen transition-all duration-300 ease-in-out">
                {/* Mobile Header */}
                <div className="md:hidden flex items-center justify-between p-4 border-b border-border bg-card/50 backdrop-blur-sm sticky top-0 z-40">
                    <span className="font-bold">DocuForm</span>
                    <Button aria-label="Abrir menu" variant="ghost" size="icon" onClick={() => setMenuOpen(true)}>
                        <Menu size={24} />
                    </Button>
                </div>

                <div className="p-6 md:p-8 max-w-7xl mx-auto animate-fade-in">
                    {account.data && !account.data.active && <p role="status" className="mb-5 rounded-xl border p-4">Acesso somente para leitura. Seus templates estão preservados.</p>}
                    <Outlet />
                </div>
            </main>
        </div>
    )
}

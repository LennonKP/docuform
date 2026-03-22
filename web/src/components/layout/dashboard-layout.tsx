import { Sidebar } from './sidebar'
import { Outlet } from '@tanstack/react-router'
import { Menu } from 'lucide-react'
import { Button } from '@/components/ui/button'

// Assuming we don't have Sheet yet, we'll use a simple mobile drawer logic or just hide sidebar for now
// For this MVP, let's stick to Desktop Sidebar and render Outlet. We can add Mobile Sheet later if needed.
// Actually, let's implement a basic mobile header.

export function DashboardLayout() {
    return (
        <div className="min-h-screen bg-background">
            <Sidebar />

            {/* Main Content */}
            <main className="md:pl-64 min-h-screen transition-all duration-300 ease-in-out">
                {/* Mobile Header */}
                <div className="md:hidden flex items-center justify-between p-4 border-b border-border bg-card/50 backdrop-blur-sm sticky top-0 z-40">
                    <span className="font-bold">DocuForm</span>
                    <Button variant="ghost" size="icon">
                        <Menu size={24} />
                    </Button>
                </div>

                <div className="p-6 md:p-8 max-w-7xl mx-auto animate-fade-in">
                    <Outlet />
                </div>
            </main>
        </div>
    )
}

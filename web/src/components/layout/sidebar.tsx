import { Link, useLocation } from '@tanstack/react-router'
import { FileText, Home, Plus, LogOut } from 'lucide-react'
import { cn } from '@/lib/utils'
import { useAuth } from '@/context/auth-context'
import { Button } from '@/components/ui/button'

export function Sidebar({ mobile = false, onClose }: { mobile?: boolean; onClose?: () => void }) {
    const { pathname } = useLocation()
    const { logout, user } = useAuth()

    const isActive = (path: string) => pathname === path

    return (
        <aside className={`${mobile ? "flex z-50 bg-card" : "hidden md:flex bg-card/50"} h-screen w-64 flex-col border-r border-border backdrop-blur-xl fixed left-0 top-0`}>
            <div className="p-6">
                {mobile && <Button onClick={onClose} variant="ghost">Fechar menu</Button>}
                <Link to="/" className="flex items-center gap-2 font-bold text-xl text-foreground">
                    <div className="p-2 bg-primary/10 rounded-xl text-primary">
                        <FileText size={24} />
                    </div>
                    <span>DocuForm</span>
                </Link>
            </div>

            <div className="flex-1 px-4 py-2 space-y-1">
                <Link to="/dashboard" onClick={onClose}>
                    <Button
                        variant={isActive('/dashboard') ? 'secondary' : 'ghost'}
                        className={cn('w-full justify-start gap-3', isActive('/dashboard') && 'bg-primary/10 text-primary hover:bg-primary/15 shadow-none')}
                    >
                        <Home size={20} />
                        Meus modelos
                    </Button>
                </Link>

                <div className="pt-4 pb-2">
                    <span className="px-4 text-xs font-semibold text-muted-foreground uppercase tracking-wider">
                        Documentos
                    </span>
                </div>

                <Link to="/templates/editor" onClick={onClose}>
                    <Button
                        variant={isActive('/templates/editor') ? 'secondary' : 'ghost'}
                        className={cn('w-full justify-start gap-3', isActive('/templates/editor') && 'bg-primary/10 text-primary hover:bg-primary/15 shadow-none')}
                    >
                        <Plus size={20} />
                        Novo modelo
                    </Button>
                </Link>


            </div>

            <div className="p-4 border-t border-border/50 space-y-2">
                <Link to="/account" onClick={onClose}><Button variant="outline" className="w-full">Minha conta e plano</Button></Link>
                <div className="flex items-center gap-3 px-4 py-2 rounded-xl bg-muted/50">
                    <div className="h-8 w-8 rounded-full bg-primary/20 flex items-center justify-center text-primary font-bold">
                        {user?.name?.charAt(0) || 'U'}
                    </div>
                    <div className="flex-1 overflow-hidden">
                        <p className="text-sm font-medium truncate">{user?.name}</p>
                        <p className="text-xs text-muted-foreground truncate">{user?.email}</p>
                    </div>
                </div>
                <Button variant="ghost" className="w-full justify-start gap-3 text-destructive hover:text-destructive hover:bg-destructive/10" onClick={logout}>
                    <LogOut size={20} />
                    Sair
                </Button>
            </div>
        </aside>
    )
}

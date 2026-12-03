import { Link } from '@tanstack/react-router'
import { useState } from 'react'
import { FileText, Home, Menu, Plus, X, LogOut, User } from 'lucide-react'
import { useAuth } from '@/context/auth-context'
import { Button } from '@/components/ui/button'
import { usePublicConfig } from '@/hooks/use-public-config'

export default function Header() {
  const signupEnabled = usePublicConfig().data?.signupEnabled === true
  const [isOpen, setIsOpen] = useState(false)
  const { user, isAuthenticated, logout } = useAuth()

  const handleLogout = () => {
    logout()
    setIsOpen(false)
  }

  return (
    <>
      <header className="flex items-center justify-between px-6 py-3 bg-card border-b border-border">
        <div className="flex items-center gap-4">
          <button
            onClick={() => setIsOpen(true)}
            className="p-2 border-none bg-transparent text-foreground cursor-pointer rounded-lg transition-colors hover:bg-muted"
            aria-label="Open menu"
          >
            <Menu size={24} />
          </button>
          <Link to="/" className="flex items-center gap-2 text-xl font-bold text-foreground no-underline">
            <FileText size={28} />
            <span>DocuForm</span>
          </Link>
        </div>
        <div className="flex items-center gap-3">
          {isAuthenticated ? (
            <>
              <span className="flex items-center gap-1.5 text-sm text-muted-foreground">
                <User size={16} />
                {user?.name}
              </span>
              <Button variant="ghost" size="sm" onClick={handleLogout}>
                <LogOut size={16} />
                Sair
              </Button>
            </>
          ) : (
            <>
              <Link to="/auth/login">
                <Button variant="ghost" size="sm">Entrar</Button>
              </Link>
              {signupEnabled && <Link to="/auth/signup">
                <Button size="sm">Criar Conta</Button>
              </Link>}
            </>
          )}
        </div>
      </header>

      {/* Sidebar */}
      <aside className={`fixed top-0 left-0 h-full w-[280px] bg-card border-r border-border z-50 flex flex-col transition-transform duration-300 ${isOpen ? 'translate-x-0' : '-translate-x-full'}`}>
        <div className="flex items-center justify-between p-4 border-b border-border">
          <h2 className="text-lg font-semibold m-0">Menu</h2>
          <button
            onClick={() => setIsOpen(false)}
            className="p-2 border-none bg-transparent text-foreground cursor-pointer rounded-lg hover:bg-muted"
            aria-label="Close menu"
          >
            <X size={24} />
          </button>
        </div>

        <nav className="flex-1 p-4 overflow-y-auto">
          <Link
            to="/"
            onClick={() => setIsOpen(false)}
            className="flex items-center gap-3 p-3 rounded-lg text-foreground no-underline font-medium transition-colors mb-1 hover:bg-muted [&.active]:bg-primary [&.active]:text-primary-foreground"
          >
            <Home size={20} />
            <span>Início</span>
          </Link>

          {isAuthenticated && (
            <>
              <div className="h-px bg-border my-2" />
              <span className="block text-xs font-semibold text-muted-foreground uppercase tracking-wider px-3 py-2">
                Templates
              </span>

              <Link
                to="/templates/editor"
                onClick={() => setIsOpen(false)}
                className="flex items-center gap-3 p-3 rounded-lg text-foreground no-underline font-medium transition-colors mb-1 hover:bg-muted [&.active]:bg-primary [&.active]:text-primary-foreground"
              >
                <Plus size={20} />
                <span>Novo Template</span>
              </Link>

              <Link
                to="/templates/fill"
                onClick={() => setIsOpen(false)}
                className="flex items-center gap-3 p-3 rounded-lg text-foreground no-underline font-medium transition-colors mb-1 hover:bg-muted [&.active]:bg-primary [&.active]:text-primary-foreground"
              >
                <FileText size={20} />
                <span>Preencher Template</span>
              </Link>
            </>
          )}
        </nav>

        {isAuthenticated && (
          <div className="p-4 border-t border-border">
            <button
              onClick={handleLogout}
              className="flex items-center gap-3 w-full p-3 rounded-lg border-none bg-transparent text-destructive font-medium cursor-pointer transition-colors hover:bg-destructive/10"
            >
              <LogOut size={20} />
              <span>Sair</span>
            </button>
          </div>
        )}
      </aside>

      {/* Overlay */}
      {isOpen && (
        <div
          className="fixed inset-0 bg-black/50 z-40"
          onClick={() => setIsOpen(false)}
        />
      )}
    </>
  )
}

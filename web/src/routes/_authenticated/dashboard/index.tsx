import { createFileRoute, Link } from '@tanstack/react-router'
import { useAuth } from '@/context/auth-context'
import type { Template } from '@/lib/api/templates'
import { useAccountAccess } from '@/hooks/use-account-access'
import { useTemplates } from '@/hooks/use-templates'
import { Button } from '@/components/ui/button'
import { FileText, Plus, Clock, Edit } from 'lucide-react'

export const Route = createFileRoute('/_authenticated/dashboard/')({
  component: DashboardPage,
})

function DashboardPage() {
  const { user } = useAuth()
  const { data: access } = useAccountAccess()
  const canWrite = access?.permissions.write === true
  const { data: templates, isLoading, error } = useTemplates()

  return (
    <div className="min-h-screen bg-muted">
      {/* Page Header */}
      <div className="bg-card border-b border-border">
        <div className="max-w-6xl mx-auto px-6 py-8">
          <div className="flex items-center justify-between">
            <div>
              <h1 className="text-2xl font-bold text-foreground">
                Olá, {user?.name?.split(' ')[0] ?? 'Usuário'}!
              </h1>
              <p className="text-muted-foreground mt-1">
                Gerencie seus templates de documentos
              </p>
            </div>
            <Link to="/templates/editor">
              <Button size="lg" disabled={!canWrite}>
                <Plus size={18} />
                Novo Template
              </Button>
            </Link>
          </div>
        </div>
      </div>

      {/* Content */}
      <div className="max-w-6xl mx-auto px-6 py-8">
        {isLoading ? (
          <div className="flex flex-col items-center justify-center py-16">
            <div className="w-8 h-8 border-4 border-primary border-t-transparent rounded-full animate-spin" />
            <p className="mt-4 text-muted-foreground">Carregando templates...</p>
          </div>
        ) : error ? (
          <div className="flex flex-col items-center justify-center py-16">
            <p className="text-destructive">Erro ao carregar templates</p>
            <p className="text-muted-foreground text-sm mt-1">{error.message}</p>
          </div>
        ) : templates && templates.length > 0 ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {templates.map((template: Template) => (
              <div
                key={template.id}
                className="bg-card border border-border rounded-xl p-5 hover:shadow-lg transition-shadow"
              >
                <div className="flex items-start justify-between mb-4">
                  <div className="w-10 h-10 bg-primary/10 text-primary rounded-lg flex items-center justify-center">
                    <FileText size={20} />
                  </div>
                </div>
                <h3 className="font-semibold text-foreground mb-2 line-clamp-1">
                  {template.name}
                </h3>
                <div className="flex items-center gap-1 text-xs text-muted-foreground mb-4">
                  <Clock size={12} />
                  <span>
                    {new Date(template.createdAt).toLocaleDateString('pt-BR')}
                  </span>
                </div>
                <div className="flex gap-2">
                  <Link to={`/templates/editor`} search={{ id: template.id }} className="flex-1">
                    <Button variant="outline" size="sm" className="w-full">
                      <Edit size={14} />
                      {canWrite ? 'Editar' : 'Visualizar'}
                    </Button>
                  </Link>
                  <Link to={`/templates/fill`} search={{ id: template.id }} className="flex-1">
                    <Button size="sm" className="w-full">
                      Preencher
                    </Button>
                  </Link>
                </div>
              </div>
            ))}
          </div>
        ) : (
          <div className="flex flex-col items-center justify-center py-16 bg-card border border-border rounded-xl">
            <div className="w-16 h-16 bg-muted rounded-full flex items-center justify-center mb-4">
              <FileText size={32} className="text-muted-foreground" />
            </div>
            <h3 className="text-lg font-semibold text-foreground mb-2">
              Nenhum template ainda
            </h3>
            <p className="text-muted-foreground text-center max-w-md mb-6">
              Crie seu primeiro template de documento e comece a gerar documentos personalizados automaticamente.
            </p>
            <Link to="/templates/editor">
              <Button disabled={!canWrite}>
                <Plus size={16} />
                Criar Primeiro Template
              </Button>
            </Link>
          </div>
        )}
      </div>
    </div>
  )
}

export default DashboardPage

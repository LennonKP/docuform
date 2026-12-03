import { createFileRoute, Link } from '@tanstack/react-router'
import { FileText, Zap, Shield, ArrowRight, CheckCircle2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/context/auth-context'
import { usePublicConfig } from '@/hooks/use-public-config'

export const Route = createFileRoute('/')(
  { component: LandingPage }
)

function LandingPage() {
  const { isAuthenticated } = useAuth()
  const signupEnabled = usePublicConfig().data?.signupEnabled === true

  return (
    <div className="flex min-h-screen flex-col bg-background font-sans selection:bg-primary/20">
      {/* Premium Header */}
      <header className="fixed top-0 left-0 right-0 z-50 flex items-center justify-between px-6 py-4 bg-background/80 backdrop-blur-xl border-b border-white/5 transition-all duration-300">
        <Link to="/" className="flex items-center gap-2 text-xl font-bold text-foreground no-underline hover:opacity-80 transition-opacity">
          <div className="p-1.5 bg-primary/10 rounded-lg text-primary">
            <FileText size={24} />
          </div>
          <span>DocuForm</span>
        </Link>
        <div className="flex items-center gap-3">
          {isAuthenticated ? (
            <Link to="/dashboard">
              <Button variant="premium" className="shadow-lg shadow-primary/20">Dashboard</Button>
            </Link>
          ) : (
            <>
              <Link to="/auth/login">
                <Button variant="ghost" className="font-medium hover:bg-primary/5">Entrar</Button>
              </Link>
              {signupEnabled && <Link to="/auth/signup">
                <Button className="shadow-lg shadow-primary/25">Criar Conta</Button>
              </Link>}
            </>
          )}
        </div>
      </header>

      {/* Hero section */}
      <section className="relative flex flex-col items-center justify-center min-h-[85vh] px-6 pt-32 pb-20 overflow-hidden">
        {/* Background Effects */}
        <div className="absolute inset-0 -z-10 bg-linear-to-b from-background via-background to-muted/20" />
        <div className="absolute top-[-10%] left-[-10%] w-[50%] h-[50%] bg-primary/10 rounded-full blur-[120px] animate-pulse" />
        <div className="absolute bottom-[10%] right-[-10%] w-[40%] h-[40%] bg-secondary/10 rounded-full blur-[100px] animate-pulse delay-700" />

        <div className="max-w-4xl text-center space-y-8 relative z-10 animate-fade-in">
          <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-primary/10 border border-primary/20 text-primary text-sm font-medium mb-4 animate-slide-up">
            <span className="relative flex h-2 w-2">
              <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-primary opacity-75"></span>
              <span className="relative inline-flex rounded-full h-2 w-2 bg-primary"></span>
            </span>
            Novidade: Editor de Templates 2.0
          </div>

          <h1 className="text-5xl md:text-7xl font-heading font-bold leading-tight tracking-tight text-foreground drop-shadow-sm">
            Crie documentos <br className="hidden md:block" />
            <span className="text-transparent bg-clip-text bg-linear-to-r from-primary via-purple-500 to-secondary animate-gradient-x">
              Inteligentes & Dinâmicos
            </span>
          </h1>

          <p className="text-lg md:text-xl text-muted-foreground max-w-2xl mx-auto leading-relaxed">
            Abandone o copy-paste. Com o DocuForm, você cria templates poderosos com campos dinâmicos e preenche os dados e gera documentos em PDF.
          </p>

          <div className="flex flex-col sm:flex-row gap-4 justify-center items-center pt-4">
            {isAuthenticated ? (
              <>
                <Link to="/templates/editor">
                  <Button size="lg" className="h-14 px-8 text-lg shadow-xl shadow-primary/20 hover:shadow-primary/40 hover:-translate-y-1 transition-all">
                    Criar Novo Template
                    <ArrowRight size={20} />
                  </Button>
                </Link>
                <Link to="/dashboard">
                  <Button variant="outline" size="lg" className="h-14 px-8 text-lg bg-background/50 border-white/10 hover:bg-background hover:-translate-y-1 transition-all">
                    Acessar Dashboard
                  </Button>
                </Link>
              </>
            ) : (
              <>
                {signupEnabled && <Link to="/auth/signup">
                  <Button size="lg" className="h-14 px-8 text-lg shadow-xl shadow-primary/20 hover:shadow-primary/40 hover:-translate-y-1 transition-all">
                    Criar Conta
                    <ArrowRight size={20} />
                  </Button>
                </Link>}
                <Link to="/auth/login">
                  <Button variant="outline" size="lg" className="h-14 px-8 text-lg bg-background/50 border-white/10 hover:bg-background hover:-translate-y-1 transition-all">
                    Tenho uma conta
                  </Button>
                </Link>
              </>
            )}
          </div>

          {/* Social Proof / Trust */}
          <div className="pt-12 flex items-center justify-center gap-8 opacity-60 grayscale hover:grayscale-0 transition-all duration-500">
            {/* Mock Logos or Trust indicators */}
            <div className="flex items-center gap-2 text-sm font-semibold text-muted-foreground">
              <CheckCircle2 size={16} className="text-primary" /> Editor de documentos
            </div>
            <div className="h-4 w-px bg-border" />
            <div className="flex items-center gap-2 text-sm font-semibold text-muted-foreground">
              <CheckCircle2 size={16} className="text-primary" /> Templates reutilizáveis
            </div>
            <div className="h-4 w-px bg-border" />
            <div className="flex items-center gap-2 text-sm font-semibold text-muted-foreground">
              <CheckCircle2 size={16} className="text-primary" /> Exportação PDF
            </div>
          </div>
        </div>
      </section>

      {/* Features section */}
      <section className="px-6 py-24 bg-card/30 border-t border-white/5 backdrop-blur-sm">
        <div className="max-w-7xl mx-auto">
          <div className="text-center mb-16 space-y-4">
            <h2 className="text-3xl md:text-5xl font-heading font-bold">Por que escolher o DocuForm?</h2>
            <p className="text-muted-foreground text-lg max-w-2xl mx-auto">
              Construído para agilizar seu fluxo de trabalho, não para complicá-lo.
            </p>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
            <div className="group p-8 bg-background border border-white/5 rounded-3xl hover:border-primary/20 transition-all duration-300 hover:shadow-2xl hover:shadow-primary/5 hover:-translate-y-1">
              <div className="inline-flex items-center justify-center w-14 h-14 bg-linear-to-br from-primary/10 to-primary/5 text-primary rounded-2xl mb-6 group-hover:scale-110 transition-transform duration-300">
                <FileText size={28} />
              </div>
              <h3 className="text-xl font-bold mb-3 group-hover:text-primary transition-colors">Templates Reutilizáveis</h3>
              <p className="text-muted-foreground leading-relaxed">
                Crie sua base de documentos uma única vez. Atualize o template e todos os novos documentos seguirão o padrão.
              </p>
            </div>

            <div className="group p-8 bg-background border border-white/5 rounded-3xl hover:border-secondary/20 transition-all duration-300 hover:shadow-2xl hover:shadow-secondary/5 hover:-translate-y-1">
              <div className="inline-flex items-center justify-center w-14 h-14 bg-linear-to-br from-secondary/10 to-secondary/5 text-secondary rounded-2xl mb-6 group-hover:scale-110 transition-transform duration-300">
                <Zap size={28} />
              </div>
              <h3 className="text-xl font-bold mb-3 group-hover:text-secondary transition-colors">Campos Dinâmicos</h3>
              <p className="text-muted-foreground leading-relaxed">
                Variáveis inteligentes como {'{{cliente.nome}}'} ou {'{{data}}'} são preenchidas automaticamente ao gerar o documento.
              </p>
            </div>

            <div className="group p-8 bg-background border border-white/5 rounded-3xl hover:border-primary/20 transition-all duration-300 hover:shadow-2xl hover:shadow-primary/5 hover:-translate-y-1">
              <div className="inline-flex items-center justify-center w-14 h-14 bg-linear-to-br from-blue-500/10 to-blue-500/5 text-blue-500 rounded-2xl mb-6 group-hover:scale-110 transition-transform duration-300">
                <Shield size={28} />
              </div>
              <h3 className="text-xl font-bold mb-3 group-hover:text-blue-500 transition-colors">Templates pessoais</h3>
              <p className="text-muted-foreground leading-relaxed">
                Seus templates ficam vinculados à sua conta, com acesso autenticado.
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="px-6 py-12 text-center bg-background border-t border-white/5">
        <div className="max-w-7xl mx-auto flex flex-col md:flex-row justify-between items-center gap-6">
          <div className="flex items-center gap-2 font-bold text-lg text-foreground/80">
            <FileText size={20} className="text-primary" />
            <span>DocuForm</span>
          </div>
          <p className="text-sm text-muted-foreground">
            © 2026 DocuForm. Todos os direitos reservados.
          </p>
        </div>
      </footer>
    </div>
  )
}

export default LandingPage

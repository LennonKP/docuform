import { Link, createFileRoute } from '@tanstack/react-router'
import { ArrowRight, Braces, FileDown, FileText } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/context/auth-context'
import { usePublicConfig } from '@/hooks/use-public-config'

export const Route = createFileRoute('/')({ component: LandingPage })

const workflow = [
  { icon: FileText, title: 'Monte um modelo', description: 'Escreva o documento no editor e salve o texto que será reutilizado.' },
  { icon: Braces, title: 'Insira campos', description: 'Marque o que muda a cada uso, como o nome do cliente, a data ou o valor.' },
  { icon: FileDown, title: 'Gere o PDF', description: 'Preencha o formulário, confira a prévia e baixe o documento.' },
]

function LandingPage() {
  const { isAuthenticated } = useAuth()
  const signupEnabled = usePublicConfig().data?.signupEnabled === true

  return (
    <div className="min-h-screen bg-background">
      <header className="border-b border-border bg-background">
        <nav aria-label="Principal" className="mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-4 sm:px-8">
          <Link to="/" className="flex items-center gap-2 text-lg font-bold text-foreground">
            <FileText aria-hidden="true" size={22} className="text-primary" />
            DocuForm
          </Link>
          {isAuthenticated ? (
            <Button asChild variant="outline"><Link to="/dashboard">Meus modelos</Link></Button>
          ) : (
            <Button asChild variant="ghost"><Link to="/auth/login">Entrar</Link></Button>
          )}
        </nav>
      </header>

      <main>
        <section className="bg-linear-to-b from-primary/8 to-background">
          <div className="mx-auto grid max-w-6xl items-center gap-12 px-4 py-16 sm:px-8 sm:py-24 lg:grid-cols-[1.05fr_0.95fr]">
            <div>
              <h1 className="max-w-2xl text-4xl font-bold leading-tight tracking-tight sm:text-6xl">
                Um modelo, vários documentos
              </h1>
              <p className="mt-5 max-w-xl text-lg leading-relaxed text-muted-foreground">
                Reutilize o texto de propostas, cartas e outros documentos. Preencha somente os dados que mudam e gere um PDF.
              </p>
              <Button asChild size="lg" className="mt-8">
                {isAuthenticated ? (
                  <Link to="/templates/editor">Criar modelo <ArrowRight aria-hidden="true" /></Link>
                ) : (
                  signupEnabled
                    ? <Link to="/auth/signup">Criar conta <ArrowRight aria-hidden="true" /></Link>
                    : <Link to="/auth/login">Entrar <ArrowRight aria-hidden="true" /></Link>
                )}
              </Button>
            </div>

            <figure className="m-0 rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-8">
              <figcaption className="mb-4 text-sm font-semibold text-muted-foreground">
                Exemplo de modelo
              </figcaption>
              <div className="rounded-lg border border-border bg-background p-5 sm:p-7">
                <h2 className="text-xl font-semibold">Proposta de serviços</h2>
                <p className="mt-4 leading-8">
                  Olá, <span className="rounded bg-primary/10 px-2 py-1 font-medium text-foreground">Nome do cliente</span>.
                </p>
                <p className="mt-3 leading-8 text-muted-foreground">
                  Esta proposta é válida até <span className="rounded bg-primary/10 px-2 py-1 font-medium text-foreground">Data de validade</span>.
                </p>
              </div>
            </figure>
          </div>
        </section>

        <section aria-label="Como funciona" className="mx-auto grid max-w-6xl gap-7 px-4 py-12 sm:px-8 md:grid-cols-3">
          {workflow.map(({ icon: Icon, title, description }) => (
            <article key={title} className="border-t border-border pt-5">
              <Icon aria-hidden="true" size={22} className="mb-3 text-primary" />
              <h2 className="text-lg font-semibold">{title}</h2>
              <p className="mt-2 leading-relaxed text-muted-foreground">{description}</p>
            </article>
          ))}
        </section>
      </main>
    </div>
  )
}

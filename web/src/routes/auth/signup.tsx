import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { useForm } from '@tanstack/react-form'
import { useState } from 'react'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { signupSchema, type SignupFormData } from '@/lib/auth.schema'
import { authApi } from '@/lib/api/auth'
import { ApiError } from '@/lib/api'
import { useAuth } from '@/context/auth-context'
import { FileText } from 'lucide-react'
import { usePublicConfig } from '@/hooks/use-public-config'

export const Route = createFileRoute('/auth/signup')({
  component: SignupPage,
})

function SignupPage() {
  const config = usePublicConfig()
  if (config.isPending) return <main className="p-8 text-center">Carregando...</main>
  if (!config.data?.signupEnabled) {
    return <main className="min-h-screen flex flex-col items-center justify-center gap-6 p-8 text-center">
      <h1 className="text-2xl font-bold">Novos cadastros temporariamente indisponíveis</h1>
      <p>Contas existentes podem continuar acessando a plataforma.</p>
      <Link to="/auth/login"><Button>Entrar</Button></Link>
    </main>
  }
  return <SignupForm />
}

function SignupForm() {
  const navigate = useNavigate()
  const { setUser } = useAuth()
  const [error, setError] = useState<string | null>(null)

  const form = useForm({
    defaultValues: {
      name: '',
      email: '',
      password: '',
      confirmPassword: '',
    } satisfies SignupFormData,
    onSubmit: async ({ value }) => {
      setError(null)

      const result = signupSchema.safeParse(value)
      if (!result.success) {
        setError(result.error.issues[0]?.message || 'Dados inválidos')
        return
      }

      const { email, password, name } = result.data

      try {
        const response = await authApi.signup({ email, password, confirmPassword: password, name })
        const data = await response.json()
        setUser(data.user)
        navigate({ to: '/dashboard' })
      } catch (err) {
        if (err instanceof ApiError) {
          if (err.status === 409) {
            setError('Este email já está cadastrado')
            return
          }
        }
        setError('Erro inesperado ao criar conta')
      }
    },
  })

  return (
    <div className="min-h-screen w-full flex items-center justify-center p-4 bg-background relative overflow-hidden">
      {/* Abstract Background */}
      <div className="absolute top-0 left-0 w-full h-full overflow-hidden -z-10 bg-linear-to-br from-background via-background to-muted/50">
        <div className="absolute top-[-20%] left-[-10%] w-[60%] h-[60%] bg-primary/10 rounded-full blur-[120px] animate-pulse opacity-50" />
        <div className="absolute bottom-[-10%] right-[-5%] w-[50%] h-[50%] bg-secondary/10 rounded-full blur-[120px] animate-pulse delay-1000 opacity-50" />
      </div>

      <div className="w-full max-w-[450px] glass-panel rounded-2xl p-8 animate-fade-in relative z-10 border-white/5 dark:border-white/5">
        <div className="text-center mb-8">
          <Link to="/" className="inline-flex items-center gap-2 mb-6 text-foreground hover:opacity-80 transition-opacity">
            <div className="p-2 bg-primary/10 rounded-xl text-primary">
              <FileText size={24} />
            </div>
          </Link>
          <h1 className="text-3xl font-heading font-bold mb-2 text-foreground">Criar Conta</h1>
          <p className="text-muted-foreground">Junte-se a nós e comece a criar</p>
        </div>

        {error && (
          <div className="bg-destructive/10 border border-destructive/20 text-destructive px-4 py-3 rounded-xl mb-6 text-sm font-medium animate-slide-up">
            {error}
          </div>
        )}

        <form
          onSubmit={(e) => {
            e.preventDefault()
            e.stopPropagation()
            form.handleSubmit()
          }}
          className="flex flex-col gap-5"
        >
          <form.Field name="name">
            {(field) => (
              <div className="flex flex-col gap-2">
                <Label htmlFor="name" className="font-medium ml-1">Nome</Label>
                <Input
                  id="name"
                  type="text"
                  placeholder="Seu nome"
                  className="rounded-xl h-12 bg-background/50 border-white/10 focus:border-primary/50 focus:ring-primary/20"
                  value={field.state.value}
                  onChange={(e) => field.handleChange(e.target.value)}
                  onBlur={field.handleBlur}
                />
                {field.state.meta.isTouched && field.state.meta.errors.length > 0 && (
                  <span className="text-destructive text-xs ml-1 font-medium">
                    {field.state.meta.errors.join(', ')}
                  </span>
                )}
              </div>
            )}
          </form.Field>

          <form.Field name="email">
            {(field) => (
              <div className="flex flex-col gap-2">
                <Label htmlFor="email" className="font-medium ml-1">Email</Label>
                <Input
                  id="email"
                  type="email"
                  placeholder="seu@email.com"
                  className="rounded-xl h-12 bg-background/50 border-white/10 focus:border-primary/50 focus:ring-primary/20"
                  value={field.state.value}
                  onChange={(e) => field.handleChange(e.target.value)}
                  onBlur={field.handleBlur}
                />
                {field.state.meta.isTouched && field.state.meta.errors.length > 0 && (
                  <span className="text-destructive text-xs ml-1 font-medium">
                    {field.state.meta.errors.join(', ')}
                  </span>
                )}
              </div>
            )}
          </form.Field>

          <form.Field name="password">
            {(field) => (
              <div className="flex flex-col gap-2">
                <Label htmlFor="password" className="font-medium ml-1">Senha</Label>
                <Input
                  id="password"
                  type="password"
                  placeholder="••••••••"
                  className="rounded-xl h-12 bg-background/50 border-white/10 focus:border-primary/50 focus:ring-primary/20"
                  value={field.state.value}
                  onChange={(e) => field.handleChange(e.target.value)}
                  onBlur={field.handleBlur}
                />
                {field.state.meta.isTouched && field.state.meta.errors.length > 0 && (
                  <span className="text-destructive text-xs ml-1 font-medium">
                    {field.state.meta.errors.join(', ')}
                  </span>
                )}
              </div>
            )}
          </form.Field>

          <form.Field name="confirmPassword">
            {(field) => (
              <div className="flex flex-col gap-2">
                <Label htmlFor="confirmPassword" className="font-medium ml-1">Confirmar Senha</Label>
                <Input
                  id="confirmPassword"
                  type="password"
                  placeholder="••••••••"
                  className="rounded-xl h-12 bg-background/50 border-white/10 focus:border-primary/50 focus:ring-primary/20"
                  value={field.state.value}
                  onChange={(e) => field.handleChange(e.target.value)}
                  onBlur={field.handleBlur}
                />
                {field.state.meta.isTouched && field.state.meta.errors.length > 0 && (
                  <span className="text-destructive text-xs ml-1 font-medium">
                    {field.state.meta.errors.join(', ')}
                  </span>
                )}
              </div>
            )}
          </form.Field>

          <Button type="submit" size="lg" className="w-full mt-2 font-semibold text-base rounded-xl h-12 shadow-primary/25" disabled={form.state.isSubmitting}>
            {form.state.isSubmitting ? 'Criando conta...' : 'Criar Conta'}
          </Button>
        </form>

        <div className="text-center mt-8 pt-6 border-t border-border/50">
          <p className="text-muted-foreground text-sm">
            Já tem uma conta?{' '}
            <Link to="/auth/login" className="text-primary font-semibold hover:underline transition-all">
              Entrar
            </Link>
          </p>
        </div>
      </div>
    </div>
  )
}

export default SignupPage

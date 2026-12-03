import { createFileRoute, Link } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { accessLinkStorage, readAccessLink, parseAccessLink, saveAccessLink, clearAccessLink } from '@/lib/access-link'
import { api } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

export const Route = createFileRoute('/auth/access')({ component: AccessPage })

function AccessPage() {
  const storage = accessLinkStorage()
  const [link, setLink] = useState(() => readAccessLink(window.location.hash, storage))
  const [incomplete, setIncomplete] = useState(() => Boolean(window.location.hash) && !parseAccessLink(window.location.hash))
  const recovery = useQuery({
    queryKey: ['recovery-config'],
    queryFn: async (): Promise<{ enabled: boolean }> => (await api.get('/auth/recovery-config')).json(),
    enabled: !link,
    staleTime: 0,
    retry: false,
  })
  useEffect(() => {
    if (link && saveAccessLink(link, storage)) {
      window.history.replaceState(null, '', window.location.pathname)
    }
    const capture = () => {
      if (!window.location.hash) return
      const next = parseAccessLink(window.location.hash)
      setIncomplete(!next)
      setLink(next)
      if (next) { setDone(false); setError('') }
    }
    window.addEventListener('hashchange', capture)
    return () => window.removeEventListener('hashchange', capture)
  }, [link, storage])
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [confirmation, setConfirmation] = useState('')
  const [busy, setBusy] = useState(false)
  const [done, setDone] = useState(false)
  const [error, setError] = useState('')
  return <main className="min-h-screen flex items-center justify-center p-6">
    <section className="w-full max-w-md rounded-2xl border bg-card p-8 space-y-5">
      <h1 className="text-2xl font-bold">{link?.token ? link.purpose === 'verify' ? 'Verificar e-mail' : 'Definir sua senha' : 'Recuperar acesso'}</h1>
      {!link && (incomplete || recovery.data?.enabled !== true) ? <>
        <p role="status">{incomplete ? 'O link está incompleto ou inválido. Abra novamente o convite original, incluindo a parte depois de #.' : recovery.isPending ? 'Verificando disponibilidade...' : 'Recuperação por e-mail temporariamente indisponível.'}</p>
        {!recovery.isPending && <p>Para o primeiro acesso, abra o link completo do convite privado. Ele deve mostrar “Definir sua senha”. Não será enviado e-mail enquanto a recuperação estiver indisponível.</p>}
        <Link to="/auth/login"><Button variant="outline">Voltar para entrar</Button></Link>
      </> : done ? <>
        <p>{link?.token ? 'Acesso atualizado. Entre com seu e-mail e senha.' : 'Se a conta puder receber o link, enviaremos instruções por e-mail.'}</p>
        <Link to="/auth/login"><Button>Entrar</Button></Link>
      </> : <form className="space-y-4" onSubmit={async event => {
        event.preventDefault(); setError(''); setBusy(true)
        try {
          if (link?.token) {
            if (link.purpose !== 'verify' && (password !== confirmation || password.length < 12 || new TextEncoder().encode(password).length > 72)) {
              throw new Error('Use pelo menos 12 caracteres (até 72 bytes) e confirme a mesma senha.')
            }
            await api.post('/auth/access', { body: { token: link.token, purpose: link.purpose, password } })
            clearAccessLink(storage)
          } else {
            await api.post('/auth/recover', { body: { email } })
          }
          setPassword(''); setConfirmation(''); setDone(true)
        } catch (failure) { setError(failure instanceof Error ? failure.message : 'Não foi possível continuar.') }
        finally { setBusy(false) }
      }}>
        {!link?.token && <label className="block space-y-2">E-mail<Input type="email" autoComplete="email" required value={email} onChange={e => setEmail(e.target.value)} /></label>}
        {link?.token && link.purpose !== 'verify' && <>
          <label className="block space-y-2">Nova senha<Input type="password" autoComplete="new-password" minLength={12} required value={password} onChange={e => setPassword(e.target.value)} /></label>
          <label className="block space-y-2">Confirme a senha<Input type="password" autoComplete="new-password" minLength={12} required value={confirmation} onChange={e => setConfirmation(e.target.value)} /></label>
        </>}
        {error && <p role="alert" className="text-destructive">{error}</p>}
        <Button disabled={busy} type="submit">{busy ? 'Aguarde...' : 'Continuar'}</Button>
      </form>}
      <p className="text-sm text-muted-foreground">Links de acesso expiram e só podem ser usados uma vez.</p>
      {link && !done && <button type="button" className="text-sm underline" onClick={() => { clearAccessLink(storage); window.history.replaceState(null, '', window.location.pathname); setLink(null); setPassword(''); setConfirmation(''); setError('') }}>Descartar este link</button>}
    </section>
  </main>
}

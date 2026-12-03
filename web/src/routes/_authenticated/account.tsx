import { createFileRoute } from '@tanstack/react-router'
import { useState } from 'react'
import { useAccountAccess } from '@/hooks/use-account-access'
import { api } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

export const Route = createFileRoute('/_authenticated/account')({ component: AccountPage })
function AccountPage() {
  const account = useAccountAccess()
  const [currentPassword, setCurrent] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  return <section className="space-y-8 max-w-2xl">
    <h1 className="text-3xl font-bold">Minha conta</h1>
    {account.isPending ? <p>Carregando acesso...</p> : account.error ? <p role="alert">Não foi possível verificar seu acesso.</p> : account.data && <div className="border rounded-xl p-6 space-y-3">
      <h2 className="font-bold">Plano Individual — R$ 29/mês</h2>
      <p>{account.data.active ? account.data.kind === 'pilot' ? 'Piloto gratuito ativo' : 'Acesso ativo' : 'Acesso somente para leitura'}</p>
      {account.data.activeUntil && <p>Válido até {new Date(account.data.activeUntil).toLocaleString('pt-BR')}</p>}
      <p>Templates: {account.data.usage.templates || 0}/{account.data.quotas.templates}</p>
      <p>PDFs: {account.data.usage.pdf || 0}/{account.data.quotas.pdf}</p>
      <p className="text-sm text-muted-foreground">Cobranças e importação de arquivos ainda não estão disponíveis neste piloto.</p>
      <p>Armazenamento: {((account.data.usage.storageBytes || 0) / (1024 * 1024)).toFixed(1)} / {account.data.quotas.storageBytes / (1024 * 1024)} MiB</p>
      <p>Páginas importadas: {account.data.usage.importPages || 0}/{account.data.quotas.importPages}</p>
      {!account.data.active && <p>Seus templates continuam preservados. Criação, edição e geração exigem acesso ativo.</p>}
    </div>}
    <form className="border rounded-xl p-6 space-y-4" onSubmit={async event => {
      event.preventDefault(); setBusy(true); setError('')
      try {
        await api.post('/account/password', { body: { currentPassword, password } })
        window.location.replace('/auth/login')
      } catch (failure) { setError(failure instanceof Error ? failure.message : 'Falha ao alterar senha.') }
      finally { setBusy(false) }
    }}>
      <h2 className="font-bold">Alterar senha</h2>
      <p className="text-sm">Todas as sessões serão encerradas.</p>
      <label className="block">Senha atual<Input type="password" autoComplete="current-password" value={currentPassword} required onChange={e => setCurrent(e.target.value)} /></label>
      <label className="block">Nova senha<Input type="password" autoComplete="new-password" minLength={12} value={password} required onChange={e => setPassword(e.target.value)} /></label>
      {error && <p role="alert" className="text-destructive">{error}</p>}
      <Button type="submit" disabled={busy}>Alterar senha</Button>
    </form>
  </section>
}

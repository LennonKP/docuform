# Acesso e operação do piloto

`SIGNUP_ENABLED` aceita apenas `true`; qualquer outro valor fecha o cadastro. Terraform mantém o padrão `false`. `CONVERSIONS_ENABLED=false` interrompe geração de PDF sem apagar documentos.

## Convites

Executar `/app/admin` em ambiente privado, com a URL direta **do banco Docuform** em `DATABASE_URL`:

```sh
admin -action invite -email pessoa@example.com -name Pessoa -days 30 \
  -app-url https://docuform-hxd76vntpa-rj.a.run.app -output /caminho/privado/convite.json
```

O arquivo deve ser novo e é criado com permissão `0600`. Contém um link secreto de uso único válido por 24 horas. Não enviar para logs, issues ou commit. O token é levado no fragmento do navegador, removido da barra após guardar temporariamente na mesma aba (sessionStorage, por até 30 minutos) e enviado somente no corpo do POST HTTPS. Recarregar a mesma aba mantém o formulário; confirmar ou descartar o link remove a cópia. Se o navegador impedir sessionStorage, o fragmento permanece para permitir recarregar. Não usar localStorage para esses links. A pessoa define uma senha de pelo menos 12 caracteres (máximo 72 bytes), depois faz login. O banco guarda somente o hash do token e o hash bcrypt da senha.

`-action grant` renova o piloto de uma conta existente; `-action block` bloqueia e revoga sessões. Usar endereço exato, conferir o projeto e registrar a razão fora dos logs de secrets. `-action cleanup` remove registros operacionais vencidos; não apaga documentos.

## Ambiente local

Após as migrations locais, criar o convite no container da API:

```sh
docker compose exec api /app/admin -action invite -email dev@example.com -name Dev \
  -days 30 -app-url http://localhost:3000 -output /tmp/local-invite.json
docker compose cp api:/tmp/local-invite.json /tmp/docuform-local-invite.json
```

O admin permite HTTP somente para localhost/127.0.0.1 quando `GO_ENV=development`. Abra o link do arquivo local para definir a senha. Banco e convite locais não dão acesso à produção.

## Sessões e acesso

Cookie HttpOnly, Secure em produção, SameSite=Lax; JWT HS256 com identificador único e sessão registrada no banco. Logout revoga a sessão no servidor. Troca de senha invalida sessões e links pendentes. Tokens anteriores à migração de sessões deixam de funcionar.

Concessões de piloto/pagamento têm início, término e revogação. A API consulta esse estado em cada operação protegida. Conta sem concessão ativa mantém leitura, sem edição ou conversão. Convite não equivale a cobrança. O piloto inicial é uma liberação manual; pagamentos ainda não estão habilitados.

Reservas de quota usam transação e lock da conta, compartilhados entre instâncias. Falha de conversão libera a reserva; solicitação repetida não consome uma segunda unidade. Limites de frequência são compartilhados no banco e permanecem mesmo se a conversão falhar. Reservas abandonadas expiram em dez minutos e são liberadas na próxima tentativa. Não há garantia de entrega de um PDF já produzido após uma conexão interrompida: reutilizar a chave retorna conflito sem cobrar de novo.

## E-mail

Recuperação e verificação precisam de `SMTP_HOST`, `SMTP_PORT` (padrão 587), `SMTP_FROM`, `SMTP_USERNAME`, `SMTP_PASSWORD` e `APP_URL`. O servidor SMTP deve suportar STARTTLS válido. Não há SMTP configurado inicialmente: a recuperação responde `503 mail_unavailable` enquanto SMTP não estiver configurado, e a interface explica a indisponibilidade sem oferecer envio. Com SMTP configurado, respostas são genéricas e não confirmam se uma conta existe. Convites administrativos continuam funcionando pela entrega privada do link.

## Rollback

Aplicar primeiro a imagem nova ao job de migração (`migration_image`) e executar o job. Somente após sucesso promover `app_image`. As tabelas são aditivas; não executar down em produção. Em contingência, manter `signup_enabled=false`, desativar conversões e considerar que uma aplicação anterior à migração de sessões não reconhece revogação de tokens. Preferir uma revisão corrigida da versão com sessões para rollback após usuários reais entrarem.

# Production deployment — 2026-10-07

Live application: https://docuform-hxd76vntpa-rj.a.run.app

## Infrastructure

- Dedicated GCP project: `docuform-prod-20261007` (number `201604375994`), attached to the existing billing account. Feedbacko was queried only for its billing account reference; its resources, IAM, API, and database were not changed.
- Cloud Run app and private Gotenberg, Artifact Registry, Cloud Build, build-source bucket, and Secret Manager are in São Paulo (`southamerica-east1`).
- App and Gotenberg scale to zero, with a maximum of three instances each. Gotenberg uses 1 CPU / 1 GiB; the app uses 1 CPU / 512 MiB. Cold starts are expected after inactivity.
- Neon project `curly-mode-42269040` (`docuform`), production branch `br-tiny-wind-b65gpi5g`, PostgreSQL 18, AWS São Paulo (`aws-sa-east-1`). The requested empty `neon.ts` was deployed successfully. Extra Neon services were not enabled.
- Separate secrets hold the pooled application URL, direct migration URL, and generated JWT key. Secret payloads are outside Terraform state. App and migration service accounts have separate secret access.
- Only the API service account can invoke private Gotenberg. Anonymous access returned HTTP 403; authenticated API-to-Gotenberg conversion succeeded.

Final image: `southamerica-east1-docker.pkg.dev/docuform-prod-20261007/docuform/api@sha256:aaf70ea3b8ff44b65c9e8c841102b227b0281a44c695a60b088061ee634acb78`. Cloud Build: `37108279-85df-4b63-ac6f-e26a84bc3582`.

## Migrations and verification

- Both migrations passed on a disposable Neon branch before production. That branch was deleted and deletion verified.
- Production Cloud Run migration execution `docuform-migrate-2ftm9` completed successfully.
- Backend tests, frontend build, TypeScript, Terraform validation, wizard syntax, calendar-date check, and required-field check passed.
- Production HTTP smoke checks passed: health/readiness, frontend routes, signup/login/logout, template creation/list/read/update, isolation between users, and real PDF conversion.
- Browser checks passed: login, template editing and saving, required-field validation on preview download, form filling, and PDF download. Extracted PDF text showed the entered name and `07/10/2026`.
- Browser logout initially retained cached dashboard content. The final revision forces navigation to the login page after logout, unloading cached user data. The corrected redirect passed a second production browser check; the full HTTP smoke test also passed again on the final image.
- Temporary smoke-test users and templates are removed after verification.

## Operations and follow-ups

Keep the ignored `infra/terraform/terraform.tfstate` and variables file with this checkout; do not reuse Feedbacko's state or backend. The ignored, mode-600 root `.env` contains CLI-managed Neon URLs and deployment references. Git, Docker, and Cloud Build exclude it. Scoped Neon MCP configuration uses OAuth and may require restarting the client.

- [ ] Configure a project-filtered billing budget alert and review actual GCP/Neon usage after launch. Scale-to-zero does not guarantee a zero bill; budget alerts do not cap spending.
- [ ] Split the frontend editor bundle (currently around 1.1 MB) and resolve existing repository-wide lint issues.
- [ ] Configure SMTP and verify password-recovery delivery; the flow is implemented but delivery is not configured.
- [ ] Add deletion/duplication controls to the frontend; authenticated deletion is implemented in the API.

The core document workflow is verified in production. This smoke test does not establish performance under load or coverage of every editor option.


# Proteção e piloto — 2026-10-08

## Publicado

- Cadastro público fechado por padrão, na API e na interface; `SIGNUP_ENABLED=false` em Terraform.
- P0 isolado publicado e validado nos dois caminhos de cadastro, sem criar cookie. Imagem de contingência: `api@sha256:23a5bc144d00625234e7f1f85916f10d9e23dcff5d97aa3b9875ded48143b3e2` no Artifact Registry do Docuform.
- Migração `00003_access.sql` validada na branch temporária `access-validation-20261008` antes de produção. Execução de produção `docuform-migrate-ckqxc` concluída com sucesso.
- Sessões revogáveis, convite de uso único, concessão de acesso, reserva compartilhada de quota, limite de frequência, validação de conteúdo e origem, headers de segurança e interruptor de conversões.
- Primeira imagem de acesso: `api@sha256:97d9c698186b77ce230a171a4bcac693a97ed7877aaacc0d6f1d60b975434f14`; build `4ef9477b-4996-4ad2-85b4-64c5fbab786b`.
- Smoke test HTTP de produção passou: convite/consumo único, login, status de plano, template, PDF real, repetição sem nova cobrança, limite de PDFs, expiração com leitura preservada e gravações negadas, exclusão e revogação server-side no logout. Fixtures removidas.
- Navegador: login, status do piloto/quotas e editor em modo de leitura após revogação passaram. Convite renderiza definição/confirmação de senha e remove fragmento da barra. Todas as contas descartáveis removidas.
- Somente `lennonporto@gmail.com` recebeu piloto gratuito de 30 dias. Convite privado local, com permissão `0600`, expira em 24 horas. Não foi consumido pelo agente; senha será definida pelo usuário.

## Pendências de ativação

Usuário informou que ainda não possui SMTP nem Mercado Pago. Recuperação/verificação por e-mail não têm entrega configurada. Pagamentos e importação de arquivos não foram habilitados. O cadastro continua fechado. Ver [roadmap](../development-plan.md) e [operação de acesso](access.md).

Não há ainda budget alert, limpeza agendada ou ensaio de restauração de backup. A cota de armazenamento contabiliza JSON/HTML dos templates; assets de importação exigirão contabilidade conjunta quando essa etapa for implementada.

Imagem final dos controles de acesso/armazenamento: `southamerica-east1-docker.pkg.dev/docuform-prod-20261007/docuform/api@sha256:a61aee7d40a8259e4b5931beb2e9ad2a2c6afbef17346538a2c501d92788d1ef`; build `cfbf3cd4-d872-4f54-950d-a96b1f9fc781`. Essa revisão reconfere acesso sob lock da conta nas gravações e rejeita criação de sessão se o hash da senha mudou desde a autenticação.

A verificação HTTP completa foi repetida com sucesso na imagem final. Saúde/readiness, cadastro fechado e Gotenberg privado foram reconferidos; a branch temporária Neon foi excluída e a produção foi preservada. Go tests/vet, build frontend/TypeScript, formato/validação Terraform e sintaxe do wizard passaram. O aviso de bundle grande permanece como pendência de performance.


## Correção do primeiro acesso e recuperação — 2026-10-08

Causa reproduzida: remover o fragmento do convite deixava o token somente no estado React; recarregar abria a recuperação comum. Além disso, recuperação retornava 202 mesmo sem SMTP, criando expectativa de e-mail.

Correção: link temporário no sessionStorage da mesma aba por até 30 minutos, removido ao confirmar/descartar; fragmento removido somente se o armazenamento funcionou. Links incompletos recebem instruções explícitas. Sem SMTP, API responde `503 mail_unavailable`; configuração de recuperação informa somente disponibilidade, e UI não mostra formulário de envio. Nenhuma credencial de SMTP foi criada e nenhum e-mail foi enviado.

Go tests/vet, quatro testes de links, build/TypeScript e prévia do navegador passaram. A prévia verificou convite após reload, remoção após confirmação e mensagens para ausência de SMTP/link incompleto. Convite original de Lennon foi conferido sem consumo: estava válido, não utilizado e aguardando definição de senha. Foi fornecido também um arquivo de texto privado com a URL completa para evitar perder o fragmento ao abrir o link.


Correção publicada via Terraform (somente imagem do app, zero recursos criados/removidos). Build `41fd1010-be7c-46ea-a4c0-70d2fe302a30`; imagem `southamerica-east1-docker.pkg.dev/docuform-prod-20261007/docuform/api@sha256:e3cd083394f6fd4dcf9596b49839fb0d1e2ae5634288195a37bb7fb1e58d1342`. Verificação de produção passou: recuperação desabilitada/503, ausência de formulário de envio, convite preservado após reload, definição real de senha, remoção do token temporário e login. Conta descartável removida; conta/convite de Lennon não foram consumidos pelos testes.

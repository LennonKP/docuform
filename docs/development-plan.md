# Roadmap de produção

A fila de execução, dependências e critérios de conclusão estão no [backlog](backlog.md). Este plano mantém os requisitos acordados e as checklists por frente.

## Decisões

- Cadastro público fechado até pagamentos e limites estarem validados.
- Piloto inicial somente para Lennon (`lennonporto@gmail.com`), por 30 dias, com convite de uso único e senha escolhida pelo próprio usuário.
- Plano Individual: R$ 29 por mês; 100 templates armazenados, 100 PDFs e 200 páginas importadas por período. Armazenamento: 100 MiB por conta.
- Cartão recorrente via Mercado Pago; Pix avulso libera um mês. Pix não é recorrente.
- Documentos permanecem disponíveis para leitura após expiração. Edição, importação e geração exigem acesso ativo.
- Infraestrutura e banco exclusivos do Docuform. Nunca usar o estado Terraform, serviços, secrets ou banco do Feedbacko.

## P0 — contenção imediata

- [x] Cadastro bloqueado por padrão na API, inclusive chamadas diretas.
- [x] Configuração pública mínima e frontend sem ofertas de cadastro aberto/uso ilimitado.
- [x] Build e deploy separados da evolução seguinte.
- [x] Testes de produção: dois caminhos de cadastro, ausência de cookie, configuração, saúde e frontend.
- [x] Página de cadastro fechada conferida no navegador.

## P1 — acesso, sessões e quotas

- [x] Migração aditiva: sessões revogáveis, convites, concessões de acesso, reservas e limites compartilhados no Postgres.
- [x] Convite sem senha enviada, com hash do token no banco e expiração de 24 horas.
- [x] Acesso ativo conferido pela API; sem acesso, leitura preservada.
- [x] Logout revoga sessão; troca/recuperação de senha revoga todas as sessões.
- [x] Geração: reserva atômica, teto do período, uma conversão por conta e cinco tentativas por minuto.
- [x] Limites de templates e armazenamento serializados por conta; acesso ativo reconferido dentro da transação.
- [x] Validação de JSON do editor, saneamento do HTML, limites de payload, validação de origem e headers de segurança.
- [x] Testes de concorrência, repetição, expiração e revogação em branch Neon descartável.
- [x] Deploy da migração antes da aplicação e smoke test de produção.
- [x] Emitir convite do único piloto autorizado.
- [ ] Configurar SMTP e validar entrega real de recuperação/verificação.
- [ ] Orçamento com filtro do projeto, alertas, limpeza periódica e restauração de backup ensaiada.

## P2 — importação de documentos

- [ ] Schema Tiptap único para editor, preenchimento, preview e PDF, com imagens e tabelas (inclusive células mescladas).
- [ ] Upload/arrastar DOCX, ODT e PDF; job assíncrono e revisão antes de confirmar um novo template.
- [ ] Pandoc privado para DOCX/ODT; Docling com OCR local pt/en para PDF. Sem converter pago e sem carregar URLs externas.
- [ ] GCS privado e autorização de assets; imagens próprias embutidas na conversão PDF.
- [ ] Cloud Tasks e worker em São Paulo: mínimo zero, máximo uma instância, concorrência um, 2 CPUs/4 GiB.
- [ ] Upload 10 MiB, PDF 20 páginas, expansão de arquivo 100 MiB, timeout cinco minutos.
- [ ] Contabilizar páginas físicas de PDF; DOCX/ODT por caracteres (3.000/página, mínimo uma).
- [ ] Remover original ao terminar; drafts/assets não confirmados expiram em 24 horas.
- [ ] Fixtures reais: listas, tabelas, imagens, OCR, arquivos corrompidos, zip bomb, isolamento, quotas e confirmação idempotente.

## P3 — pagamentos

- [ ] Checkout hospedado de assinatura em cartão e Pix avulso de R$29.
- [ ] Webhook assinado, consulta autenticada ao provedor, validação de valor/moeda/conta/ambiente e eventos idempotentes.
- [ ] Liberar somente pagamento aprovado; assinatura autorizada, redirecionamento e Pix pendente não liberam acesso.
- [ ] Cancelamento mantém período pago; estorno/chargeback revoga concessão correspondente.
- [ ] Histórico, conciliação diária e comando operacional de revisão.
- [ ] Credenciais de produção e sandbox configuradas exclusivamente por secrets.
- [ ] Validar cenários de cobrança antes de permitir clientes pagantes.

## P4 — produto e apresentação

- [x] Menu móvel e página de conta/plano.
- [ ] Excluir/duplicar templates, confirmação de alterações não salvas e exemplo de onboarding.
- [ ] Separar bundle do editor e corrigir lint.
- [ ] Guia de uso, arquitetura, operações, screenshots e demonstração para portfólio.
- [ ] Landing com preço/limites e política de privacidade/termos revisados.
- [ ] Revisitar nome e identidade depois de validar a experiência principal.

## Gates de publicação

Cada etapa usa build identificável, migração validada em branch isolada e smoke test. Nunca reabrir cadastro como parte de um deploy incidental. Rollback de aplicação não remove tabelas nem documentos. A revisão P0 com cadastro fechado é a referência de contingência.

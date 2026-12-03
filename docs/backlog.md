# Backlog Docuform

Atualizado em 08/10/2026. Piloto em produção; primeiro acesso confirmado pelo usuário.

Este documento organiza a fila de execução. [Plano de desenvolvimento](development-plan.md) contém os requisitos detalhados; [status de produção](operations/deployment-status.md) registra deploys e verificações; [operação de acesso](operations/access.md) explica convites e controles.

## Regras do produto

- Cadastro público permanece fechado. Novas contas entram somente por convite autorizado.
- Piloto inicial de 30 dias somente para Lennon. Reemitir acesso não deve renovar o piloto ou zerar quotas incidentalmente.
- Plano previsto: R$29/mês, 100 templates, 100 PDFs e 200 páginas importadas por período; 100 MiB por conta.
- Cartão recorrente; Pix avulso libera um mês, sem recorrência de Pix.
- Sem acesso ativo: documentos preservados para leitura; criação, edição, importação e geração bloqueadas.
- Importação deve priorizar conteúdo editável, listas, tabelas e imagens. Paginação idêntica ao original não é uma promessa.
- Manter Gotenberg privado para geração de PDF. Pandoc/Docling são a direção aprovada para importação; validar comportamento e versões na implementação.
- Usar infraestrutura e banco próprios do Docuform em São Paulo. Não alterar recursos, secrets, IAM, banco ou estado Terraform do Feedbacko.

## Como iterar

**Prioridades:** P0 = proteger produção/dados; P1 = fluxo principal ou requisito para vender; P2 = experiência e manutenção; P3 = evolução posterior.

**Estados:** Pronto = pode começar; Planejado = depende de outra entrega; Aguardando configuração = depende de conta/credencial externa; Adiado = fora da próxima rodada.

Uma iteração entrega um resultado utilizável, com critérios cumpridos, documentação atualizada e verificação do fluxo afetado. Só conta como entregue em produção depois do deploy e da conferência. Não acumular mudanças de schema, worker, pagamentos e identidade em um único deploy.

Ao iniciar um cartão, marcar **Em andamento**. Ao terminar, mover para **Entregues**, registrar revisão/deploy no status de produção e atualizar as checklists do plano. Bugs que impedem acesso, causam perda de dados ou contornam limites interrompem a fila.

## Entregues

- Cadastro público fechado na API e na interface.
- Convite privado de uso único e definição da própria senha.
- Correção do convite após recarregar; recuperação sem SMTP informa indisponibilidade.
- Sessões revogáveis, logout no servidor e invalidação de sessões ao trocar senha.
- Piloto individual, leitura após expiração e bloqueios de escrita/geração na API.
- Quotas transacionais de templates, PDFs e armazenamento de JSON/HTML; limites de frequência e concorrência de conversão.
- Validação inicial de conteúdo, saneamento de HTML, validação de origem e headers de segurança.
- Menu móvel, página de conta/plano e exclusão de template na API.
- Infraestrutura isolada por Terraform, Neon dedicado e Gotenberg privado; deploy e fluxo de PDF verificados.

SMTP, pagamentos, importação e interface de exclusão/duplicação **ainda não estão entregues**. A quota de assets da futura importação ainda precisa ser integrada à quota de armazenamento existente.

## Próximas iterações

| Rodada | Resultado | Cartões | Gate de publicação |
|---|---|---|---|
| Manutenção da produção | Custos visíveis, dados recuperáveis e operação monitorada | DF-001, DF-002, DF-003 | Concluir antes de publicar o novo worker de importação |
| **1 — próxima** | Editor preparado para importar, gestão básica de templates e proteção do trabalho em andamento | DF-010, DF-011, DF-012 | Fluxo criar → editar → preencher → PDF sem regressão |
| 2 | Assets próprios e processamento assíncrono privado | DF-020, DF-021 | IAM, isolamento de contas, quotas e limites de instâncias verificados |
| 3 | Importação DOCX/ODT por upload ou arrastar, revisão e confirmação | DF-022, DF-023, DF-026 | Documentos de referência aprovados; limites, falhas e limpeza verificados |
| 4 | Importação PDF com texto; depois PDF escaneado com OCR | DF-024; depois DF-025 | Distinguir PDFs suportados; qualidade e custo medidos antes de ampliar |
| Comercial | E-mail transacional, pagamento e conciliação | DF-030 a DF-035 | Depende das contas externas; somente pagamento confirmado libera acesso |
| Apresentação e lançamento | Onboarding, performance, documentação e oferta coerente | DF-013, DF-040, DF-041, DF-042; depois DF-050 | Funcionalidades anunciadas prontas, pendências críticas encerradas |

As rodadas comerciais podem avançar quando as contas estiverem disponíveis. Elas não bloqueiam o desenvolvimento da importação para o piloto. DF-036 entra quando houver necessidade de convidar ou atender outras pessoas. Identidade visual fica para uma rodada posterior.

## Produção e operação

### DF-001 — Orçamento e alertas de custo

**P0 · Pronto**

- Criar orçamento com filtro exclusivo do projeto Docuform, valor configurável e destinatários definidos.
- Registrar como conferir uso de Cloud Run, builds, storage e Neon, incluindo limites que não são cobertos por orçamento GCP.
- Conferir mínimo zero/máximo de instâncias e informar que alertas não interrompem gastos.
- Atualizar estimativa antes de publicar worker/OCR; não ativar novos serviços no Feedbacko.

### DF-002 — Backup e restauração

**P0 · Pronto**

- Documentar a recuperação disponível no plano Neon utilizado e definir retenção e frequência de backup.
- Automatizar a estratégia escolhida com acesso mínimo e destino privado, sem credentials em logs/estado Terraform.
- Restaurar em ambiente isolado e conferir contas, templates e acesso; nunca ensaiar sobre produção.
- Incluir assets na estratégia quando DF-020 entrar; registrar procedimento, duração observada e responsável pela recuperação.

### DF-003 — Monitoramento e limpeza periódica

**P0 · Pronto**

- Alertar sobre indisponibilidade, falhas de conversão e jobs presos; definir limiares para o tráfego real.
- Logs com identificadores técnicos, duração e resultado, sem senha, token de convite, documento ou credencial.
- Agendar limpeza de sessões, links e limites vencidos; observar/liberar reservas abandonadas com segurança.
- Runbook para bloquear uma conta, pausar conversões, investigar falhas e recuperar serviço sem reabrir cadastro.

## Editor e experiência do piloto

### DF-010 — Schema compartilhado e validação completa do editor

**P1 · Pronto · Próxima iteração**

- Reutilizar a mesma configuração Tiptap em edição, preenchimento, preview e HTML enviado ao PDF.
- Suportar listas, formatação, tabelas, cabeçalhos e células mescladas; preparar nós de imagem para assets autorizados.
- Validar tipos, atributos, estrutura e limites do JSON, inclusive campos dinâmicos; rejeitar conteúdo capaz de quebrar o editor.
- Salvar/reabrir sem perder conteúdo; manter substituição e validação dos campos dinâmicos.
- Conferir tabelas e listas no PDF. Imagens enviadas pelo usuário dependem de DF-020; não liberar URLs externas como atalho.

### DF-011 — Excluir e duplicar templates na interface

**P1 · Pronto · Próxima iteração**

- Excluir somente após confirmação explícita; atualizar lista e quota sem exigir reload.
- Duplicar em um novo ID, mantendo o original e sugerindo nome para a cópia.
- Respeitar titularidade, acesso ativo e quotas; apresentar erros claros quando uma operação for negada.
- Em modo de leitura, preservar visualização e desabilitar ações de escrita.

### DF-012 — Alterações não salvas e mensagens de erro

**P1 · Pronto · Próxima iteração**

- Indicar alterações pendentes e confirmação real de salvamento.
- Avisar ao sair, voltar ou recarregar com alterações não salvas; não avisar após save confirmado.
- Manter conteúdo local quando o save falhar e explicar causas como quota, expiração ou indisponibilidade.
- Avisos e diálogos utilizáveis no celular e por teclado.

### DF-013 — Onboarding com documento de exemplo

**P2 · Planejado · Depende de DF-010**

- Exemplo com campos de texto, data e valor; orientar editar → preencher → gerar.
- Criar cópia na conta apenas por ação do usuário, respeitando quota.
- Estados vazios e orientação sobre os formatos de importação realmente disponíveis.
- Sem dados reais de clientes ou chamadas de conversão anônimas ilimitadas.

## Importação de documentos

### DF-020 — Assets privados e armazenamento por conta

**P1 · Planejado · Depende de DF-002 e DF-010**

- Bucket GCS privado, IAM mínimo e recursos em Terraform exclusivos do Docuform.
- Originais, drafts e imagens associados ao usuário; acesso a asset exige autorização do proprietário.
- Validar conteúdo/MIME e dimensões de imagens; bloquear fontes externas e referências não autorizadas.
- Somar assets à quota existente de 100 MiB sem corridas entre requisições.
- Incorporar imagens próprias na geração de PDF, sem fazer fetch de URLs fornecidas pelo documento.
- Limpeza não pode remover imagens ainda usadas em templates confirmados ou duplicados.

### DF-021 — Fila e worker privado de conversão

**P1 · Planejado · Depende de DF-001 e DF-003**

- Cloud Tasks e Cloud Run privados em São Paulo; chamada autenticada e contas de serviço separadas.
- Configuração inicial aprovada: mínimo zero, máximo uma instância, concorrência um, 2 CPUs/4 GiB; confirmar suficiência no ensaio.
- Timeout de processamento de cinco minutos; retries limitados e sem conversão/cobrança duplicada.
- Empacotar versões e modelos necessários; nenhuma instalação/download de modelo durante o processamento do documento.
- Flag para interromper novas importações e logs/status para identificar falhas sem expor conteúdo.

### DF-022 — Conversão DOCX e ODT para Tiptap

**P1 · Planejado · Depende de DF-010, DF-020 e DF-021**

- Pandoc em processo privado e limitado; converter representação intermediária para o schema aceito.
- Preservar texto, listas, tabelas, células mescladas, imagens e estilos suportados; sinalizar perdas conhecidas.
- Upload máximo 10 MiB e expansão máxima 100 MiB; rejeitar arquivo inválido, caminhos perigosos e referências externas.
- Estimar páginas por caracteres: 3.000 por página, mínimo uma; apresentar consumo antes da confirmação.
- DOCX e ODT de referência devem poder ser importados, editados, salvos e exportados em PDF.

### DF-023 — Jornada de upload, revisão e confirmação

**P1 · Planejado · Depende de DF-022**

- Upload por seleção/arrastar, com formatos e limites claros.
- `POST /api/imports` retorna 202; consulta do job por ID mostra fila, processamento, pronto, falha, expiração e confirmação.
- Revisar documento e avisos antes de confirmar um novo template; não sobrescrever o original.
- Status, draft e confirmação acessíveis somente ao proprietário.
- Confirmar repetidamente não cria múltiplos templates nem consome quota novamente.
- Reservar/contabilizar quota no servidor, reconferir acesso e limitar conversões concorrentes; falha libera reserva.

### DF-024 — Importação PDF com texto

**P1 · Planejado · Depende de DF-023**

- Docling local, máximo 20 páginas físicas e contabilização pelo número real de páginas.
- Produzir texto editável, listas, tabelas e imagens quando reconhecidos; exibir avisos de conversão.
- Identificar PDF que precisa de OCR e informar a limitação enquanto DF-025 não estiver disponível.
- Não prometer reprodução exata da paginação nem tratar uma imagem da página como documento editável.

### DF-025 — OCR de PDF escaneado

**P2 · Planejado · Depende de DF-024**

- OCR local português/inglês, com modelos empacotados e sem serviço de conversão pago.
- Mostrar avisos para reconhecimento incompleto, páginas ilegíveis e limites excedidos.
- Medir qualidade, memória, duração e custo com documentos de referência antes do deploy.
- Respeitar quotas, timeout e limites de instâncias já definidos; não aumentar recursos silenciosamente.

### DF-026 — Robustez e ciclo de vida da importação

**P1 · Planejado · Depende de DF-022 e DF-023 · Gate da rodada 3**

- Verificar listas, imagens, tabelas, acentos e campos existentes com amostras sem dados de clientes.
- Exercitar arquivo corrompido, expansão excessiva, referência externa, timeout, retry, conta expirada, quota e acesso entre usuários.
- Remover original após processamento; drafts/assets não confirmados expiram em 24 horas.
- Limpeza, confirmação e retries não podem apagar conteúdo confirmado ou cobrar duas vezes.
- Usar branch Neon isolada para migrations e ensaios; publicar para o piloto antes de oferecer a clientes.

## E-mail, acesso assistido e pagamentos

### DF-030 — E-mail transacional

**P1 · Aguardando configuração — usuário ainda não possui provedor SMTP**

- Definir provedor/remetente verificável e configurar credentials via secrets exclusivos do Docuform.
- Confirmar entrega real de convite, verificação e recuperação, com links de uso único.
- Confirmar expiração, revogação de sessões e respostas que não revelam se a conta existe.
- Se o serviço estiver indisponível, explicar o estado; não mostrar confirmação enganosa de envio.

### DF-031 — Configuração Mercado Pago

**P1 · Aguardando configuração — usuário ainda não possui conta/credentials**

- Criar/configurar conta e acessos de teste/produção; manter ambientes separados.
- Guardar token e segredo de webhook em Secret Manager, fora do Git e do estado Terraform.
- Documentar URLs de retorno/webhook e procedimento de troca de credentials.
- Consulta técnica à documentação oficial vigente faz parte da implementação antes de escolher endpoints/payloads.

### DF-032 — Pix avulso

**P1 · Planejado · Depende de DF-031 e DF-034**

- Cobrar R$29 em BRL, mostrar estado pendente/aprovado/expirado e instruções de pagamento.
- Pagamento aprovado libera um mês; Pix pendente ou retorno do navegador não libera acesso.
- Nova compra é uma ação explícita; não implementar recorrência de Pix.
- Identificar comprador e período de acesso no servidor; evitar dupla cobrança/liberação em retries.

### DF-033 — Assinatura em cartão

**P1 · Planejado · Depende de DF-031 e DF-034**

- Checkout hospedado e recorrência mensal de R$29; não armazenar dados de cartão no Docuform.
- Assinatura autorizada sem pagamento aprovado não ativa o plano.
- Cancelamento encerra futuras cobranças e mantém acesso até o fim do período pago.
- Falha/atraso de cobrança aparece na conta e não apaga documentos.

### DF-034 — Webhooks e concessão de acesso

**P1 · Planejado · Depende de DF-031**

- Verificar assinatura e consultar o recurso diretamente no provedor autenticado.
- Conferir usuário/referência, valor, BRL e ambiente; impedir associação com outra conta.
- Eventos duplicados ou fora de ordem não criam períodos/quota em duplicidade.
- Ativação exige pagamento aprovado; estorno/chargeback revoga a concessão correspondente.
- Registrar eventos e decisões para auditoria, sem credentials ou dados de cartão.

### DF-035 — Histórico, conciliação e validação comercial

**P1 · Planejado · Depende de DF-032, DF-033 e DF-034**

- Conta mostra pagamento, acesso e término do período com informações coerentes.
- Conciliação diária recupera eventos ausentes; comando administrativo permite revisão sem alterar docs.
- Exercitar aprovação, pendência, falha, cancelamento, estorno, chargeback, repetição e evento fora de ordem.
- Validar os fluxos reais de produção antes de oferecer a clientes pagantes.

### DF-036 — Administração do piloto e suporte de acesso

**P2 · Pronto**

- Listar contas e concessões com informação mínima; bloquear/desbloquear e revogar sessões com auditoria.
- Reemitir convite/reset sem renovar automaticamente o piloto ou zerar quota.
- Separar operação de liberar período da operação de recuperar acesso; exigir razão explícita para concessão manual.
- Preservar dados e impedir ações em projetos/bancos diferentes do Docuform.

## Performance, portfólio e lançamento

### DF-040 — Bundle do editor e lint

**P2 · Pronto**

- Carregar editor/conversão de HTML quando necessário; medir tamanho e carregamento antes/depois.
- Evitar dependências de editor no caminho inicial da landing/login.
- Corrigir lint e tipos pendentes, incluindo usos injustificados de `any`, sem regressão funcional.

### DF-041 — Documentação e demonstração de portfólio

**P2 · Pronto**

- Guia curto de editar, preencher, gerar, limites e recuperação; atualizar quando importação for entregue.
- Arquitetura, setup local, deploy, migrations, rollback e operações documentados com links válidos.
- Screenshots/demonstração com dados fictícios e indicação do que está realmente disponível.
- Não publicar secrets, links privados, dados pessoais ou uma conta compartilhada com conversões liberadas.

### DF-042 — Oferta, termos e privacidade

**P2 · Planejado · Depende da oferta efetivamente implementada**

- Landing com preço/limites reais, público-alvo, demonstração e estado do cadastro.
- Documentar tratamento de arquivos, retenção, exclusão, prestadores utilizados e condições de pagamento/cancelamento.
- Revisar textos antes da venda; não afirmar conformidade jurídica ou capacidades sem validação.
- CTA de compra/cadastro somente após os gates comerciais; manter acesso do piloto separado da oferta paga.

### DF-043 — Nome e identidade visual

**P3 · Adiado — após feedback do piloto e fluxo de importação**

- Avaliar posicionamento, diferenciação, nomes/domínios e identidade; decisão de nome pertence ao usuário.
- Aplicar identidade consistente em landing, app e comunicação com acessibilidade.
- Não renomear infraestrutura nem migrar contas/documentos como efeito incidental de uma mudança visual.

### DF-050 — Abrir cadastro e liberar venda

**P1 · Planejado · Depende de DF-001, DF-002, DF-003, DF-030, DF-035 e DF-042**

- Todas as funcionalidades anunciadas, incluindo importação quando oferecida, devem estar entregues e validadas.
- Nenhuma pendência crítica de acesso, isolamento, quotas, proteção de arquivos ou perda de dados.
- Conta nova sem pagamento aprovado não ganha conversão/edição; convites do piloto continuam restritos.
- Recuperação por e-mail operacional, pagamentos conferidos e suporte/monitoramento disponíveis.
- Reabertura é uma entrega explícita, com verificação e possibilidade de voltar a fechar cadastro; não ligar a flag incidentalmente.

## Definição de concluído

- Critérios do cartão cumpridos e evidência de verificação registrada, inclusive casos de falha relevantes.
- Se houver schema novo: migration aditiva ensaiada em branch isolada; aplicação publicada depois da migration.
- Se houver infraestrutura: Terraform revisado para o projeto Docuform, secrets fora do estado e custo atualizado.
- Quando publicado: revisão identificável, conferência do fluxo em produção e limpeza dos dados de teste.
- Cadastro fechado, acesso do piloto preservado e Feedbacko intacto, salvo decisão explícita futura.
- Backlog, plano, guia de uso e runbook atualizados conforme a mudança.

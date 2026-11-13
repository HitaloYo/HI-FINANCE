# Registro de Auditoria e Mensagem de Commit

## Mensagem Sugerida (Conventional Commits)

```git
feat(ui): implementar layout bento box com hierarquia visual de 4 niveis e sidebar

- Reestruturar painel financeiro no padrao Bento Grid 12 colunas modular (3x2)
- Implementar BentoSidebar vertical estreita com navegacao em icones táteis
- Criar BentoMainChartCard como foco de nivel 1 com metricas-chave e grafico de evolucao
- Criar BentoRecentTransactionsCard como foco de nivel 2 para transacoes recentes e rateios
- Criar BentoBudgetProgressCard com barras de progresso de categorias para nivel 3
- Criar BentoQuickActionsCard com botao grande de digitalizacao de talao e toggle de privacidade
- Criar BentoWalletsVerticalCard para nivel 4 com selecao de carteiras e saldos detalhados
- Reposicionar navegacao da sidebar com foco exclusivo em Curriculo e Financeiro no topo
- Manter botao de perfil inalterado no rodape e aumentar escala do avatar
- Mover botao de configuracoes e cartoes para o topo da pagina de financas
- Ativar travamento de scroll universal (useScrollLock) no modal de perfil e taloes
- Adicionar acoes rapidas de criacao (+ Receita, + Despesa, + Rateio) no card de Acao Recente
- Implementar aba Salario e Bicos com distincao de salario fixo e bicos avulsos categorizaveis
- Renomear aba e identificadores de rateios para DEVEDORES
- Suportar ciclo completo de criacao, edicao e exclusao (CRUD) para despesas, salarios e devedores
- Criar endpoints REST no backend para devedores (POST/PUT/DELETE /api/accounts/debtors)
- Remover funcionalidade de Digitalizacao de Talao Fiscal e componentes de OCR
- Excluir botao de rateio e simplificar card de Acoes Rapidas com foco em Renda, Despesa e Devedor
- Corrigir invocacao de exclusao HTTP em useApi e receiptsStore resolvendo erro de delete is not a function
- Executar exclusao atomica em transacao para devedores resolvendo violacao de chave estrangeira (787)
- Manter CRUD completo de Despesas, Salarios/Bicos e DEVEDORES abaixo de 235 linhas
```

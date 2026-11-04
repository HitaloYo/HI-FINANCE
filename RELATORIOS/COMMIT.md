# Rascunho de Commit

## Mensagem Sugerida (Conventional Commits)

```git
feat: implementar aplicação completa RH - DIGITAL (Backend Go + Frontend Nuxt 3)

- Backend (Fase 1):
  - Configurar servidor Fiber v2, SQLite sem CGO e GORM AutoMigrate
  - Criar módulos Talent Hub (Profiles, Resumes, Educations, Experiences, Skills)
  - Implementar exportação nativa de currículos em PDF e DOCX editável
  - Implementar lógica financeira (saldos por carteira, sync de mês idempotente e viabilidade de compras)
  - Criar endpoints de Tasks e seed completo de testes em cmd/seed/main.go

- Frontend (Fase 2):
  - Criar SPA Nuxt 3 com TypeScript, Pinia, Tailwind e Chart.js
  - Implementar Bento Grid moderno estilo Apple/macOS com paleta estrita (#e7edea, #ffc52c, #fb0c06, #030d4f, #ceecef)
  - Desenvolver módulo Talent Hub com upload de avatar, preview e editor dinâmico de currículos
  - Desenvolver módulo Financeiro com gráfico Donut, saldo por carteiras, metas futuras e extrato com baixa
  - Desenvolver gaveta lateral de tarefas rápidas integrada e toasts reativos
  - Garantir teto estrito de 300 linhas de código por arquivo em 100% da codebase
```

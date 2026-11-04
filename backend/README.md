# RH - DIGITAL | Backend API

Backend local de alta performance construído em **Go (Fiber v2)** com **SQLite (sem CGO)**, ORM **GORM** e motores de exportação documental nativos (**PDF** e **DOCX**).

---

## 🚀 Como Executar

### Pré-requisitos
- Go 1.21+ instalado.

### 1. Instalar dependências e compilar
```bash
cd backend
go mod tidy
```

### 2. (Opcional) Popular o banco com dados de teste
```bash
go run ./cmd/seed
```

### 3. Iniciar o servidor
```bash
go run ./cmd/server
```
O servidor inicializará em `http://localhost:8080`.

---

## 📡 Lista de Endpoints da API

### Saúde do Sistema
- `GET /api/health` - Verifica status do serviço e versão.

### Talent Hub (Perfis e Currículos)
- `GET /api/profiles` - Lista todos os perfis.
- `GET /api/profiles/:id` - Detalhes de um perfil.
- `POST /api/profiles` - Cria um perfil (suporta `multipart/form-data` com campo `foto`).
- `PUT /api/profiles/:id` - Atualiza perfil e foto.
- `DELETE /api/profiles/:id` - Remove perfil, currículos e arquivo de foto do disco.

- `GET /api/resumes/profile/:profileId` - Lista currículos do perfil com formações, experiências e skills carregadas.
- `GET /api/resumes/:id` - Busca currículo por ID.
- `POST /api/resumes` - Cria currículo com JSON aninhado.
- `PUT /api/resumes/:id` - Atualização transacional do currículo e itens aninhados.
- `DELETE /api/resumes/:id` - Remove currículo e itens em cascata.
- `GET /api/resumes/:id/export/pdf` - Gera e baixa currículo em PDF formatado com faixa e foto.
- `GET /api/resumes/:id/export/docx` - Gera e baixa currículo em Word (.docx) nativo e editável.

### Módulo Financeiro e Planejamento
- `GET /api/finance/summary?month=YYYY-MM` - Painel executivo consolidado com saldos por carteira, projeção, sobra mensal, gráfico donut por categoria, rendas com progresso, transações unificadas, contas pendentes e viabilidade de compras futuras.
- `POST /api/finance/sync-month?month=YYYY-MM` - Sincronização idempotente de receitas fixas e despesas recorrentes do mês anterior.

- `GET /api/finance/incomes?month=YYYY-MM` - Lista rendas do mês.
- `POST /api/finance/incomes` - Cadastra renda.
- `PUT /api/finance/incomes/:id` - Atualiza renda.
- `DELETE /api/finance/incomes/:id` - Remove renda.
- `PATCH /api/finance/incomes/:id/toggle-received` - Alterna status de recebimento.

- `GET /api/finance/expenses?month=YYYY-MM` - Lista despesas do mês.
- `POST /api/finance/expenses` - Cadastra despesa (valor total calculado no backend).
- `PUT /api/finance/expenses/:id` - Atualiza despesa.
- `DELETE /api/finance/expenses/:id` - Remove despesa.
- `PATCH /api/finance/expenses/:id/toggle-paid` - Alterna status de quitação.

- `GET /api/finance/future-purchases` - Lista planejamento de compras futuras.
- `POST /api/finance/future-purchases` - Cria planejamento de compra.
- `PUT /api/finance/future-purchases/:id` - Atualiza meta ou valor reservado.
- `DELETE /api/finance/future-purchases/:id` - Remove compra futura.

### Lista de Afazeres (Tasks)
- `GET /api/tasks` - Lista tarefas.
- `POST /api/tasks` - Cria tarefa.
- `PATCH /api/tasks/:id/toggle` - Alterna status concluída.
- `DELETE /api/tasks/:id` - Remove tarefa.

---

## 🧪 Exemplos de Requisição com cURL

### 1. Health Check
```bash
curl -X GET http://localhost:8080/api/health
```

### 2. Criar Perfil com Upload de Foto
```bash
curl -X POST http://localhost:8080/api/profiles \
  -F "nomeCompleto=Ana Clara Lima" \
  -F "email=ana.clara@exemplo.com" \
  -F "telefone=(11) 99999-8888" \
  -F "cidade=São Paulo - SP" \
  -F "linkedIn=linkedin.com/in/anaclara" \
  -F "gitHub=github.com/anaclara" \
  -F "foto=@/caminho/para/foto.png"
```

### 3. Criar Currículo Aninhado
```bash
curl -X POST http://localhost:8080/api/resumes \
  -H "Content-Type: application/json" \
  -d '{
    "profileId": 1,
    "tituloCurriculo": "Engenheira de Software Frontend",
    "resumoProfissional": "Especialista em Vue 3, Nuxt e TypeScript.",
    "educations": [
      {
        "instituicao": "USP",
        "curso": "Sistemas de Informação",
        "nivel": "Superior",
        "dataInicio": "2018-02",
        "dataConclusaoOuPrevisao": "2022-12",
        "emAndamento": false
      }
    ],
    "experiences": [
      {
        "empresa": "Tech Company",
        "cargo": "Desenvolvedora Frontend",
        "dataInicio": "2021-01",
        "atual": true,
        "descricaoAtividades": "Desenvolvimento do frontend da plataforma."
      }
    ],
    "skills": [
      {"nome": "Vue 3", "tipo": "HardSkill", "nivel": "Avancado"},
      {"nome": "Comunicação", "tipo": "SoftSkill", "nivel": "Avancado"}
    ]
  }'
```

### 4. Exportar Currículo em PDF e DOCX
```bash
# Baixar PDF
curl -O -J http://localhost:8080/api/resumes/1/export/pdf

# Baixar Word editável
curl -O -J http://localhost:8080/api/resumes/1/export/docx
```

### 5. Resumo Financeiro e Sincronização de Mês
```bash
# Resumo do mês
curl -X GET "http://localhost:8080/api/finance/summary?month=2026-11"

# Sincronização idempotente do mês
curl -X POST "http://localhost:8080/api/finance/sync-month?month=2026-11"
```

### 6. Alternar Quitação de Despesa
```bash
curl -X PATCH http://localhost:8080/api/finance/expenses/1/toggle-paid
```

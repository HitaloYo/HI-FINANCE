import test, { afterEach, beforeEach } from 'node:test'
import assert from 'node:assert/strict'
import { useApi } from '../composables/useApi.ts'

const fetchOriginal = globalThis.fetch
const runtimeConfigOriginal = globalThis.useRuntimeConfig

// Stub de configuracao: fornece apiBase deterministico sem depender do runtime Nuxt.
function instalarRuntimeConfigStub(apiBase = 'http://api.teste.local') {
  globalThis.useRuntimeConfig = () => ({ public: { apiBase } })
}

// Stub de transporte HTTP: devolve respostas fixas para validar entradas e tratamento de erros.
function criarFetchStub({ status = 200, jsonBody = null, jsonThrows = false } = {}) {
  return async () => ({
    ok: status >= 200 && status < 300,
    status,
    async json() {
      if (jsonThrows) throw new Error('Resposta nao JSON')
      return jsonBody
    }
  })
}

// Spy de transporte HTTP: registra detalhes das chamadas realizadas sem alterar a logica do cliente.
function criarFetchSpy(respostaPadrao = { ok: true, status: 200, async json() { return { ok: true } } }) {
  const chamadas = []
  const fn = async (url, options = {}) => {
    chamadas.push({
      url,
      method: options.method,
      headers: options.headers,
      body: options.body
    })
    return respostaPadrao
  }
  return { fn, chamadas }
}

// Mock de transporte HTTP: define expectativas de contrato e valida invocacao exata ao final.
function criarFetchMock() {
  const expectativas = []
  const recebidas = []

  return {
    esperar(method, url, resposta = { ok: true, status: 204, async json() { return null } }) {
      expectativas.push({ method, url, resposta })
    },
    fn: async (url, options = {}) => {
      const indice = recebidas.length
      recebidas.push({ url, method: options.method })
      const exp = expectativas[indice]
      if (!exp) {
        throw new Error(`Chamada inesperada: ${options.method} ${url}`)
      }
      return exp.resposta
    },
    verificar() {
      assert.equal(recebidas.length, expectativas.length, 'Numero de chamadas HTTP divergiu do contrato')
      for (let i = 0; i < expectativas.length; i++) {
        assert.equal(recebidas[i].method, expectativas[i].method)
        assert.equal(recebidas[i].url, expectativas[i].url)
      }
    }
  }
}

beforeEach(() => {
  instalarRuntimeConfigStub()
})

afterEach(() => {
  globalThis.fetch = fetchOriginal
  if (runtimeConfigOriginal === undefined) {
    delete globalThis.useRuntimeConfig
  } else {
    globalThis.useRuntimeConfig = runtimeConfigOriginal
  }
})

test('[Stub] get retorna payload JSON desserializado em resposta 200', async () => {
  globalThis.fetch = criarFetchStub({
    status: 200,
    jsonBody: { status: 'ok', saldoLivre: 150000 }
  })

  const api = useApi()
  const res = await api.get('/api/finance/summary')

  assert.deepEqual(res, { status: 'ok', saldoLivre: 150000 })
})

test('[Stub] propaga mensagem de erro vinda do JSON do backend em respostas 4xx', async () => {
  globalThis.fetch = criarFetchStub({
    status: 400,
    jsonBody: { error: 'O nome do cartao e obrigatorio' }
  })

  const api = useApi()
  await assert.rejects(
    () => api.post('/api/finance/cards', { nome: '' }),
    { message: 'O nome do cartao e obrigatorio' }
  )
})

test('[Stub] aplica fallback de mensagem quando erro 500 nao retorna JSON valido', async () => {
  globalThis.fetch = criarFetchStub({ status: 500, jsonThrows: true })

  const api = useApi()
  await assert.rejects(
    () => api.get('/api/finance/summary'),
    { message: 'Erro HTTP 500' }
  )
})

test('[Stub] retorna null em respostas 204 No Content', async () => {
  globalThis.fetch = criarFetchStub({ status: 204 })

  const api = useApi()
  const res = await api.del('/api/finance/expenses/10')

  assert.equal(res, null)
})

test('[Spy] post com objeto JSON define Content-Type application/json e serializa corpo', async () => {
  const spy = criarFetchSpy()
  globalThis.fetch = spy.fn

  const api = useApi()
  await api.post('api/finance/expenses', { descricao: 'Internet', valorUnitarioCentavos: 9990 })

  assert.equal(spy.chamadas.length, 1)
  assert.equal(spy.chamadas[0].url, 'http://api.teste.local/api/finance/expenses')
  assert.equal(spy.chamadas[0].method, 'POST')
  assert.equal(spy.chamadas[0].headers.get('Content-Type'), 'application/json')
  assert.equal(spy.chamadas[0].body, JSON.stringify({ descricao: 'Internet', valorUnitarioCentavos: 9990 }))
})

test('[Spy] post com FormData preserva multipart sem sobrescrever Content-Type', async () => {
  const spy = criarFetchSpy()
  globalThis.fetch = spy.fn

  const form = new FormData()
  form.append('mes', '2026-12')

  const api = useApi()
  await api.post('/api/finance/statements', form)

  assert.equal(spy.chamadas.length, 1)
  assert.equal(spy.chamadas[0].headers.has('Content-Type'), false)
  assert.equal(spy.chamadas[0].body, form)
})

test('[Mock] del e patch obedecem contrato exato de metodo e rota de saida', async () => {
  const mock = criarFetchMock()
  mock.esperar('PATCH', 'http://api.teste.local/api/finance/expenses/42/toggle-paid', {
    ok: true,
    status: 200,
    async json() { return { id: 42, quitada: true } }
  })
  mock.esperar('DELETE', 'http://api.teste.local/api/finance/expenses/42', {
    ok: true,
    status: 204,
    async json() { return null }
  })
  globalThis.fetch = mock.fn

  const api = useApi()
  const atualizado = await api.patch('/api/finance/expenses/42/toggle-paid')
  const removido = await api.del('/api/finance/expenses/42')

  assert.deepEqual(atualizado, { id: 42, quitada: true })
  assert.equal(removido, null)
  mock.verificar()
})

test('[Stub] getFileUrl resolve caminhos relativos, absolutos e vazios usando apiBase', () => {
  instalarRuntimeConfigStub('http://127.0.0.1:8081')
  const api = useApi()

  assert.equal(api.getFileUrl('/uploads/recibo.png'), 'http://127.0.0.1:8081/uploads/recibo.png')
  assert.equal(api.getFileUrl('uploads/recibo.png'), 'http://127.0.0.1:8081/uploads/recibo.png')
  assert.equal(api.getFileUrl('https://cdn.exemplo.com/a.pdf'), 'https://cdn.exemplo.com/a.pdf')
  assert.equal(api.getFileUrl(null), '')
})

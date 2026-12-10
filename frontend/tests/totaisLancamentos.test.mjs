import test from 'node:test'
import assert from 'node:assert/strict'
import { calcularTotaisLancamentos, ehCarteiraVale } from '../utils/totaisLancamentos.ts'

test('ehCarteiraVale identifica apenas beneficios VA, VR e VT', () => {
  assert.equal(ehCarteiraVale('VA'), true)
  assert.equal(ehCarteiraVale('VR'), true)
  assert.equal(ehCarteiraVale('VT'), true)
  assert.equal(ehCarteiraVale('Salario'), false)
  assert.equal(ehCarteiraVale('Extra'), false)
  assert.equal(ehCarteiraVale('Livre'), false)
})

test('calcularTotaisLancamentos separa entradas da conta, pendentes e vales', () => {
  const totais = calcularTotaisLancamentos([
    { tipo: 'entrada', carteira: 'Salario', valor: 208852, ok: true },
    { tipo: 'entrada', carteira: 'Extra', valor: 10000, ok: true },
    { tipo: 'entrada', carteira: 'Extra', valor: 15000, ok: false },
    { tipo: 'entrada', carteira: 'VA', valor: 89000, ok: true },
    { tipo: 'entrada', carteira: 'VT', valor: 56000, ok: true },
    { tipo: 'saida', carteira: 'Livre', valor: 53321, ok: true },
    { tipo: 'saida', carteira: 'VA', valor: 22597, ok: true },
    { tipo: 'saida', carteira: 'VT', valor: 24408, ok: true }
  ])

  assert.equal(totais.entradasConta, 233852)
  assert.equal(totais.entradasContaRecebidas, 218852)
  assert.equal(totais.entradasContaPendentes, 15000)
  assert.equal(totais.entradasVales, 145000)
  assert.equal(totais.saidasConta, 53321)
  assert.equal(totais.saidasVales, 47005)
})

test('calcularTotaisLancamentos retorna tudo zerado para lista vazia', () => {
  assert.deepEqual(calcularTotaisLancamentos([]), {
    entradasConta: 0,
    entradasContaRecebidas: 0,
    entradasContaPendentes: 0,
    entradasVales: 0,
    saidasConta: 0,
    saidasVales: 0
  })
})

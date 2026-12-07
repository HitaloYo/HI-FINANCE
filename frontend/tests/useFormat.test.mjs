import test from 'node:test'
import assert from 'node:assert/strict'
import {
  centavosToReais,
  formatBRL,
  formatDateBR,
  formatMonthBR,
  reaisToCentavos
} from '../composables/useFormat.ts'

test('reaisToCentavos converte formatos monetarios brasileiros e decimais', () => {
  assert.equal(reaisToCentavos('1.250,50'), 125050)
  assert.equal(reaisToCentavos('R$ 89,90'), 8990)
  assert.equal(reaisToCentavos(42.5), 4250)
  assert.equal(reaisToCentavos(''), 0)
  assert.equal(reaisToCentavos('invalido'), 0)
})

test('centavosToReais converte inteiros em centavos para reais e trata vazios', () => {
  assert.equal(centavosToReais(15099), 150.99)
  assert.equal(centavosToReais(0), 0)
  assert.equal(centavosToReais(null), 0)
})

test('formatBRL formata valores em reais e aplica fallback para nulos', () => {
  const normalizarEspacos = (s) => s.replace(/\u00a0/g, ' ')
  assert.equal(normalizarEspacos(formatBRL(123456)), 'R$ 1.234,56')
  assert.equal(normalizarEspacos(formatBRL(null)), 'R$ 0,00')
  assert.equal(normalizarEspacos(formatBRL(undefined)), 'R$ 0,00')
})

test('formatDateBR e formatMonthBR formatam datas ISO e meses corretamente', () => {
  assert.equal(formatDateBR('2026-12-06'), '06/12/2026')
  assert.equal(formatDateBR('2026-12'), 'DEZ-2026')
  assert.equal(formatDateBR(''), '-')
  assert.equal(formatMonthBR('2026-01'), 'JAN-2026')
  assert.equal(formatMonthBR('invalido'), 'invalido')
})

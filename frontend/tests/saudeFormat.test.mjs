import test from 'node:test'
import assert from 'node:assert/strict'
import {
  estiloPrioridadeSugestao,
  estiloStatusSaude,
  formatarLiquidez,
  formatarSobrevivencia
} from '../utils/saudeFormat.ts'

test('estiloStatusSaude classifica saudavel, atencao e risco', () => {
  assert.equal(estiloStatusSaude('saudavel').rotulo, 'Saudável')
  assert.equal(estiloStatusSaude('risco').rotulo, 'Risco')
  assert.equal(estiloStatusSaude('atencao').rotulo, 'Atenção')
  assert.equal(estiloStatusSaude('outro').rotulo, 'Atenção')
})

test('estiloPrioridadeSugestao mapeia alta, positiva e media', () => {
  assert.equal(estiloPrioridadeSugestao('alta').rotulo, 'Prioridade alta')
  assert.equal(estiloPrioridadeSugestao('positiva').rotulo, 'Oportunidade')
  assert.equal(estiloPrioridadeSugestao('media').rotulo, 'Ajuste recomendado')
})

test('formatarLiquidez e formatarSobrevivencia formatam valores em pt-BR', () => {
  assert.equal(formatarLiquidez(1.95), '1,95x')
  assert.equal(formatarLiquidez(0), '0,00x')
  assert.equal(formatarSobrevivencia(0.92, 28), '0,9 mês (28 dias)')
  assert.equal(formatarSobrevivencia(3.45, 104), '3,5 meses (104 dias)')
  assert.equal(formatarSobrevivencia(0, 0), '0 dias')
})

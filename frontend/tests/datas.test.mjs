import test from 'node:test'
import assert from 'node:assert/strict'
import { dataBR, mesCurto, nomeMes, somarMes } from '../utils/datas.ts'

test('nomeMes escreve o mes por extenso com inicial maiuscula', () => {
  assert.equal(nomeMes('2026-11'), 'Novembro de 2026')
  assert.equal(nomeMes('2026-01'), 'Janeiro de 2026')
  assert.equal(nomeMes('2026-03'), 'Março de 2026')
})

test('nomeMes devolve a entrada quando o mes e invalido', () => {
  assert.equal(nomeMes(''), '')
  assert.equal(nomeMes('2026'), '2026')
})

test('mesCurto usa mes abreviado e ano com dois digitos', () => {
  assert.equal(mesCurto('2026-11'), 'nov/26')
  assert.equal(mesCurto('2027-02'), 'fev/27')
  assert.equal(mesCurto('2026'), '2026')
})

test('somarMes avanca e volta meses dentro do mesmo ano', () => {
  assert.equal(somarMes('2026-05', 1), '2026-06')
  assert.equal(somarMes('2026-05', -1), '2026-04')
  assert.equal(somarMes('2026-05', 0), '2026-05')
})

test('somarMes trata a virada de ano nos dois sentidos', () => {
  assert.equal(somarMes('2026-12', 1), '2027-01')
  assert.equal(somarMes('2026-01', -1), '2025-12')
  assert.equal(somarMes('2026-11', 14), '2028-01')
})

test('dataBR converte data ISO para dia/mes/ano', () => {
  assert.equal(dataBR('2026-11-03'), '03/11/2026')
  assert.equal(dataBR('2026-11-03T10:00:00'), '03/11/2026')
})

test('dataBR devolve a entrada curta ou vazia sem quebrar', () => {
  assert.equal(dataBR(''), '')
  assert.equal(dataBR('2026-11'), '2026-11')
})

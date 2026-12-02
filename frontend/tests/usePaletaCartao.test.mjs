import test from 'node:test'
import assert from 'node:assert/strict'
import { PALETA_AMPLA_CORES } from '../composables/useColors.ts'
import {
  COR_CARTAO_FALLBACK,
  calcularPaletaCartao,
  luminanciaRelativa,
  normalizarBandeira,
  normalizarHexCartao
} from '../composables/usePaletaCartao.ts'

test('todas as 30 cores da paleta atingem contraste >= 4.5:1 no texto do cartao', () => {
  assert.equal(PALETA_AMPLA_CORES.length, 30)

  for (const cor of PALETA_AMPLA_CORES) {
    const p = calcularPaletaCartao(cor.hex)
    assert.ok(
      p.contrasteTexto >= 4.5,
      `${cor.nome} (${cor.hex}) ficou com contraste ${p.contrasteTexto}:1 (< 4.5:1)`
    )
  }
})

test('casos claros criticos (Ambar, Verde Lima, Ciano) usam texto e logo escuros', () => {
  for (const hex of ['#ffc52c', '#84cc16', '#06b6d4']) {
    const p = calcularPaletaCartao(hex)
    assert.equal(p.textoCartao, '#09090b', `${hex} deveria usar texto escuro`)
    assert.equal(p.varianteLogo, 'dark', `${hex} deveria usar logo escuro`)
    assert.equal(p.ehEscuro, false)
  }
})

test('grupo Escuros (Zinco Grafite e afins) inverte luminancia para carteira/bolso mais claros que o cartao', () => {
  for (const hex of ['#030d4f', '#0f172a', '#18181b', '#1e1b4b']) {
    const p = calcularPaletaCartao(hex)
    assert.equal(p.ehEscuro, true, `${hex} deveria ativar regra de cor escura`)
    assert.equal(p.textoCartao, '#ffffff')
    assert.equal(p.varianteLogo, 'light')

    const lumCartao = luminanciaRelativa(p.cartao)
    const lumCarteira = luminanciaRelativa(p.carteira)
    const lumBolso = luminanciaRelativa(p.bolso)
    assert.ok(lumCarteira > lumCartao, `${hex}: carteira (${p.carteira}) deve ser mais clara que cartao`)
    assert.ok(lumBolso > lumCartao, `${hex}: bolso (${p.bolso}) deve ser mais claro que cartao`)
  }
})

test('normalizarHexCartao aceita #RGB e faz fallback seguro para valores invalidos', () => {
  assert.equal(normalizarHexCartao(' #820AD1 '), '#820ad1')
  assert.equal(normalizarHexCartao('f0a'), '#ff00aa')
  assert.equal(normalizarHexCartao(''), COR_CARTAO_FALLBACK)
  assert.equal(normalizarHexCartao(null), COR_CARTAO_FALLBACK)
  assert.equal(normalizarHexCartao('azul-escuro'), COR_CARTAO_FALLBACK)
  assert.equal(normalizarHexCartao('#12345'), COR_CARTAO_FALLBACK)
})

test('normalizarBandeira trata as 6 bandeiras e cai no fallback generico para vazio ou desconhecido', () => {
  assert.equal(normalizarBandeira('Mastercard'), 'mastercard')
  assert.equal(normalizarBandeira('  visa '), 'visa')
  assert.equal(normalizarBandeira('ELO'), 'elo')
  assert.equal(normalizarBandeira('American Express'), 'amex')
  assert.equal(normalizarBandeira('amex'), 'amex')
  assert.equal(normalizarBandeira('Hipercard'), 'hipercard')
  assert.equal(normalizarBandeira('Outra'), 'generica')
  assert.equal(normalizarBandeira(''), 'generica')
  assert.equal(normalizarBandeira(null), 'generica')
  assert.equal(normalizarBandeira('Diners Club'), 'generica')
})

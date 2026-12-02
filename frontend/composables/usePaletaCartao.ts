export type VarianteLogoCartao = 'dark' | 'light'

export type BandeiraConhecida =
  | 'mastercard'
  | 'visa'
  | 'elo'
  | 'amex'
  | 'hipercard'
  | 'generica'

export interface PaletaCartao {
  hexBase: string
  cartao: string
  cartaoFim: string
  cartaoBorda: string
  cartaoSecundario: string
  carteira: string
  bolso: string
  costura: string
  textoCartao: '#09090b' | '#ffffff'
  chipFundo: string
  chipLinha: string
  varianteLogo: VarianteLogoCartao
  ehEscuro: boolean
  contrasteTexto: number
}

export const COR_CARTAO_FALLBACK = '#030d4f'

const LIMIAR_ESCURO = 0.03
const LIMIAR_WCAG_AA = 4.5

type RGB = [number, number, number]

const RGB_ESCURO_TEXTO: RGB = [9, 9, 11]
const RGB_CLARO_TEXTO: RGB = [255, 255, 255]

/**
 * Normaliza uma string hexadecimal para `#rrggbb`.
 * Aceita `#RGB`, `RGB`, `#RRGGBB` ou `RRGGBB`; valores inválidos retornam o fallback padrão.
 */
export function normalizarHexCartao(hex?: string | null): string {
  const limpo = (hex ?? '').trim()
  const match6 = /^#?([0-9a-fA-F]{6})$/.exec(limpo)
  if (match6) return `#${match6[1].toLowerCase()}`

  const match3 = /^#?([0-9a-fA-F]{3})$/.exec(limpo)
  if (match3) {
    const [r, g, b] = match3[1].toLowerCase().split('')
    return `#${r}${r}${g}${g}${b}${b}`
  }

  return COR_CARTAO_FALLBACK
}

function hexParaRgb(hex: string): RGB {
  const n = parseInt(hex.slice(1), 16)
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255]
}

function rgbParaHex([r, g, b]: RGB): string {
  return (
    '#' +
    [r, g, b]
      .map(v => Math.max(0, Math.min(255, Math.round(v))).toString(16).padStart(2, '0'))
      .join('')
  )
}

function misturarRgb(a: RGB, b: RGB, pesoA: number): RGB {
  return [
    a[0] * pesoA + b[0] * (1 - pesoA),
    a[1] * pesoA + b[1] * (1 - pesoA),
    a[2] * pesoA + b[2] * (1 - pesoA)
  ]
}

/**
 * Calcula a luminância relativa WCAG 2.x de uma cor sRGB em formato `#rrggbb`.
 */
export function luminanciaRelativa(hex: string): number {
  const [r, g, b] = hexParaRgb(normalizarHexCartao(hex))
  const canal = (v: number) => {
    const s = v / 255
    return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4)
  }
  return 0.2126 * canal(r) + 0.7152 * canal(g) + 0.0722 * canal(b)
}

/**
 * Calcula a razão de contraste WCAG entre duas luminâncias relativas.
 */
export function razaoContraste(l1: number, l2: number): number {
  const [maior, menor] = l1 >= l2 ? [l1, l2] : [l2, l1]
  return (maior + 0.05) / (menor + 0.05)
}

/**
 * Deriva a paleta completa do cartão-carteira (Modelo 2) a partir de `corHex`,
 * decidindo texto/logo por luminância WCAG e tratando cores escuras com carteira mais clara.
 */
export function calcularPaletaCartao(hex?: string | null): PaletaCartao {
  const hexBase = normalizarHexCartao(hex)
  const rgb = hexParaRgb(hexBase)
  const lum = luminanciaRelativa(hexBase)
  const ehEscuro = lum < LIMIAR_ESCURO

  const lumBranco = 1
  const lumEscuro = luminanciaRelativa('#09090b')
  const contrasteBranco = razaoContraste(lum, lumBranco)
  const contrasteEscuro = razaoContraste(lum, lumEscuro)

  const usarTextoEscuro = contrasteBranco < LIMIAR_WCAG_AA && contrasteEscuro > contrasteBranco
  const textoCartao = usarTextoEscuro ? '#09090b' : '#ffffff'
  const varianteLogo: VarianteLogoCartao = usarTextoEscuro ? 'dark' : 'light'
  const contrasteTexto = Number((usarTextoEscuro ? contrasteEscuro : contrasteBranco).toFixed(2))

  // Cores escuras (ex.: #18181b, #0f172a, #030d4f) invertem a relação: carteira e bolso
  // ficam mais claros que o cartão e o cartão ganha borda de realce para não sumir no bolso.
  const carteira = ehEscuro
    ? rgbParaHex(misturarRgb(rgb, [58, 62, 72], 0.35))
    : rgbParaHex(misturarRgb(rgb, [20, 21, 24], 0.20))

  const bolso = ehEscuro
    ? rgbParaHex(misturarRgb(rgb, [46, 50, 58], 0.30))
    : rgbParaHex(misturarRgb(rgb, [26, 27, 31], 0.14))

  const cartaoFim = ehEscuro
    ? rgbParaHex(misturarRgb(rgb, [0, 0, 0], 0.85))
    : rgbParaHex(misturarRgb(rgb, [0, 0, 0], 0.82))

  const cartaoSecundario = ehEscuro
    ? rgbParaHex(misturarRgb(rgb, [82, 88, 102], 0.25))
    : rgbParaHex(misturarRgb(rgb, [63, 69, 82], 0.32))

  const cartaoBorda = ehEscuro
    ? 'rgba(255, 255, 255, 0.24)'
    : usarTextoEscuro
      ? 'rgba(9, 9, 11, 0.18)'
      : 'rgba(255, 255, 255, 0.22)'

  const [tr, tg, tb] = usarTextoEscuro ? RGB_ESCURO_TEXTO : RGB_CLARO_TEXTO
  const chipFundo = `rgba(${tr}, ${tg}, ${tb}, 0.16)`
  const chipLinha = `rgba(${tr}, ${tg}, ${tb}, 0.42)`

  return {
    hexBase,
    cartao: hexBase,
    cartaoFim,
    cartaoBorda,
    cartaoSecundario,
    carteira,
    bolso,
    costura: ehEscuro ? 'rgba(255, 255, 255, 0.16)' : 'rgba(255, 255, 255, 0.12)',
    textoCartao,
    chipFundo,
    chipLinha,
    varianteLogo,
    ehEscuro,
    contrasteTexto
  }
}

const ALIASES_BANDEIRA: Record<string, BandeiraConhecida> = {
  mastercard: 'mastercard',
  master: 'mastercard',
  visa: 'visa',
  elo: 'elo',
  'american express': 'amex',
  amex: 'amex',
  hipercard: 'hipercard'
}

/**
 * Normaliza a string livre `bandeira` vinda do backend para uma chave conhecida,
 * usando `'generica'` como fallback para vazio, `"Outra"` ou valores desconhecidos.
 */
export function normalizarBandeira(bandeira?: string | null): BandeiraConhecida {
  const chave = (bandeira ?? '').trim().toLowerCase()
  if (!chave || chave === 'outra' || chave === 'outro') return 'generica'
  return ALIASES_BANDEIRA[chave] ?? 'generica'
}

/**
 * Composable reativo para calcular a paleta de um cartão no Vue/Nuxt.
 */
export function usePaletaCartao(hex: string | null | undefined) {
  return calcularPaletaCartao(hex)
}

export function formatBRL(centavos: number | null | undefined): string {
  if (centavos === null || centavos === undefined || isNaN(centavos)) {
    return 'R$ 0,00'
  }
  const valor = centavos / 100
  return new Intl.NumberFormat('pt-BR', {
    style: 'currency',
    currency: 'BRL'
  }).format(valor)
}

export function centavosToReais(centavos: number | null | undefined): number {
  if (!centavos) return 0
  return centavos / 100
}

export function reaisToCentavos(reais: number | string | null | undefined): number {
  if (!reais) return 0
  if (typeof reais === 'string') {
    // Tratar se usuário digitou "1.250,50" ou "1250.50"
    const limpo = reais
      .replace(/\s/g, '')
      .replace('R$', '')
      .replace(/\./g, '')
      .replace(',', '.')
    const parsed = parseFloat(limpo)
    return isNaN(parsed) ? 0 : Math.round(parsed * 100)
  }
  return Math.round(reais * 100)
}

export function formatDateBR(dateStr: string | null | undefined): string {
  if (!dateStr) return '-'
  const parts = dateStr.split('-')
  if (parts.length === 3) {
    return `${parts[2]}/${parts[1]}/${parts[0]}`
  }
  if (parts.length === 2) {
    return formatMonthBR(dateStr)
  }
  return dateStr
}

export function formatMonthBR(monthStr: string | null | undefined): string {
  if (!monthStr) return '-'
  const parts = monthStr.split('-')
  if (parts.length < 2) return monthStr
  const year = parts[0]
  const month = parts[1]
  const mesesAbrev = [
    'JAN', 'FEV', 'MAR', 'ABR', 'MAI', 'JUN',
    'JUL', 'AGO', 'SET', 'OUT', 'NOV', 'DEZ'
  ]
  const mIndex = parseInt(month, 10) - 1
  if (mIndex >= 0 && mIndex < 12) {
    return `${mesesAbrev[mIndex]}-${year}`
  }
  return monthStr
}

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
    return `${parts[1]}/${parts[0]}`
  }
  return dateStr
}

export function formatMonthBR(monthStr: string | null | undefined): string {
  if (!monthStr) return '-'
  const [year, month] = monthStr.split('-')
  const meses = [
    'Janeiro', 'Fevereiro', 'Março', 'Abril', 'Maio', 'Junho',
    'Julho', 'Agosto', 'Setembro', 'Outubro', 'Novembro', 'Dezembro'
  ]
  const mIndex = parseInt(month, 10) - 1
  if (mIndex >= 0 && mIndex < 12) {
    return `${meses[mIndex]} de ${year}`
  }
  return monthStr
}

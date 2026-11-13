/**
 * Helper de apresentação para mapear origens de pagamento e categorias brutas
 * em rótulos amigáveis de interface, sem alterar o banco de dados ou a API.
 */

export function formatCategoriaLabel(categoria: string | null | undefined): string {
  if (!categoria) return 'Geral'

  const limpo = categoria.trim()
  const upper = limpo.toUpperCase()

  if (upper === 'NUBANK' || upper.includes('FATURA NUBANK')) {
    return 'Fatura do cartão'
  }
  if (upper === 'CONTAMES') {
    return 'Contas do mês'
  }
  if (upper === 'ASSINATURAFIXA' || upper === 'ASSINATURAS FIXAS') {
    return 'Assinaturas fixas'
  }
  if (upper === 'VALE ALIMENTAÇÃO' || upper === 'VALE ALIMENTACAO' || upper === 'VA') {
    return 'Vale Alimentação'
  }
  if (upper === 'VALE REFEIÇÃO' || upper === 'VALE REFEICAO' || upper === 'VR') {
    return 'Vale Refeição'
  }
  if (upper === 'VALE TRANSPORTE' || upper === 'VT') {
    return 'Vale Transporte'
  }
  if (upper.includes('GASTOS AVULSOS')) {
    return 'Gastos avulsos'
  }

  // Normalização de capitalização genérica para outras categorias
  return formatCapitalize(limpo)
}

export function formatCapitalize(texto: string | null | undefined): string {
  if (!texto) return ''
  const str = texto.trim()
  if (str.length === 0) return ''

  // Se estiver quase toda em maiúsculas, converte para minúsculas com primeira maiúscula
  const ehQuaseTudoMaiusculo = str === str.toUpperCase() && /[A-Z]/.test(str)
  if (ehQuaseTudoMaiusculo) {
    return str.charAt(0).toUpperCase() + str.slice(1).toLowerCase()
  }

  // Garante apenas primeira letra maiúscula
  return str.charAt(0).toUpperCase() + str.slice(1)
}

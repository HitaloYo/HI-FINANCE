export interface ItemLancamentoResumo {
  tipo: 'entrada' | 'saida'
  carteira: string
  valor: number
  ok: boolean
}

export interface TotaisLancamentos {
  entradasConta: number
  entradasContaRecebidas: number
  entradasContaPendentes: number
  entradasVales: number
  saidasConta: number
  saidasVales: number
}

const CARTEIRAS_VALE = new Set(['VA', 'VR', 'VT'])

export function ehCarteiraVale(carteira: string): boolean {
  return CARTEIRAS_VALE.has(carteira)
}

export function calcularTotaisLancamentos(linhas: ItemLancamentoResumo[]): TotaisLancamentos {
  const res: TotaisLancamentos = {
    entradasConta: 0,
    entradasContaRecebidas: 0,
    entradasContaPendentes: 0,
    entradasVales: 0,
    saidasConta: 0,
    saidasVales: 0
  }

  for (const l of linhas) {
    const vale = ehCarteiraVale(l.carteira)
    if (l.tipo === 'entrada') {
      if (vale) {
        res.entradasVales += l.valor
      } else {
        res.entradasConta += l.valor
        if (l.ok) res.entradasContaRecebidas += l.valor
        else res.entradasContaPendentes += l.valor
      }
    } else if (vale) {
      res.saidasVales += l.valor
    } else {
      res.saidasConta += l.valor
    }
  }

  return res
}

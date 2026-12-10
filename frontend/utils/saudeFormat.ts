export interface EstiloStatusSaude {
  rotulo: string
  badge: string
  borda: string
  ponto: string
}

export function estiloStatusSaude(status: string): EstiloStatusSaude {
  if (status === 'saudavel') {
    return {
      rotulo: 'Saudável',
      badge: 'bg-emerald-50 text-emerald-800 border border-emerald-200',
      borda: 'border-emerald-200',
      ponto: 'bg-emerald-600'
    }
  }
  if (status === 'risco') {
    return {
      rotulo: 'Risco',
      badge: 'bg-rose-50 text-rose-800 border border-rose-200',
      borda: 'border-rose-200',
      ponto: 'bg-rose-600'
    }
  }
  return {
    rotulo: 'Atenção',
    badge: 'bg-amber-50 text-amber-800 border border-amber-200',
    borda: 'border-amber-200',
    ponto: 'bg-amber-500'
  }
}

export function estiloPrioridadeSugestao(prioridade: string): { rotulo: string; badge: string } {
  if (prioridade === 'alta') {
    return { rotulo: 'Prioridade alta', badge: 'bg-rose-50 text-rose-800' }
  }
  if (prioridade === 'positiva') {
    return { rotulo: 'Oportunidade', badge: 'bg-emerald-50 text-emerald-800' }
  }
  return { rotulo: 'Ajuste recomendado', badge: 'bg-amber-50 text-amber-800' }
}

export function formatarLiquidez(indice: number): string {
  if (!Number.isFinite(indice) || indice <= 0) return '0,00x'
  return `${indice.toFixed(2).replace('.', ',')}x`
}

export function formatarSobrevivencia(meses: number, dias: number): string {
  if (!Number.isFinite(meses) || meses <= 0 || dias <= 0) return '0 dias'
  const m = meses.toFixed(1).replace('.', ',')
  const unid = meses >= 1.95 ? 'meses' : 'mês'
  return `${m} ${unid} (${dias} ${dias === 1 ? 'dia' : 'dias'})`
}

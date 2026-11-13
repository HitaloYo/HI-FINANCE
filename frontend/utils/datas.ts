const MESES = ['janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho', 'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro']
const MESES_CURTOS = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']

/** "2026-11" → "Novembro de 2026" */
export function nomeMes(ym: string): string {
  const [a, m] = ym.split('-').map(Number)
  if (!a || !m) return ym
  const n = MESES[m - 1]
  return `${n.charAt(0).toUpperCase()}${n.slice(1)} de ${a}`
}

/** "2026-11" → "nov/26" */
export function mesCurto(ym: string): string {
  const [a, m] = ym.split('-').map(Number)
  if (!a || !m) return ym
  return `${MESES_CURTOS[m - 1]}/${String(a).slice(2)}`
}

export function somarMes(ym: string, delta: number): string {
  const [a, m] = ym.split('-').map(Number)
  const d = new Date(a, m - 1 + delta, 1)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

/** "2026-11-03" → "03/11" */
export function diaMes(data: string): string {
  if (!data || data.length < 10) return data || ''
  return `${data.slice(8, 10)}/${data.slice(5, 7)}`
}

/** "2026-11-03" → "03/11/2026" */
export function dataBR(data: string): string {
  if (!data || data.length < 10) return data || ''
  return `${data.slice(8, 10)}/${data.slice(5, 7)}/${data.slice(0, 4)}`
}

export function hojeISO(): string {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** Dias entre hoje e a data (negativo = já passou). */
export function diasAte(data: string): number {
  const alvo = new Date(data + 'T00:00:00')
  const hoje = new Date(hojeISO() + 'T00:00:00')
  return Math.round((alvo.getTime() - hoje.getTime()) / 86400000)
}

/** Texto curto de vencimento: "vence hoje", "venceu há 3 dias", "vence em 5 dias". */
export function textoVencimento(data: string): string {
  const d = diasAte(data)
  if (d === 0) return 'vence hoje'
  if (d === 1) return 'vence amanhã'
  if (d === -1) return 'venceu ontem'
  if (d < 0) return `venceu há ${-d} dias`
  return `vence em ${d} dias`
}

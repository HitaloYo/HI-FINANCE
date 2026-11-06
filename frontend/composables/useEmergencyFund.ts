import { ref, computed } from 'vue'
import { useFinanceStore, type GoalDeposit } from '~/stores/finance'
import { formatBRL, formatMonthBR, reaisToCentavos, centavosToReais } from '~/composables/useFormat'

export function useEmergencyFund() {
  const financeStore = useFinanceStore()

  const mesesCobertura = ref(6)
  const custoMensalReais = ref(0)
  const aporteBaseReais = ref(0)
  const aporteMesReais = ref(0)
  const historicoDeposits = ref<GoalDeposit[]>([])

  const opcoesMeses = [
    { meses: 3, descricao: 'Básico' },
    { meses: 6, descricao: 'Recomendado' },
    { meses: 12, descricao: 'Conforto' }
  ]

  const metaExistente = computed(() => {
    return financeStore.summary?.comprasFuturas?.find((item) =>
      item.itemDesejado.toLowerCase().includes('reserva de emergência') ||
      item.itemDesejado.toLowerCase().includes('reserva emergencial')
    )
  })

  // Custo essencial: soma de despesas fixas ou despesas totais do mês
  const custoEssencialBaseCentavos = computed(() => {
    const sum = financeStore.summary
    if (!sum) return 0
    const fixas = sum.despesas?.filter((d) => d.recorrenteMensal) || []
    if (fixas.length > 0) {
      return fixas.reduce((acc, d) => acc + d.valorTotalCentavos, 0)
    }
    return sum.totalDespesasLivre || sum.totalDespesasMes || 0
  })

  const metaTotalCentavos = computed(() => reaisToCentavos(custoMensalReais.value) * mesesCobertura.value)
  const totalAcumuladoCentavos = computed(() => metaExistente.value?.valorJaReservadoCentavos || 0)
  const faltanteCentavos = computed(() => Math.max(0, metaTotalCentavos.value - totalAcumuladoCentavos.value))

  const aporteBaseCentavos = computed(() => reaisToCentavos(aporteBaseReais.value))

  // Tempo estimado em meses no ritmo da parcela base
  const tempoEstimadoMeses = computed(() => {
    if (faltanteCentavos.value <= 0) return 0
    const base = aporteBaseCentavos.value > 0 ? aporteBaseCentavos.value : 50000
    return Math.ceil(faltanteCentavos.value / base)
  })

  const prazoEstimadoFormatado = computed(() => {
    if (tempoEstimadoMeses.value <= 0) return 'Meta alcançada!'
    const [ano, mes] = financeStore.currentMonth.split('-').map(Number)
    const dt = new Date(ano, mes - 1 + tempoEstimadoMeses.value, 1)
    const yyyy = dt.getFullYear()
    const mm = String(dt.getMonth() + 1).padStart(2, '0')
    return formatMonthBR(`${yyyy}-${mm}`)
  })

  const aporteDesteMesExistente = computed(() => {
    return historicoDeposits.value.find((d) => d.mesReferencia === financeStore.currentMonth)
  })

  // Cálculo de déficit acumulado de meses anteriores
  const deficitAcumuladoCentavos = computed(() => {
    let metaPassada = 0
    let aportadoPassado = 0
    for (const dep of historicoDeposits.value) {
      if (dep.mesReferencia < financeStore.currentMonth) {
        metaPassada += dep.metaSugeridaCentavos
        aportadoPassado += dep.valorAportadoCentavos
      }
    }
    const def = metaPassada - aportadoPassado
    return def > 0 ? def : 0
  })

  // Dois valores para o mês: Parcela Normal e Parcela de Recuperação
  const parcelaNormalCentavos = computed(() => {
    return aporteBaseCentavos.value > 0 ? aporteBaseCentavos.value : 50000
  })

  const parcelaRecuperacaoCentavos = computed(() => {
    return parcelaNormalCentavos.value + deficitAcumuladoCentavos.value
  })

  // Análise em tempo real do aporte digitado no mês
  const statusAporteMes = computed(() => {
    const aporteCent = reaisToCentavos(aporteMesReais.value)
    const base = parcelaNormalCentavos.value
    if (aporteCent <= 0) {
      return { tipo: 'pendente', diffCentavos: 0, mensagem: 'Defina o valor a aportar neste mês.' }
    }

    if (deficitAcumuladoCentavos.value > 0 && aporteCent >= parcelaRecuperacaoCentavos.value) {
      return {
        tipo: 'recuperado',
        diffCentavos: aporteCent - parcelaRecuperacaoCentavos.value,
        mensagem: 'Déficit recuperado! Seu cronograma original está restabelecido.'
      }
    }

    if (aporteCent > base) {
      const extra = aporteCent - base
      const jaAportado = aporteDesteMesExistente.value?.valorAportadoCentavos || 0
      const novoFaltante = Math.max(0, faltanteCentavos.value - (aporteCent - jaAportado))
      const novoTempo = base > 0 ? Math.ceil(novoFaltante / base) : 0
      const mesesAdiantados = Math.max(0, tempoEstimadoMeses.value - novoTempo)
      return {
        tipo: 'acelerado',
        diffCentavos: extra,
        mensagem: mesesAdiantados > 0
          ? `Aporte acelerado (+${formatBRL(extra)}): encurta sua meta em ${mesesAdiantados} ${mesesAdiantados === 1 ? 'mês' : 'meses'}!`
          : `Aporte acelerado (+${formatBRL(extra)}): meta cada vez mais próxima!`
      }
    }

    if (aporteCent < base) {
      const def = base - aporteCent
      return {
        tipo: 'deficit',
        diffCentavos: -def,
        mensagem: `Aporte abaixo do planejado (-${formatBRL(def)}). O déficit será somado para recuperação no mês seguinte.`
      }
    }

    return { tipo: 'normal', diffCentavos: 0, mensagem: 'Aporte alinhado ao planejamento mensal.' }
  })

  function inicializarParametros() {
    const custo = centavosToReais(custoEssencialBaseCentavos.value)
    custoMensalReais.value = custo > 0 ? custo : 1500

    if (metaExistente.value) {
      if (metaExistente.value.custoTotalEstimadoCentavos > 0 && custoEssencialBaseCentavos.value > 0) {
        const proporcao = Math.round(metaExistente.value.custoTotalEstimadoCentavos / custoEssencialBaseCentavos.value)
        if (proporcao >= 1 && proporcao <= 24) mesesCobertura.value = proporcao
      }
      if (metaExistente.value.poupancaMensalNecessaria && metaExistente.value.poupancaMensalNecessaria > 0) {
        aporteBaseReais.value = centavosToReais(metaExistente.value.poupancaMensalNecessaria)
      } else {
        const base = Math.ceil(metaTotalCentavos.value / 12)
        aporteBaseReais.value = centavosToReais(base)
      }
    } else {
      const base = Math.ceil(metaTotalCentavos.value / 12)
      aporteBaseReais.value = centavosToReais(base > 0 ? base : 50000)
    }
  }

  async function carregarHistorico() {
    if (!metaExistente.value) {
      historicoDeposits.value = []
      aporteMesReais.value = aporteBaseReais.value
      return
    }
    try {
      historicoDeposits.value = await financeStore.fetchGoalDeposits(metaExistente.value.id)
      if (aporteDesteMesExistente.value && aporteDesteMesExistente.value.valorAportadoCentavos > 0) {
        aporteMesReais.value = centavosToReais(aporteDesteMesExistente.value.valorAportadoCentavos)
      } else if (deficitAcumuladoCentavos.value > 0) {
        aporteMesReais.value = centavosToReais(parcelaRecuperacaoCentavos.value)
      } else {
        aporteMesReais.value = aporteBaseReais.value
      }
    } catch {
      historicoDeposits.value = []
      aporteMesReais.value = aporteBaseReais.value
    }
  }

  return {
    opcoesMeses,
    mesesCobertura,
    custoMensalReais,
    aporteBaseReais,
    aporteMesReais,
    historicoDeposits,
    metaExistente,
    metaTotalCentavos,
    totalAcumuladoCentavos,
    faltanteCentavos,
    tempoEstimadoMeses,
    prazoEstimadoFormatado,
    deficitAcumuladoCentavos,
    parcelaNormalCentavos,
    parcelaRecuperacaoCentavos,
    statusAporteMes,
    inicializarParametros,
    carregarHistorico
  }
}

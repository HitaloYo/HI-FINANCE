import { ref, computed } from 'vue'
import { useFinanceStore, type GoalDeposit } from '~/stores/finance'
import { formatBRL, reaisToCentavos, centavosToReais } from '~/composables/useFormat'

export function useEmergencyFund() {
  const financeStore = useFinanceStore()

  const mesesCobertura = ref(6)
  const mesesPrazoPlano = ref(12)
  const custoMensalReais = ref(0)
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

  const custoBaseCentavos = computed(() => {
    const sum = financeStore.summary
    if (!sum) return 0
    return sum.totalDespesasLivre || sum.totalDespesasMes || sum.gastosPorCategoria.reduce((acc, c) => acc + c.total, 0)
  })

  const metaTotalCentavos = computed(() => reaisToCentavos(custoMensalReais.value) * mesesCobertura.value)
  const totalAcumuladoCentavos = computed(() => metaExistente.value?.valorJaReservadoCentavos || 0)

  const prazoCalculado = computed(() => {
    if (metaExistente.value?.prazoDesejado) return metaExistente.value.prazoDesejado
    const [ano, mes] = financeStore.currentMonth.split('-').map(Number)
    const dt = new Date(ano, mes - 1 + mesesPrazoPlano.value, 1)
    return `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}`
  })

  const mesesRestantesPrazo = computed(() => {
    const [a1, m1] = financeStore.currentMonth.split('-').map(Number)
    const [a2, m2] = prazoCalculado.value.split('-').map(Number)
    const diff = (a2 - a1) * 12 + (m2 - m1)
    return diff > 0 ? diff : 1
  })

  const aporteDesteMesExistente = computed(() => {
    return historicoDeposits.value.find((d) => d.mesReferencia === financeStore.currentMonth)
  })

  const acumuladoAntesDesteMes = computed(() => {
    const atual = aporteDesteMesExistente.value?.valorAportadoCentavos || 0
    return Math.max(0, totalAcumuladoCentavos.value - atual)
  })

  const metaRecomendadaMesCentavos = computed(() => {
    const faltante = Math.max(0, metaTotalCentavos.value - acumuladoAntesDesteMes.value)
    if (faltante <= 0) return 0
    return Math.ceil(faltante / mesesRestantesPrazo.value)
  })

  const mensagemRecalculo = computed(() => {
    if (metaTotalCentavos.value <= 0) return ''
    const metaPadrao = Math.ceil(metaTotalCentavos.value / (mesesPrazoPlano.value || 12))
    const diff = metaRecomendadaMesCentavos.value - metaPadrao
    if (diff > 500) {
      return `Recalculado para recuperar déficit: +${formatBRL(diff)} adicionados à meta deste mês para manter o prazo.`
    } else if (diff < -500) {
      return `Meta aliviada por aportes extras: economia de ${formatBRL(Math.abs(diff))} na meta deste mês!`
    }
    return 'Meta mensal alinhada ao cronograma original.'
  })

  function inicializarParametros() {
    const custo = centavosToReais(custoBaseCentavos.value)
    custoMensalReais.value = custo > 0 ? custo : 1000
    if (metaExistente.value) {
      if (metaExistente.value.custoTotalEstimadoCentavos > 0 && custoBaseCentavos.value > 0) {
        const proporcao = Math.round(metaExistente.value.custoTotalEstimadoCentavos / custoBaseCentavos.value)
        if (proporcao >= 1 && proporcao <= 24) mesesCobertura.value = proporcao
      }
    }
  }

  async function carregarHistorico() {
    if (!metaExistente.value) {
      historicoDeposits.value = []
      aporteMesReais.value = 0
      return
    }
    try {
      historicoDeposits.value = await financeStore.fetchGoalDeposits(metaExistente.value.id)
      aporteMesReais.value = aporteDesteMesExistente.value ? centavosToReais(aporteDesteMesExistente.value.valorAportadoCentavos) : 0
    } catch {
      historicoDeposits.value = []
    }
  }

  return {
    opcoesMeses,
    mesesCobertura,
    mesesPrazoPlano,
    custoMensalReais,
    aporteMesReais,
    historicoDeposits,
    metaExistente,
    metaTotalCentavos,
    totalAcumuladoCentavos,
    prazoCalculado,
    mesesRestantesPrazo,
    aporteDesteMesExistente,
    metaRecomendadaMesCentavos,
    mensagemRecalculo,
    inicializarParametros,
    carregarHistorico
  }
}

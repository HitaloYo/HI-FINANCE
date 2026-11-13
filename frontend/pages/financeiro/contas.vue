<template>
  <div v-if="s" class="space-y-6">
    <p class="text-sm text-slate-600">Contas e entradas de {{ nomeMes(store.currentMonth).toLowerCase() }} que ainda não aconteceram. Ao importar o extrato, as que forem encontradas nele são marcadas automaticamente.</p>

    <FinUiPainel titulo="A pagar" :subtitulo="resumoPagar" sem-padding>
      <template #acoes>
        <button type="button" class="btn-sec h-8" @click="ui.abrir('despesa')"><Plus class="w-4 h-4" /> Conta</button>
      </template>
      <template v-if="grupos.length">
        <div v-for="g in grupos" :key="g.nome">
          <h3 class="px-4 pt-3 pb-1 text-xs font-medium uppercase tracking-wide" :class="g.classe">{{ g.nome }}</h3>
          <ul class="divide-y divide-slate-100">
            <li v-for="c in g.itens" :key="c.id" class="flex items-center gap-3 px-4 py-2.5">
              <button type="button" class="btn-sec h-8 px-2.5 shrink-0" @click="pagar(c.id, c.descricao)">Paguei</button>
              <button type="button" class="min-w-0 flex-1 text-left" @click="ui.abrir('despesa', c)">
                <span class="block text-sm truncate">{{ c.descricao }}</span>
                <span class="block text-xs text-slate-500">{{ dataBR(c.dataVencimento) }} · {{ textoVencimento(c.dataVencimento) }} · {{ formatCategoriaLabel(c.categoria) }}{{ c.recorrenteMensal ? ' · todo mês' : '' }}</span>
              </button>
              <FinUiValor :centavos="c.valorTotalCentavos" class="text-sm font-medium" />
            </li>
          </ul>
        </div>
      </template>
      <FinUiVazio v-else titulo="Nenhuma conta pendente" texto="Tudo pago neste mês." />
    </FinUiPainel>

    <FinUiPainel titulo="A receber" :subtitulo="rendasPendentes.length ? `Total: ${fmt(totalReceber)}` : ''" sem-padding>
      <template #acoes>
        <button type="button" class="btn-sec h-8" @click="ui.abrir('receita')"><Plus class="w-4 h-4" /> Receita</button>
      </template>
      <ul v-if="rendasPendentes.length" class="divide-y divide-slate-100">
        <li v-for="r in rendasPendentes" :key="r.id" class="flex items-center gap-3 px-4 py-2.5">
          <button type="button" class="btn-sec h-8 px-2.5 shrink-0" @click="receber(r.id)">Recebi</button>
          <div class="min-w-0 flex-1">
            <span class="block text-sm truncate">{{ r.descricao }}</span>
            <span class="block text-xs text-slate-500">dia {{ r.diaRecebimento }} · {{ nomeCarteira(r.categoriaCarteira) }}</span>
          </div>
          <FinUiValor :centavos="r.previsto" class="text-sm font-medium" />
        </li>
      </ul>
      <FinUiVazio v-else titulo="Nada a receber neste mês" />
    </FinUiPainel>

    <FinUiPainel titulo="Pessoas que te devem" :subtitulo="receipts.debtors.length ? `Total: ${fmt(totalDevido)}` : 'Valores emprestados ou de contas divididas'" sem-padding>
      <template #acoes>
        <button type="button" class="btn-sec h-8" @click="ui.abrir('devedor')"><Plus class="w-4 h-4" /> Pessoa</button>
      </template>
      <ul v-if="receipts.debtors.length" class="divide-y divide-slate-100">
        <li v-for="d in receipts.debtors" :key="d.id">
          <button type="button" class="w-full flex items-center gap-3 px-4 py-2.5 text-left hover:bg-slate-50" @click="ui.abrir('devedor', d)">
            <span class="flex-1 text-sm">{{ d.pessoaAssociada }}</span>
            <FinUiValor :centavos="d.saldoCentavos" class="text-sm font-medium" :class="d.saldoCentavos > 0 ? 'text-emerald-700' : 'text-slate-400'" />
          </button>
        </li>
      </ul>
      <FinUiVazio v-else titulo="Ninguém te deve" texto="Use “Compra parcelada ou dividida” para rachar uma conta, ou adicione manualmente." />
    </FinUiPainel>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { Plus } from 'lucide-vue-next'
import { useFinanceStore } from '~/stores/finance'
import { useReceiptStore } from '~/stores/receipts'
import { useFinUI } from '~/composables/useFinUI'
import { useCarteiras } from '~/composables/useCarteiras'
import { useToast } from '~/composables/useToast'
import { formatBRL } from '~/composables/useFormat'
import { formatCategoriaLabel } from '~/utils/categoriaLabel'
import { dataBR, diasAte, nomeMes, textoVencimento } from '~/utils/datas'

definePageMeta({ layout: 'financas' })

const store = useFinanceStore()
const receipts = useReceiptStore()
const ui = useFinUI()
const toast = useToast()
const { nomeCarteira } = useCarteiras()
const s = computed(() => store.summary)
const fmt = (c: number) => store.hideSensitiveValues ? 'R$ •••' : formatBRL(c)

const pendentes = computed(() => [...(s.value?.contasPendentes || [])].sort((a, b) => a.dataVencimento.localeCompare(b.dataVencimento)))
const grupos = computed(() => {
  const vencidas = pendentes.value.filter(c => diasAte(c.dataVencimento) < 0)
  const semana = pendentes.value.filter(c => { const d = diasAte(c.dataVencimento); return d >= 0 && d <= 7 })
  const depois = pendentes.value.filter(c => diasAte(c.dataVencimento) > 7)
  return [
    { nome: 'Vencidas', itens: vencidas, classe: 'text-rose-700' },
    { nome: 'Próximos 7 dias', itens: semana, classe: 'text-amber-700' },
    { nome: 'Mais adiante', itens: depois, classe: 'text-slate-500' }
  ].filter(g => g.itens.length)
})
const totalPagar = computed(() => pendentes.value.reduce((t, c) => t + c.valorTotalCentavos, 0))
const resumoPagar = computed(() => pendentes.value.length ? `${pendentes.value.length} conta${pendentes.value.length > 1 ? 's' : ''} · ${fmt(totalPagar.value)}` : '')
const rendasPendentes = computed(() => (s.value?.rendas || []).filter(r => !r.recebidoBool))
const totalReceber = computed(() => rendasPendentes.value.reduce((t, r) => t + r.previsto, 0))
const totalDevido = computed(() => receipts.debtors.reduce((t, d) => t + d.saldoCentavos, 0))

async function pagar(id: number, desc: string) {
  await store.toggleExpense(id)
  toast.success(`${desc} marcada como paga`)
}
async function receber(id: number) {
  await store.toggleIncome(id)
  toast.success('Marcada como recebida')
}
onMounted(() => { receipts.fetchDebtors() })
</script>

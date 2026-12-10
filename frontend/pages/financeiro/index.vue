<template>
  <div v-if="s" class="space-y-6">
    <!-- Números principais -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-px bg-slate-200 border border-slate-200 rounded-lg overflow-hidden">
      <div class="bg-white p-4">
        <p class="text-xs text-slate-500">Saldo na conta</p>
        <p class="text-xl font-semibold mt-1" :class="s.saldoLivre < 0 ? 'text-rose-700' : ''"><FinUiValor :centavos="s.saldoLivre" /></p>
        <p v-if="s.saldoAnteriorLivre" class="text-xs text-slate-500 mt-1">
          anterior <FinUiValor :centavos="s.saldoAnteriorLivre" /> · mês <FinUiValor :centavos="s.resultadoMesLivre" sinal />
        </p>
        <p v-else class="text-xs text-slate-500 mt-1">recebido - pago neste mês</p>
      </div>
      <div class="bg-white p-4">
        <p class="text-xs text-slate-500">Previsão para o fim do mês</p>
        <p class="text-xl font-semibold mt-1" :class="s.saldoProjetadoLivre < 0 ? 'text-rose-700' : ''"><FinUiValor :centavos="s.saldoProjetadoLivre" /></p>
        <p class="text-xs text-slate-500 mt-1">se tudo for pago e recebido</p>
      </div>
      <NuxtLink to="/financeiro/contas" class="bg-white p-4 hover:bg-slate-50">
        <p class="text-xs text-slate-500">A pagar</p>
        <p class="text-xl font-semibold mt-1"><FinUiValor :centavos="totalAPagar" /></p>
        <p class="text-xs mt-1" :class="vencidas.length ? 'text-rose-700' : 'text-slate-500'">
          {{ s.contasPendentes.length }} {{ s.contasPendentes.length === 1 ? 'conta' : 'contas' }}<template v-if="vencidas.length">, {{ vencidas.length }} vencida{{ vencidas.length > 1 ? 's' : '' }}</template>
        </p>
      </NuxtLink>
      <div class="bg-white p-4">
        <p class="text-xs text-slate-500">A receber</p>
        <p class="text-xl font-semibold mt-1"><FinUiValor :centavos="totalAReceber" /></p>
        <p class="text-xs text-slate-500 mt-1">{{ rendasPendentes.length }} {{ rendasPendentes.length === 1 ? 'entrada prevista' : 'entradas previstas' }}</p>
      </div>
    </div>

    <!-- Saúde financeira (resumo acionável) -->
    <FinSaudeResumoFaixa :saude="s.saude" />

    <!-- Vales -->
    <div v-if="vales.length" class="flex flex-wrap gap-x-6 gap-y-1 text-sm text-slate-600">
      <span v-for="v in vales" :key="v.nome">{{ v.nome }}: <strong class="text-slate-900"><FinUiValor :centavos="v.saldo" /></strong></span>
    </div>

    <!-- Aviso de extrato -->
    <div v-if="!temExtratoNoMes" class="flex flex-col sm:flex-row sm:items-center gap-3 justify-between bg-white border border-slate-200 rounded-lg px-4 py-3">
      <p class="text-sm text-slate-700">Nenhum extrato importado em {{ nomeMes(store.currentMonth).toLowerCase() }}. Importe o OFX ou CSV do banco para marcar as contas pagas e lançar os gastos automaticamente.</p>
      <NuxtLink to="/financeiro/extratos" class="btn-sec shrink-0">Importar extrato</NuxtLink>
    </div>

    <div class="grid lg:grid-cols-5 gap-6 items-start">
      <!-- Próximas contas -->
      <FinUiPainel class="lg:col-span-3" titulo="Contas a pagar" sem-padding>
        <template #acoes>
          <NuxtLink to="/financeiro/contas" class="text-sm text-brand hover:underline">Ver todas</NuxtLink>
        </template>
        <ul v-if="proximas.length" class="divide-y divide-slate-100">
          <li v-for="c in proximas" :key="c.id" class="flex items-center gap-3 px-4 py-2.5">
            <input type="checkbox" class="rounded border-slate-300 text-brand focus:ring-brand/30" :aria-label="`Marcar ${c.descricao} como paga`" @change="pagar(c.id)" />
            <button type="button" class="min-w-0 flex-1 text-left" @click="ui.abrir('despesa', c)">
              <span class="block text-sm truncate">{{ c.descricao }}</span>
              <span class="block text-xs" :class="diasAte(c.dataVencimento) < 0 ? 'text-rose-700' : 'text-slate-500'">{{ diaMes(c.dataVencimento) }} · {{ textoVencimento(c.dataVencimento) }}</span>
            </button>
            <FinUiValor :centavos="c.valorTotalCentavos" class="text-sm font-medium" />
          </li>
        </ul>
        <FinUiVazio v-else titulo="Nada a pagar neste mês" />
      </FinUiPainel>

      <!-- Cartões alternando com animação -->
      <FinCartoesCarrossel
        class="lg:col-span-2"
        :cartoes="cartoes"
        :mes="store.currentMonth"
        :carregando="carregandoCartoes"
        @atualizado="carregarCartoes"
      />
    </div>

    <div class="grid lg:grid-cols-5 gap-6">
      <!-- Receitas -->
      <FinUiPainel class="lg:col-span-3" titulo="Receitas do mês" sem-padding>
        <template #acoes>
          <button type="button" class="btn-sec h-8" @click="ui.abrir('receita')"><Plus class="w-4 h-4" /> Receita</button>
        </template>
        <ul v-if="s.rendas?.length" class="divide-y divide-slate-100">
          <li v-for="r in s.rendas" :key="r.id" class="flex items-center gap-3 px-4 py-2.5">
            <input type="checkbox" :checked="r.recebidoBool" class="rounded border-slate-300 text-emerald-600 focus:ring-emerald-500/30" :aria-label="`Marcar ${r.descricao} como recebida`" @change="store.toggleIncome(r.id)" />
            <div class="min-w-0 flex-1">
              <span class="block text-sm truncate" :class="r.recebidoBool ? '' : 'text-slate-700'">{{ r.descricao }}</span>
              <span class="block text-xs text-slate-500">dia {{ r.diaRecebimento }} · {{ nomeCarteira(r.categoriaCarteira) }}{{ r.tipo === 'Fixa' ? ' · todo mês' : '' }}</span>
            </div>
            <FinUiValor :centavos="r.previsto" class="text-sm font-medium" :class="r.recebidoBool ? 'text-emerald-700' : 'text-slate-500'" />
          </li>
        </ul>
        <FinUiVazio v-else titulo="Nenhuma receita neste mês" texto="Cadastre seu salário marcando “Recebo todo mês” para ele aparecer automaticamente nos próximos meses." />
      </FinUiPainel>

      <!-- Gastos por categoria -->
      <FinUiPainel class="lg:col-span-2" titulo="Gastos por categoria" :subtitulo="`Total: ${store.hideSensitiveValues ? 'R$ •••' : formatBRL(s.totalDespesasMes || 0)}`">
        <ul v-if="s.gastosPorCategoria?.length" class="space-y-3">
          <li v-for="g in s.gastosPorCategoria" :key="g.categoria">
            <div class="flex justify-between text-sm">
              <span class="truncate pr-2">{{ formatCategoriaLabel(g.categoria) }}</span>
              <span class="text-slate-600 shrink-0"><FinUiValor :centavos="g.total" /> <span class="text-xs text-slate-400 ml-1">{{ g.percentual.toFixed(0) }}%</span></span>
            </div>
            <div class="h-1.5 bg-slate-100 rounded mt-1">
              <div class="h-1.5 rounded" :style="{ width: Math.max(2, g.percentual) + '%', backgroundColor: g.corHex || '#64748b' }" />
            </div>
          </li>
        </ul>
        <FinUiVazio v-else titulo="Sem gastos neste mês" />
      </FinUiPainel>
    </div>

    <!-- Metas -->
    <FinUiPainel titulo="Metas" :subtitulo="s.comprasFuturas.length ? `Guardado: ${store.hideSensitiveValues ? 'R$ •••' : formatBRL(s.totalReservado)}` : ''">
      <template #acoes>
        <NuxtLink to="/financeiro/metas" class="text-sm text-brand hover:underline">Ver</NuxtLink>
      </template>
      <ul v-if="s.comprasFuturas.length" class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <li v-for="m in s.comprasFuturas.slice(0, 4)" :key="m.id">
          <div class="flex justify-between text-sm">
            <span class="truncate pr-2">{{ m.itemDesejado }}</span>
            <span class="text-slate-500 shrink-0">{{ (m.percentualReservado || 0).toFixed(0) }}%</span>
          </div>
          <div class="h-1.5 bg-slate-100 rounded mt-1"><div class="h-1.5 rounded bg-brand" :style="{ width: (m.percentualReservado || 0) + '%' }" /></div>
        </li>
      </ul>
      <FinUiVazio v-else titulo="Nenhuma meta" texto="Crie uma reserva de emergência ou uma meta de compra." />
    </FinUiPainel>
  </div>
  <div v-else class="text-sm text-slate-500 py-10 text-center">Carregando…</div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Plus } from 'lucide-vue-next'
import { useFinanceStore, type CreditCard } from '~/stores/finance'
import { useStatementsStore } from '~/stores/statements'
import { useFinUI } from '~/composables/useFinUI'
import { useCarteiras } from '~/composables/useCarteiras'
import { formatBRL } from '~/composables/useFormat'
import { formatCategoriaLabel } from '~/utils/categoriaLabel'
import { diaMes, diasAte, nomeMes, textoVencimento } from '~/utils/datas'
import { useToast } from '~/composables/useToast'

definePageMeta({ layout: 'financas' })

const store = useFinanceStore()
const extratos = useStatementsStore()
const ui = useFinUI()
const toast = useToast()
const { nomeCarteira } = useCarteiras()
const s = computed(() => store.summary)
const cartoes = ref<CreditCard[]>([])
const carregandoCartoes = ref(true)

async function carregarCartoes() {
  carregandoCartoes.value = true
  try {
    cartoes.value = await store.fetchCards()
  } catch {
    cartoes.value = []
  } finally {
    carregandoCartoes.value = false
  }
}

const totalAPagar = computed(() => (s.value?.contasPendentes || []).reduce((t, c) => t + c.valorTotalCentavos, 0))
const vencidas = computed(() => (s.value?.contasPendentes || []).filter(c => diasAte(c.dataVencimento) < 0))
const proximas = computed(() => [...(s.value?.contasPendentes || [])].sort((a, b) => a.dataVencimento.localeCompare(b.dataVencimento)).slice(0, 7))
const rendasPendentes = computed(() => (s.value?.rendas || []).filter(r => !r.recebidoBool))
const totalAReceber = computed(() => rendasPendentes.value.reduce((t, r) => t + r.previsto, 0))
const vales = computed(() => {
  if (!s.value) return []
  const l = []
  if (store.config.ativaVA) l.push({ nome: 'Vale-alimentação', saldo: s.value.saldoVA })
  if (store.config.ativaVR) l.push({ nome: 'Vale-refeição', saldo: s.value.saldoVR })
  if (store.config.ativaVT) l.push({ nome: 'Vale-transporte', saldo: s.value.saldoVT })
  return l
})
const temExtratoNoMes = computed(() => extratos.imports.some(i => i.mesReferencia === store.currentMonth))

async function pagar(id: number) {
  await store.toggleExpense(id)
  toast.success('Conta marcada como paga')
}

watch(() => store.currentMonth, () => { carregarCartoes() })
onMounted(() => {
  extratos.fetchAll().catch(() => {})
  carregarCartoes()
})
</script>

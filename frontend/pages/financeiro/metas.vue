<template>
  <div v-if="s" class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <p class="text-sm text-slate-600 max-w-2xl">
        Junte dinheiro para algo com prazo. Cada mês o Hi-Finance calcula quanto guardar e avisa se isso cabe no que sobra da sua renda.
        Ao registrar um aporte, ele entra como despesa paga do mês.
      </p>
      <div class="flex gap-2">
        <button v-if="!reserva" type="button" class="btn-sec" @click="ui.abrir('reserva')"><ShieldCheck class="w-4 h-4" /> Reserva de emergência</button>
        <button type="button" class="btn" @click="ui.abrir('meta')"><Plus class="w-4 h-4" /> Meta</button>
      </div>
    </div>

    <div class="grid grid-cols-2 lg:grid-cols-3 gap-px bg-slate-200 border border-slate-200 rounded-lg overflow-hidden">
      <div class="bg-white px-4 py-3">
        <p class="text-xs text-slate-500">Guardado em todas as metas</p>
        <FinUiValor :centavos="s.totalReservado" class="text-base font-semibold" />
      </div>
      <div class="bg-white px-4 py-3">
        <p class="text-xs text-slate-500">Guardar em {{ mesCurto(fin.currentMonth) }}</p>
        <FinUiValor :centavos="totalMes" class="text-base font-semibold" />
      </div>
      <div class="bg-white px-4 py-3 col-span-2 lg:col-span-1">
        <p class="text-xs text-slate-500">Sobra da renda no mês</p>
        <FinUiValor :centavos="s.sobraMensalLivre" class="text-base font-semibold" :class="totalMes > s.sobraMensalLivre ? 'text-rose-700' : ''" />
        <p v-if="totalMes > s.sobraMensalLivre" class="text-xs text-rose-700">As metas pedem mais do que sobra. Reveja prazos ou valores.</p>
      </div>
    </div>

    <div v-if="metas.length" class="grid gap-4 md:grid-cols-2">
      <article v-for="m in metas" :key="m.id" class="bg-white border border-slate-200 rounded-lg">
        <header class="flex items-start justify-between gap-3 px-4 pt-3">
          <div class="min-w-0">
            <h3 class="text-sm font-semibold text-slate-900 flex items-center gap-1.5">
              <ShieldCheck v-if="ehReserva(m.itemDesejado)" class="w-4 h-4 text-brand shrink-0" />
              <span class="truncate">{{ m.itemDesejado }}</span>
            </h3>
            <p class="text-xs text-slate-500">
              {{ m.semPrazo ? 'Sem prazo' : `Até ${nomeMes(m.prazoDesejado || '').toLowerCase()}` }}
              · prioridade {{ prioridade(m.prioridade) }}
            </p>
          </div>
          <button
            type="button" class="btn-icone -mr-2" :aria-label="`Editar ${m.itemDesejado}`"
            @click="ehReserva(m.itemDesejado) ? ui.abrir('reserva') : ui.abrir('meta', m)"
          >
            <Pencil class="w-4 h-4" />
          </button>
        </header>

        <div class="px-4 py-3">
          <div class="flex items-baseline justify-between text-sm">
            <span><FinUiValor :centavos="m.valorJaReservadoCentavos" class="font-semibold" /> <span class="text-slate-500">de <FinUiValor :centavos="m.custoTotalEstimadoCentavos" /></span></span>
            <span class="tabular-nums text-slate-500">{{ (m.percentualReservado || 0).toLocaleString('pt-BR') }}%</span>
          </div>
          <div class="mt-2 h-2 rounded-full bg-slate-100 overflow-hidden" role="progressbar" :aria-valuenow="m.percentualReservado || 0" aria-valuemin="0" aria-valuemax="100">
            <div class="h-full rounded-full bg-brand" :style="{ width: `${Math.min(100, m.percentualReservado || 0)}%` }" />
          </div>

          <p v-if="(m.faltante || 0) <= 0" class="mt-3 text-sm text-emerald-700">Meta atingida.</p>
          <div v-else class="mt-3 text-sm space-y-1">
            <p>
              Guardar por mês:
              <FinUiValor :centavos="m.parcelaRecuperacaoCentavos || m.poupancaMensalNecessaria" class="font-medium" />
              <span v-if="!m.semPrazo" class="text-slate-500"> · {{ m.mesesRestantes }} {{ m.mesesRestantes === 1 ? 'mês restante' : 'meses restantes' }}</span>
            </p>
            <p v-if="(m.deficitCentavos || 0) > 0" class="text-amber-700 text-xs">
              Inclui <FinUiValor :centavos="m.deficitCentavos" /> que ficaram faltando em meses anteriores.
            </p>
            <p v-if="!m.cabeNoBolso" class="text-rose-700 text-xs">Não cabe na sobra deste mês.</p>
          </div>
        </div>

        <footer class="border-t border-slate-200 px-4 py-2.5 flex items-center justify-between gap-2">
          <span class="text-xs text-slate-500">{{ aporteMes(m) }}</span>
          <button type="button" class="btn-sec h-8" :disabled="(m.faltante || 0) <= 0" @click="ui.abrir('aporte', m)">Registrar aporte</button>
        </footer>
      </article>
    </div>

    <FinUiPainel v-else>
      <FinUiVazio titulo="Nenhuma meta ainda" texto="Comece pela reserva de emergência: alguns meses do seu custo essencial guardados para imprevistos.">
        <button type="button" class="btn" @click="ui.abrir('reserva')"><ShieldCheck class="w-4 h-4" /> Planejar reserva</button>
        <button type="button" class="btn-sec" @click="ui.abrir('meta')">Outra meta</button>
      </FinUiVazio>
    </FinUiPainel>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Pencil, Plus, ShieldCheck } from 'lucide-vue-next'
import { useFinanceStore, type FuturePurchase } from '~/stores/finance'
import { useFinUI } from '~/composables/useFinUI'
import { formatBRL } from '~/composables/useFormat'
import { mesCurto, nomeMes } from '~/utils/datas'
import { ehReserva } from '~/utils/reserva'

definePageMeta({ layout: 'financas' })

const fin = useFinanceStore()
const ui = useFinUI()
const s = computed(() => fin.summary)

// Reserva de emergência primeiro, depois por prioridade.
const ordemPrioridade: Record<string, number> = { Alta: 0, Media: 1, Baixa: 2 }
const metas = computed(() => [...(s.value?.comprasFuturas || [])].sort((a, b) =>
  Number(ehReserva(b.itemDesejado)) - Number(ehReserva(a.itemDesejado)) ||
  (ordemPrioridade[a.prioridade] ?? 3) - (ordemPrioridade[b.prioridade] ?? 3)
))
const reserva = computed(() => metas.value.find(m => ehReserva(m.itemDesejado)))
const totalMes = computed(() => metas.value.reduce((t, m) => t + ((m.faltante || 0) > 0 ? (m.parcelaRecuperacaoCentavos || m.poupancaMensalNecessaria || 0) : 0), 0))

function prioridade(p: string) {
  return ({ Alta: 'alta', Media: 'média', Baixa: 'baixa' } as Record<string, string>)[p] || p.toLowerCase()
}
function aporteMes(m: FuturePurchase) {
  const d = m.deposits?.find(x => x.mesReferencia === fin.currentMonth)
  if (!d || !d.valorAportadoCentavos) return `Nada guardado em ${mesCurto(fin.currentMonth)}`
  return fin.hideSensitiveValues ? `Aporte feito em ${mesCurto(fin.currentMonth)}` : `${formatBRL(d.valorAportadoCentavos)} guardado em ${mesCurto(fin.currentMonth)}`
}
</script>

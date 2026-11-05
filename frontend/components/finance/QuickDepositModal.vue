<template>
  <div v-if="isOpen && meta" class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="closeModal" />

    <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-md p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
      <!-- Cabeçalho -->
      <div class="flex items-center justify-between pb-3.5 border-b border-slate-100">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-2xl bg-color2/30 text-color4 flex items-center justify-center font-bold">
            <PiggyBank class="w-5 h-5 text-color4" />
          </div>
          <div>
            <span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">Aporte Rápido</span>
            <h3 class="text-base font-extrabold text-color4 truncate max-w-[240px]">
              {{ meta.itemDesejado }}
            </h3>
          </div>
        </div>
        <button @click="closeModal" class="p-1.5 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition">
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Resumo da Meta -->
      <div class="mt-4 p-3.5 rounded-2xl bg-color1/40 border border-slate-200/70 space-y-2">
        <div class="flex items-center justify-between text-xs">
          <span class="text-slate-500">Total da Meta:</span>
          <strong class="text-color4">{{ formatBRL(meta.custoTotalEstimadoCentavos) }}</strong>
        </div>
        <div class="flex items-center justify-between text-xs">
          <span class="text-slate-500">Já Guardado:</span>
          <strong class="text-emerald-700">{{ formatBRL(meta.valorJaReservadoCentavos) }}</strong>
        </div>
        <div v-if="valorRecomendadoCentavos > 0" class="flex items-center justify-between text-xs pt-1 border-t border-slate-200/60">
          <span class="text-slate-500">Recomendado para este mês:</span>
          <strong class="text-color4">{{ formatBRL(valorRecomendadoCentavos) }}</strong>
        </div>
      </div>

      <!-- Formulário de Aporte -->
      <form @submit.prevent="handleConfirmar" class="mt-4 space-y-3.5">
        <div>
          <label class="block text-xs font-semibold text-color4 mb-1">
            Valor do Aporte para {{ formatMonthBR(financeStore.currentMonth) }} (R$)
          </label>
          <div class="relative">
            <input
              v-model.number="valorAporteReais"
              type="number"
              step="0.01"
              min="0.01"
              required
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2.5 text-base text-color4 font-extrabold outline-none"
              placeholder="0,00"
              autofocus
            />
          </div>
        </div>

        <!-- Atalhos Rápidos -->
        <div class="flex items-center gap-1.5 flex-wrap">
          <button
            v-if="valorRecomendadoCentavos > 0"
            type="button"
            @click="valorAporteReais = centavosToReais(valorRecomendadoCentavos)"
            class="px-2.5 py-1 rounded-lg bg-color5/70 hover:bg-color5 text-color4 text-[11px] font-bold transition"
          >
            Meta ({{ formatBRL(valorRecomendadoCentavos) }})
          </button>
          <button
            type="button"
            @click="somarAtalho(50)"
            class="px-2.5 py-1 rounded-lg bg-color1 hover:bg-slate-200 text-color4 text-[11px] font-bold transition"
          >
            + R$ 50
          </button>
          <button
            type="button"
            @click="somarAtalho(100)"
            class="px-2.5 py-1 rounded-lg bg-color1 hover:bg-slate-200 text-color4 text-[11px] font-bold transition"
          >
            + R$ 100
          </button>
          <button
            type="button"
            @click="somarAtalho(200)"
            class="px-2.5 py-1 rounded-lg bg-color1 hover:bg-slate-200 text-color4 text-[11px] font-bold transition"
          >
            + R$ 200
          </button>
        </div>

        <p v-if="diferencaMeta !== 0 && valorRecomendadoCentavos > 0" class="text-[11px] font-medium" :class="diferencaMeta > 0 ? 'text-emerald-700' : 'text-amber-800'">
          {{ diferencaMeta > 0 ? `Aportando ${formatBRL(diferencaMeta)} acima da meta mensal sugerida.` : `Aportando ${formatBRL(Math.abs(diferencaMeta))} abaixo da meta (o restante será recalculado no mês seguinte).` }}
        </p>

        <!-- Ações -->
        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="closeModal"
            class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition"
          >
            Cancelar
          </button>
          <button
            type="submit"
            :disabled="salvando || valorAporteReais <= 0"
            class="px-5 py-2.5 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-xs font-bold shadow-sm transition active:scale-95 disabled:opacity-50 flex items-center gap-1.5"
          >
            <Check class="w-4 h-4" />
            <span>{{ salvando ? 'Registrando...' : 'Confirmar Aporte' }}</span>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { PiggyBank, X, Check } from 'lucide-vue-next'
import { useFinanceStore, type FuturePurchase } from '~/stores/finance'
import { formatBRL, formatMonthBR, reaisToCentavos, centavosToReais } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'

const props = defineProps<{
  isOpen: boolean
  meta: FuturePurchase | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved'): void
}>()

const financeStore = useFinanceStore()
const toast = useToast()

const valorAporteReais = ref(0)
const salvando = ref(false)

const valorRecomendadoCentavos = computed(() => {
  if (!props.meta) return 0
  if (props.meta.poupancaMensalNecessaria && props.meta.poupancaMensalNecessaria > 0) {
    return props.meta.poupancaMensalNecessaria
  }
  const faltante = Math.max(0, props.meta.custoTotalEstimadoCentavos - props.meta.valorJaReservadoCentavos)
  const meses = props.meta.mesesRestantes && props.meta.mesesRestantes > 0 ? props.meta.mesesRestantes : 1
  return Math.ceil(faltante / meses)
})

const diferencaMeta = computed(() => {
  const aporteCent = reaisToCentavos(valorAporteReais.value)
  return aporteCent - valorRecomendadoCentavos.value
})

watch(() => props.isOpen, (open) => {
  if (open && props.meta) {
    const rec = centavosToReais(valorRecomendadoCentavos.value)
    valorAporteReais.value = rec > 0 ? rec : 100
  }
})

function somarAtalho(valor: number) {
  valorAporteReais.value = Math.round((valorAporteReais.value + valor) * 100) / 100
}

function closeModal() {
  emit('close')
}

async function handleConfirmar() {
  if (!props.meta || valorAporteReais.value <= 0) return
  salvando.value = true
  try {
    const centavos = reaisToCentavos(valorAporteReais.value)
    await financeStore.saveGoalDeposit(props.meta.id, {
      mesReferencia: financeStore.currentMonth,
      metaSugeridaCentavos: valorRecomendadoCentavos.value,
      valorAportadoCentavos: centavos
    })
    toast.success(`Aporte de ${formatBRL(centavos)} registrado com sucesso!`)
    emit('saved')
    closeModal()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao registrar aporte')
  } finally {
    salvando.value = false
  }
}
</script>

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
            <span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">Aporte na Meta</span>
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
        <div v-if="parcelaNormalCentavos > 0" class="flex items-center justify-between text-xs pt-1 border-t border-slate-200/60">
          <span class="text-slate-500">Parcela mensal planejada:</span>
          <strong class="text-color4">{{ formatBRL(parcelaNormalCentavos) }}</strong>
        </div>
      </div>

      <!-- Formulário de Aporte -->
      <form @submit.prevent="handleConfirmar" class="mt-4 space-y-3.5">
        <!-- Seleção de Parcelas quando houver Déficit -->
        <div v-if="deficitCentavos > 0" class="p-2.5 rounded-xl bg-amber-50 border border-amber-200 space-y-1.5">
          <div class="flex items-center justify-between text-xs font-bold text-amber-900">
            <span>Déficit acumulado pendente:</span>
            <strong class="text-color3">{{ formatBRL(deficitCentavos) }}</strong>
          </div>
          <div class="grid grid-cols-2 gap-2 pt-0.5">
            <button
              type="button"
              @click="valorAporteReais = centavosToReais(parcelaNormalCentavos)"
              class="py-1 px-2 rounded-lg text-xs font-bold border transition text-left"
              :class="reaisToCentavos(valorAporteReais) === parcelaNormalCentavos ? 'bg-white border-amber-400 shadow-xs text-color4 ring-1 ring-amber-300' : 'bg-white/60 border-amber-200 text-slate-600 hover:bg-white'"
            >
              <div class="text-[10px] text-slate-400">Parcela Fixa</div>
              <div>{{ formatBRL(parcelaNormalCentavos) }}</div>
            </button>
            <button
              type="button"
              @click="valorAporteReais = centavosToReais(parcelaRecuperacaoCentavos)"
              class="py-1 px-2 rounded-lg text-xs font-bold border transition text-left"
              :class="reaisToCentavos(valorAporteReais) === parcelaRecuperacaoCentavos ? 'bg-amber-100 border-amber-400 shadow-xs text-amber-950 ring-1 ring-amber-300' : 'bg-white/60 border-amber-200 text-slate-600 hover:bg-white'"
            >
              <div class="text-[10px] text-amber-800">Com Déficit (Recuperar)</div>
              <div class="text-amber-900 font-extrabold">{{ formatBRL(parcelaRecuperacaoCentavos) }}</div>
            </button>
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-color4 mb-1">
            Valor do Aporte para {{ formatMonthBR(financeStore.currentMonth) }} (R$)
          </label>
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

        <!-- Atalhos Rápidos -->
        <div class="flex items-center gap-1.5 flex-wrap">
          <button
            v-if="parcelaNormalCentavos > 0 && deficitCentavos === 0"
            type="button"
            @click="valorAporteReais = centavosToReais(parcelaNormalCentavos)"
            class="px-2.5 py-1 rounded-lg bg-color5/70 hover:bg-color5 text-color4 text-[11px] font-bold transition"
          >
            Parcela Planejada ({{ formatBRL(parcelaNormalCentavos) }})
          </button>
          <button type="button" @click="somarAtalho(50)" class="px-2.5 py-1 rounded-lg bg-color1 hover:bg-slate-200 text-color4 text-[11px] font-bold transition">+ R$ 50</button>
          <button type="button" @click="somarAtalho(100)" class="px-2.5 py-1 rounded-lg bg-color1 hover:bg-slate-200 text-color4 text-[11px] font-bold transition">+ R$ 100</button>
          <button type="button" @click="somarAtalho(200)" class="px-2.5 py-1 rounded-lg bg-color1 hover:bg-slate-200 text-color4 text-[11px] font-bold transition">+ R$ 200</button>
        </div>

        <!-- Mensagem Dinâmica do Impacto do Aporte -->
        <p v-if="statusAporte.mensagem" class="text-[11px] font-medium leading-tight" :class="statusAporte.tipo === 'acelerado' || statusAporte.tipo === 'recuperado' ? 'text-emerald-700' : statusAporte.tipo === 'deficit' ? 'text-amber-800' : 'text-slate-500'">
          {{ statusAporte.mensagem }}
        </p>

        <!-- Ações -->
        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button type="button" @click="closeModal" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">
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
import { useScrollLock } from '~/composables/useScrollLock'

const props = defineProps<{
  isOpen: boolean
  meta: FuturePurchase | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved'): void
}>()
useScrollLock(() => props.isOpen)

const financeStore = useFinanceStore()
const toast = useToast()

const valorAporteReais = ref(0)
const salvando = ref(false)

const parcelaNormalCentavos = computed(() => {
  if (!props.meta) return 0
  if (props.meta.poupancaMensalNecessaria && props.meta.poupancaMensalNecessaria > 0) {
    return props.meta.poupancaMensalNecessaria
  }
  const faltante = Math.max(0, props.meta.custoTotalEstimadoCentavos - props.meta.valorJaReservadoCentavos)
  const meses = props.meta.mesesRestantes && props.meta.mesesRestantes > 0 ? props.meta.mesesRestantes : 1
  return Math.ceil(faltante / meses)
})

const deficitCentavos = computed(() => {
  return props.meta?.deficitCentavos || 0
})

const parcelaRecuperacaoCentavos = computed(() => {
  if (props.meta?.parcelaRecuperacaoCentavos && props.meta.parcelaRecuperacaoCentavos > 0) {
    return props.meta.parcelaRecuperacaoCentavos
  }
  return parcelaNormalCentavos.value + deficitCentavos.value
})

const statusAporte = computed(() => {
  const aporteCent = reaisToCentavos(valorAporteReais.value)
  const base = parcelaNormalCentavos.value
  if (aporteCent <= 0) return { tipo: 'pendente', mensagem: '' }

  if (deficitCentavos.value > 0 && aporteCent >= parcelaRecuperacaoCentavos.value) {
    return { tipo: 'recuperado', mensagem: 'Excelente! Você está quitando o déficit passado e restabelecendo o prazo original da meta.' }
  }

  if (aporteCent > base) {
    const extra = aporteCent - base
    return { tipo: 'acelerado', mensagem: `Aporte acelerado (+${formatBRL(extra)})! Esse valor extra encurta o tempo até a conclusão da meta.` }
  }

  if (aporteCent < base) {
    const def = base - aporteCent
    return { tipo: 'deficit', mensagem: `Aporte abaixo do planejado (-${formatBRL(def)}). O déficit será acumulado para recuperação no mês seguinte.` }
  }

  return { tipo: 'normal', mensagem: 'Aporte alinhado ao cronograma mensal planejado.' }
})

watch(() => props.isOpen, (open) => {
  if (open && props.meta) {
    if (deficitCentavos.value > 0) {
      valorAporteReais.value = centavosToReais(parcelaRecuperacaoCentavos.value)
    } else {
      const rec = centavosToReais(parcelaNormalCentavos.value)
      valorAporteReais.value = rec > 0 ? rec : 100
    }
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
      metaSugeridaCentavos: parcelaNormalCentavos.value,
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

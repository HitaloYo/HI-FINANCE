<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="closeModal" />

    <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-lg p-6 z-10 animate-in fade-in zoom-in-95 duration-200 max-h-[92vh] overflow-y-auto">
      <!-- Topo -->
      <div class="flex items-center justify-between pb-3.5 border-b border-slate-100">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-2xl bg-color2/30 text-color4 flex items-center justify-center">
            <ShieldCheck class="w-5 h-5 text-color4" />
          </div>
          <div>
            <h3 class="text-base font-extrabold text-color4">Reserva de Emergência Adaptativa</h3>
            <p class="text-xs text-slate-500">Valor-alvo com projeção dinâmica de tempo e recuperação de déficit</p>
          </div>
        </div>
        <button @click="closeModal" class="p-1.5 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition">
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Configuração da Meta -->
      <div class="mt-4 space-y-3.5">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Gasto Mensal Essencial (R$)</label>
            <input
              v-model.number="custoMensalReais"
              type="number"
              step="0.01"
              min="0"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-1.5 text-xs text-color4 font-bold outline-none"
              placeholder="0,00"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Capacidade de Aporte/mês (R$)</label>
            <input
              v-model.number="aporteBaseReais"
              type="number"
              step="0.01"
              min="1"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-1.5 text-xs text-color4 font-bold outline-none"
              placeholder="0,00"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-color4 mb-1">Meses de Cobertura</label>
          <div class="grid grid-cols-3 gap-2">
            <button
              v-for="op in opcoesMeses"
              :key="op.meses"
              type="button"
              @click="mesesCobertura = op.meses"
              class="py-1.5 px-2.5 rounded-xl border text-xs font-bold transition flex flex-col items-center"
              :class="mesesCobertura === op.meses ? 'bg-color4 text-white border-color4' : 'bg-color1/50 border-slate-200/60 text-color4 hover:bg-slate-200/50'"
            >
              <span>{{ op.meses }} meses</span>
              <span class="text-[10px] opacity-75 font-normal">{{ op.descricao }}</span>
            </button>
          </div>
        </div>

        <!-- Resumo da Meta Total e Tempo Estimado -->
        <div class="p-3.5 rounded-2xl bg-color1/40 border border-slate-200/70 grid grid-cols-3 gap-2 text-center">
          <div>
            <span class="text-[10px] font-bold text-slate-400 block uppercase">Valor-Alvo Total</span>
            <span class="text-sm font-black text-color4">{{ formatBRL(metaTotalCentavos) }}</span>
          </div>
          <div>
            <span class="text-[10px] font-bold text-slate-400 block uppercase">Já Guardado</span>
            <span class="text-sm font-black text-emerald-700">{{ formatBRL(totalAcumuladoCentavos) }}</span>
          </div>
          <div>
            <span class="text-[10px] font-bold text-slate-400 block uppercase">Tempo Estimado</span>
            <span class="text-sm font-black text-sky-800">{{ tempoEstimadoMeses }} meses</span>
          </div>
        </div>

        <!-- Seção Dinâmica do Aporte do Mês -->
        <div class="p-4 rounded-2xl bg-color5/40 border border-cyan-200/80 space-y-3">
          <div class="flex items-center justify-between">
            <div>
              <span class="text-[11px] font-extrabold text-cyan-900 uppercase tracking-wider block">Mês: {{ formatMonthBR(financeStore.currentMonth) }}</span>
              <p class="text-xs text-slate-600">Meta projetada para conclusão em <strong class="text-color4">{{ prazoEstimadoFormatado }}</strong></p>
            </div>
            <div class="text-right">
              <span class="text-[10px] font-bold text-slate-500 uppercase block">Parcela Base</span>
              <span class="text-sm font-extrabold text-color4">{{ formatBRL(parcelaNormalCentavos) }}</span>
            </div>
          </div>

          <!-- Seleção de Parcelas: Base vs Com Déficit -->
          <div v-if="deficitAcumuladoCentavos > 0" class="p-2.5 rounded-xl bg-amber-50 border border-amber-200 space-y-1.5">
            <div class="flex items-center justify-between text-xs font-bold text-amber-900">
              <span>Déficit acumulado pendente:</span>
              <strong class="text-color3">{{ formatBRL(deficitAcumuladoCentavos) }}</strong>
            </div>
            <div class="grid grid-cols-2 gap-2 pt-1">
              <button
                type="button"
                @click="aporteMesReais = centavosToReais(parcelaNormalCentavos)"
                class="py-1 px-2 rounded-lg text-xs font-bold border transition text-left"
                :class="reaisToCentavos(aporteMesReais) === parcelaNormalCentavos ? 'bg-white border-amber-400 shadow-xs text-color4' : 'bg-white/60 border-amber-200 text-slate-600 hover:bg-white'"
              >
                <div class="text-[10px] text-slate-400">Parcela Fixa</div>
                <div>{{ formatBRL(parcelaNormalCentavos) }}</div>
              </button>
              <button
                type="button"
                @click="aporteMesReais = centavosToReais(parcelaRecuperacaoCentavos)"
                class="py-1 px-2 rounded-lg text-xs font-bold border transition text-left"
                :class="reaisToCentavos(aporteMesReais) === parcelaRecuperacaoCentavos ? 'bg-amber-100 border-amber-400 shadow-xs text-amber-950 ring-1 ring-amber-300' : 'bg-white/60 border-amber-200 text-slate-600 hover:bg-white'"
              >
                <div class="text-[10px] text-amber-800">Com Déficit (Recuperar)</div>
                <div class="text-amber-900 font-extrabold">{{ formatBRL(parcelaRecuperacaoCentavos) }}</div>
              </button>
            </div>
          </div>

          <!-- Input de Aporte e Mensagem Reativa -->
          <div class="space-y-2">
            <div class="flex items-center gap-2">
              <input
                v-model.number="aporteMesReais"
                type="number"
                step="0.01"
                min="0"
                class="flex-1 bg-white border border-cyan-300 focus:border-color2 rounded-xl px-3 py-2 text-sm text-color4 font-bold outline-none"
                placeholder="0,00"
              />
              <button
                type="button"
                @click="salvarAporteMes"
                :disabled="salvandoAporte || !metaExistente"
                class="px-4 py-2 bg-color4 hover:bg-slate-800 text-white rounded-xl text-xs font-bold shadow-sm transition active:scale-95 disabled:opacity-50"
              >
                {{ salvandoAporte ? 'Gravando...' : 'Salvar Aporte' }}
              </button>
            </div>

            <p class="text-[11px] font-medium leading-tight px-1" :class="statusAporteMes.tipo === 'acelerado' || statusAporteMes.tipo === 'recuperado' ? 'text-emerald-700' : statusAporteMes.tipo === 'deficit' ? 'text-amber-800' : 'text-slate-500'">
              {{ statusAporteMes.mensagem }}
            </p>
          </div>
        </div>

        <!-- Histórico Recente de Aportes -->
        <div v-if="historicoDeposits.length > 0" class="space-y-1.5 pt-1">
          <span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">Histórico de Aportes</span>
          <div class="space-y-1 max-h-24 overflow-y-auto pr-1">
            <div
              v-for="dep in historicoDeposits"
              :key="dep.id"
              class="flex items-center justify-between text-xs p-2 rounded-xl bg-color1/30 border border-slate-100"
            >
              <span class="font-bold text-color4">{{ formatMonthBR(dep.mesReferencia) }}</span>
              <span class="text-slate-500">Guardado: <strong class="text-color4">{{ formatBRL(dep.valorAportadoCentavos) }}</strong></span>
              <span
                class="text-[10px] font-bold px-2 py-0.5 rounded-full"
                :class="dep.valorAportadoCentavos > dep.metaSugeridaCentavos ? 'bg-sky-100 text-sky-800' : dep.valorAportadoCentavos >= dep.metaSugeridaCentavos ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-900'"
              >
                {{ dep.valorAportadoCentavos > dep.metaSugeridaCentavos ? 'Acelerado' : dep.valorAportadoCentavos >= dep.metaSugeridaCentavos ? 'Meta batida' : 'Abaixo da meta' }}
              </span>
            </div>
          </div>
        </div>

        <!-- Ações do Modal -->
        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button type="button" @click="closeModal" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">Fechar</button>
          <button
            type="button"
            @click="salvarPlanoGeral"
            :disabled="salvandoPlano || metaTotalCentavos <= 0"
            class="px-5 py-2.5 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-xs font-bold shadow-sm transition active:scale-95 disabled:opacity-50 flex items-center gap-1.5"
          >
            <ShieldCheck class="w-4 h-4" />
            <span>{{ salvandoPlano ? 'Salvando...' : 'Salvar Plano da Reserva' }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { ShieldCheck, X } from 'lucide-vue-next'
import { useFinanceStore } from '~/stores/finance'
import { useEmergencyFund } from '~/composables/useEmergencyFund'
import { formatBRL, formatMonthBR, reaisToCentavos, centavosToReais } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'
import { useScrollLock } from '~/composables/useScrollLock'

const props = defineProps<{ isOpen: boolean }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()
useScrollLock(() => props.isOpen)

const financeStore = useFinanceStore()
const toast = useToast()
const salvandoPlano = ref(false)
const salvandoAporte = ref(false)

const {
  opcoesMeses,
  mesesCobertura,
  custoMensalReais,
  aporteBaseReais,
  aporteMesReais,
  historicoDeposits,
  metaExistente,
  metaTotalCentavos,
  totalAcumuladoCentavos,
  tempoEstimadoMeses,
  prazoEstimadoFormatado,
  deficitAcumuladoCentavos,
  parcelaNormalCentavos,
  parcelaRecuperacaoCentavos,
  statusAporteMes,
  inicializarParametros,
  carregarHistorico
} = useEmergencyFund()

watch(() => props.isOpen, async (open) => {
  if (open) {
    inicializarParametros()
    await carregarHistorico()
  }
})

function closeModal() {
  emit('close')
}

async function salvarAporteMes() {
  if (!metaExistente.value) return
  salvandoAporte.value = true
  try {
    await financeStore.saveGoalDeposit(metaExistente.value.id, {
      mesReferencia: financeStore.currentMonth,
      metaSugeridaCentavos: parcelaNormalCentavos.value,
      valorAportadoCentavos: reaisToCentavos(aporteMesReais.value)
    })
    await carregarHistorico()
    toast.success('Aporte do mês registrado com sucesso!')
    emit('saved')
  } catch (err: any) {
    toast.error(err.message || 'Erro ao registrar aporte')
  } finally {
    salvandoAporte.value = false
  }
}

async function salvarPlanoGeral() {
  if (metaTotalCentavos.value <= 0) return toast.error('Custo essencial inválido.')
  salvandoPlano.value = true
  const [ano, mes] = financeStore.currentMonth.split('-').map(Number)
  const dt = new Date(ano, mes - 1 + (tempoEstimadoMeses.value || 12), 1)
  const prazoCalc = `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}`

  const payload = {
    itemDesejado: `Reserva de Emergência (${mesesCobertura.value} meses)`,
    custoTotalEstimadoCentavos: metaTotalCentavos.value,
    prazoDesejado: prazoCalc,
    prioridade: 'Alta' as const
  }
  try {
    if (metaExistente.value) {
      await financeStore.updateFuturePurchase(metaExistente.value.id, payload)
      toast.success('Plano da Reserva de Emergência atualizado!')
    } else {
      await financeStore.createFuturePurchase(payload)
      toast.success('Reserva de Emergência criada com sucesso!')
    }
    emit('saved')
    closeModal()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar plano')
  } finally {
    salvandoPlano.value = false
  }
}
</script>

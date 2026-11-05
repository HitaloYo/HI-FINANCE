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
            <p class="text-xs text-slate-500">Recálculo dinâmico mensal para manter seu objetivo no prazo</p>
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
            <label class="block text-xs font-semibold text-color4 mb-1">Custo Mensal (R$)</label>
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
            <label class="block text-xs font-semibold text-color4 mb-1">Prazo para Juntar</label>
            <select
              v-model="mesesPrazoPlano"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-1.5 text-xs text-color4 font-bold outline-none"
            >
              <option :value="6">6 meses</option>
              <option :value="12">12 meses (1 ano)</option>
              <option :value="18">18 meses</option>
              <option :value="24">24 meses (2 anos)</option>
            </select>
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

        <!-- Resumo da Meta Total e Saldo Acumulado -->
        <div class="p-3.5 rounded-2xl bg-color1/40 border border-slate-200/70 flex items-center justify-between">
          <div>
            <span class="text-[11px] font-bold text-slate-400 block">Meta Total ({{ mesesCobertura }} meses de reserva)</span>
            <span class="text-base font-black text-color4">{{ formatBRL(metaTotalCentavos) }}</span>
          </div>
          <div class="text-right">
            <span class="text-[11px] font-bold text-slate-400 block">Total Já Guardado</span>
            <span class="text-base font-black text-emerald-700">{{ formatBRL(totalAcumuladoCentavos) }}</span>
          </div>
        </div>

        <!-- Seção Dinâmica: Meta Recomendada do Mês e Aporte -->
        <div class="p-4 rounded-2xl bg-color5/40 border border-cyan-200/80 space-y-3">
          <div class="flex items-center justify-between">
            <div>
              <span class="text-[11px] font-extrabold text-cyan-900 uppercase tracking-wider block">Mês: {{ formatMonthBR(financeStore.currentMonth) }}</span>
              <p class="text-xs text-slate-600">Restam <strong class="text-color4">{{ mesesRestantesPrazo }} meses</strong> até {{ formatMonthBR(prazoCalculado) }}.</p>
            </div>
            <div class="text-right">
              <span class="text-[10px] font-bold text-slate-500 uppercase block">Meta deste Mês</span>
              <span class="text-base font-extrabold text-color4">{{ formatBRL(metaRecomendadaMesCentavos) }}</span>
            </div>
          </div>

          <div v-if="mensagemRecalculo" class="p-2.5 rounded-xl bg-white/80 border border-cyan-200 text-[11px] leading-tight text-slate-700">
            {{ mensagemRecalculo }}
          </div>

          <div class="pt-2 border-t border-cyan-200/60 space-y-2">
            <div class="flex items-center justify-between">
              <label class="text-xs font-bold text-color4">Quanto conseguiu juntar este mês?</label>
              <button type="button" @click="preencherMetaRecomendada" class="text-[10px] font-bold text-cyan-900 underline hover:text-color4">
                Juntei a meta cheia
              </button>
            </div>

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
            <p v-if="!metaExistente" class="text-[11px] text-color3 font-medium">
              Salve o plano da reserva abaixo para começar a registrar os aportes mensais.
            </p>
          </div>
        </div>

        <!-- Histórico Recente de Aportes -->
        <div v-if="historicoDeposits.length > 0" class="space-y-1.5 pt-1">
          <span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">Histórico de Aportes</span>
          <div class="space-y-1 max-h-28 overflow-y-auto pr-1">
            <div
              v-for="dep in historicoDeposits"
              :key="dep.id"
              class="flex items-center justify-between text-xs p-2 rounded-xl bg-color1/30 border border-slate-100"
            >
              <span class="font-bold text-color4">{{ formatMonthBR(dep.mesReferencia) }}</span>
              <span class="text-slate-500">Guardado: <strong class="text-color4">{{ formatBRL(dep.valorAportadoCentavos) }}</strong></span>
              <span class="text-[10px] font-bold px-2 py-0.5 rounded-full" :class="dep.valorAportadoCentavos >= dep.metaSugeridaCentavos ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-900'">
                {{ dep.valorAportadoCentavos >= dep.metaSugeridaCentavos ? 'Meta batida' : 'Abaixo da meta' }}
              </span>
            </div>
          </div>
        </div>

        <!-- Ações do Modal -->
        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button type="button" @click="closeModal" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">
            Fechar
          </button>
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

const props = defineProps<{ isOpen: boolean }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()

const financeStore = useFinanceStore()
const toast = useToast()
const salvandoPlano = ref(false)
const salvandoAporte = ref(false)

const {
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
  metaRecomendadaMesCentavos,
  mensagemRecalculo,
  inicializarParametros,
  carregarHistorico
} = useEmergencyFund()

function preencherMetaRecomendada() {
  aporteMesReais.value = centavosToReais(metaRecomendadaMesCentavos.value)
}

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
      metaSugeridaCentavos: metaRecomendadaMesCentavos.value,
      valorAportadoCentavos: reaisToCentavos(aporteMesReais.value)
    })
    await carregarHistorico()
    toast.success('Aporte do mês registrado! Meta recalculada.')
    emit('saved')
  } catch (err: any) {
    toast.error(err.message || 'Erro ao registrar aporte')
  } finally {
    salvandoAporte.value = false
  }
}

async function salvarPlanoGeral() {
  if (metaTotalCentavos.value <= 0) return toast.error('Custo inválido.')
  salvandoPlano.value = true
  const payload = {
    itemDesejado: `Reserva de Emergência (${mesesCobertura.value} meses)`,
    custoTotalEstimadoCentavos: metaTotalCentavos.value,
    prazoDesejado: prazoCalculado.value,
    prioridade: 'Alta' as const
  }
  try {
    if (metaExistente.value) {
      await financeStore.updateFuturePurchase(metaExistente.value.id, payload)
      toast.success('Plano da Reserva atualizado!')
    } else {
      await financeStore.createFuturePurchase(payload)
      toast.success('Plano criado! Agora você pode registrar aportes.')
    }
    emit('saved')
    await carregarHistorico()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar plano')
  } finally {
    salvandoPlano.value = false
  }
}
</script>

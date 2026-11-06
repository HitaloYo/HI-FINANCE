<template>
  <div class="bg-color5/50 rounded-3xl p-6 sm:p-7 border border-cyan-200/80 shadow-bento flex flex-col justify-between">
    <div>
      <div class="flex items-center justify-between gap-3 mb-4">
        <div>
          <span class="text-xs font-bold text-cyan-900 uppercase tracking-wider block">
            Planejamento & Metas
          </span>
          <h3 class="text-xl font-extrabold text-color4">Compras Futuras</h3>
        </div>
        <div class="flex items-center gap-1.5">
          <button
            @click="$emit('abrirReservaEmergencia')"
            class="px-3 py-1.5 rounded-full bg-white/90 hover:bg-white text-color4 text-xs font-bold shadow-sm transition active:scale-95 flex items-center gap-1 border border-cyan-200/80"
            title="Calcular e planejar reserva de emergência"
          >
            <ShieldCheck class="w-3.5 h-3.5 text-emerald-600" />
            <span class="hidden sm:inline">Reserva</span>
          </button>
          <button
            @click="$emit('novaCompra')"
            class="px-3.5 py-1.5 rounded-full bg-white hover:bg-slate-50 text-color4 text-xs font-bold shadow-sm transition active:scale-95 flex items-center gap-1"
          >
            <Plus class="w-3.5 h-3.5 text-color4" />
            <span>Meta</span>
          </button>
        </div>
      </div>

      <!-- Total Reservado em Destaque -->
      <div class="p-4 rounded-2xl bg-white/80 border border-cyan-200 mb-4 flex items-center justify-between">
        <div>
          <p class="text-[11px] font-bold text-slate-500">Total Já Poupado / Reservado</p>
          <p class="text-2xl font-black text-color4">
            {{ formatBRL(financeStore.summary?.totalReservado || 0) }}
          </p>
        </div>
        <div class="w-10 h-10 rounded-2xl bg-color2/30 text-color4 flex items-center justify-center font-bold">
          <Target class="w-5 h-5 text-color4" />
        </div>
      </div>

      <!-- Lista de Itens Futuros -->
      <div class="space-y-3 max-h-56 overflow-y-auto pr-1">
        <div
          v-for="item in financeStore.summary?.comprasFuturas || []"
          :key="item.id"
          class="p-3.5 rounded-2xl bg-white border border-slate-200/60 shadow-sm space-y-2 group"
        >
          <div class="flex items-start justify-between gap-2">
            <div>
              <h4 class="text-xs font-extrabold text-color4">{{ item.itemDesejado }}</h4>
              <p class="text-[11px] text-slate-500">
                Meta: {{ formatBRL(item.custoTotalEstimadoCentavos) }}
                <span v-if="item.prazoDesejado"> • Prazo: {{ formatMonthBR(item.prazoDesejado) }}</span>
              </p>
            </div>

            <!-- Selo Cabe no Bolso -->
            <span
              class="px-2 py-0.5 rounded-full text-[10px] font-bold select-none"
              :class="item.cabeNoBolso ? 'bg-emerald-100 text-emerald-800' : 'bg-red-100 text-color3'"
            >
              {{ item.cabeNoBolso ? 'Cabe no bolso' : 'Não cabe no bolso' }}
            </span>
          </div>

          <!-- Barra de Progresso do Valor Reservado -->
          <div>
            <div class="flex items-center justify-between text-[10px] font-bold text-slate-500 mb-1">
              <span>{{ formatBRL(item.valorJaReservadoCentavos) }} poupados</span>
              <span class="text-color4">{{ item.percentualReservado }}%</span>
            </div>
            <div class="w-full h-2 rounded-full bg-slate-100 overflow-hidden">
              <div
                class="h-full bg-color2 rounded-full transition-all duration-500"
                :style="{ width: `${item.percentualReservado}%` }"
              />
            </div>
          </div>

          <div class="flex items-center justify-between pt-1 border-t border-slate-50 text-[11px]">
            <div class="flex items-center gap-1.5 flex-wrap">
              <span class="text-slate-500 font-medium">
                Poupar: <strong class="text-color4">{{ formatBRL(item.poupancaMensalNecessaria) }}/mês</strong>
              </span>
              <span
                v-if="item.deficitCentavos && item.deficitCentavos > 0"
                class="text-[9px] font-bold px-1.5 py-0.2 rounded-full bg-amber-100 text-amber-900"
                title="Déficit de meses anteriores para recuperação"
              >
                Déficit: {{ formatBRL(item.deficitCentavos) }}
              </span>
            </div>
            <div class="flex items-center gap-1.5">
              <button
                @click="$emit('abrirAporte', item)"
                class="px-2.5 py-1 rounded-full bg-color2/30 hover:bg-color2 text-color4 text-[10px] font-extrabold transition active:scale-95 flex items-center gap-1"
                title="Aporte rápido nesta meta"
              >
                <PiggyBank class="w-3 h-3 text-color4" />
                <span>Aportar</span>
              </button>
              <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition">
                <button
                  @click="$emit('editarCompra', item)"
                  class="p-1 text-slate-400 hover:text-color4"
                  title="Editar"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  @click.stop="solicitarExclusao(item)"
                  class="p-1 text-slate-400 hover:text-color3"
                  title="Excluir"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>

        <div
          v-if="!financeStore.summary?.comprasFuturas?.length"
          class="text-center py-6 text-xs text-slate-400"
        >
          Nenhuma compra futura planejada.
        </div>
      </div>
    </div>

    <!-- Modal In-App de Confirmação de Exclusão -->
    <Teleport to="body">
      <div v-if="compraParaExcluir" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="compraParaExcluir = null" />
        <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-sm p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
          <div class="flex items-center gap-3 mb-3">
            <div class="w-10 h-10 rounded-2xl bg-red-100 text-color3 flex items-center justify-center">
              <Trash2 class="w-5 h-5 text-color3" />
            </div>
            <div>
              <h4 class="text-sm font-extrabold text-color4">Excluir Meta</h4>
              <p class="text-xs text-slate-500">Esta ação não pode ser desfeita.</p>
            </div>
          </div>
          <p class="text-xs text-slate-600 mb-4">
            Deseja realmente excluir a meta <strong>{{ compraParaExcluir.itemDesejado }}</strong>?
          </p>
          <div class="flex items-center justify-end gap-2">
            <button type="button" @click="compraParaExcluir = null" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">
              Cancelar
            </button>
            <button type="button" @click="executarExclusaoCompra" :disabled="excluindo" class="px-4 py-2 bg-color3 hover:bg-red-700 text-white rounded-full text-xs font-bold shadow-sm transition active:scale-95 disabled:opacity-50">
              {{ excluindo ? 'Excluindo...' : 'Sim, Excluir' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Plus, Target, Edit3, Trash2, ShieldCheck, PiggyBank } from 'lucide-vue-next'
import { useFinanceStore, type FuturePurchase } from '~/stores/finance'
import { formatBRL, formatMonthBR } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'

defineEmits<{
  (e: 'novaCompra'): void
  (e: 'abrirReservaEmergencia'): void
  (e: 'abrirAporte', item: FuturePurchase): void
  (e: 'editarCompra', item: FuturePurchase): void
}>()

const financeStore = useFinanceStore()
const toast = useToast()

const compraParaExcluir = ref<FuturePurchase | null>(null)
const excluindo = ref(false)

function solicitarExclusao(item: FuturePurchase) {
  compraParaExcluir.value = item
}

async function executarExclusaoCompra() {
  if (!compraParaExcluir.value) return
  excluindo.value = true
  try {
    await financeStore.deleteFuturePurchase(compraParaExcluir.value.id)
    toast.success('Meta removida com sucesso!')
    compraParaExcluir.value = null
  } catch (err: any) {
    toast.error(err.message || 'Erro ao excluir meta')
  } finally {
    excluindo.value = false
  }
}
</script>

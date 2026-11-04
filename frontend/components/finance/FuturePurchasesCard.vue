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
        <button
          @click="$emit('novaCompra')"
          class="px-3.5 py-1.5 rounded-full bg-white hover:bg-slate-50 text-color4 text-xs font-bold shadow-sm transition active:scale-95 flex items-center gap-1"
        >
          <Plus class="w-3.5 h-3.5 text-color4" />
          <span>Meta</span>
        </button>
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
            <span class="text-slate-500 font-medium">
              Poupar: <strong class="text-color4">{{ formatBRL(item.poupancaMensalNecessaria) }}/mês</strong>
            </span>
            <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition">
              <button
                @click="$emit('editarCompra', item)"
                class="p-1 text-slate-400 hover:text-color4"
                title="Editar"
              >
                <Edit3 class="w-3.5 h-3.5" />
              </button>
              <button
                @click="excluirCompra(item.id)"
                class="p-1 text-slate-400 hover:text-color3"
                title="Excluir"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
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
  </div>
</template>

<script setup lang="ts">
import { Plus, Target, Edit3, Trash2 } from 'lucide-vue-next'
import { useFinanceStore, type FuturePurchase } from '~/stores/finance'
import { formatBRL, formatMonthBR } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'

defineEmits<{
  (e: 'novaCompra'): void
  (e: 'editarCompra', item: FuturePurchase): void
}>()

const financeStore = useFinanceStore()
const toast = useToast()

async function excluirCompra(id: number) {
  if (confirm('Deseja excluir esta meta de compra?')) {
    try {
      await financeStore.deleteFuturePurchase(id)
      toast.success('Meta removida com sucesso!')
    } catch (err: any) {
      toast.error(err.message || 'Erro ao excluir meta')
    }
  }
}
</script>

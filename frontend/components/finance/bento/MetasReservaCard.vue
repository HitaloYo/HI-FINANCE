<template>
  <div class="bg-surface rounded-3xl p-5 sm:p-6 border border-slate-200/80 shadow-bento space-y-5">
    <!-- Topo: Total Poupado / Reservado -->
    <div class="flex items-center justify-between pb-3 border-b border-slate-100">
      <div>
        <span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">Planejamento</span>
        <h3 class="text-base font-extrabold text-color4">Metas e reserva</h3>
      </div>
      <div class="text-right">
        <span class="text-[10px] text-slate-400 font-medium block">Total poupado</span>
        <span class="text-sm font-extrabold text-color4">
          {{ financeStore.hideSensitiveValues ? '••••••••' : formatBRL(totalPoupadoCentavos) }}
        </span>
      </div>
    </div>

    <!-- Bloco 1: Reserva de Emergência -->
    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <span class="text-xs font-bold text-color4">Reserva de emergência</span>
        <button
          v-if="metaExistente"
          type="button"
          @click="$emit('abrirReservaEmergencia')"
          class="text-[11px] font-semibold text-slate-500 hover:text-color4 transition active:scale-95 cursor-pointer"
        >
          Ajustar
        </button>
      </div>

      <!-- Reserva Ativa -->
      <div v-if="metaExistente" class="p-3.5 rounded-2xl bg-color1/40 border border-slate-200/60 space-y-2">
        <div class="flex items-center justify-between text-xs font-semibold">
          <span class="text-slate-600">
            {{ financeStore.hideSensitiveValues ? '••••' : formatBRL(totalAcumuladoCentavos) }} de {{ financeStore.hideSensitiveValues ? '••••' : formatBRL(metaTotalCentavos) }}
          </span>
          <span class="text-color4 font-bold">{{ percentualReserva }}%</span>
        </div>

        <!-- Barra de Progresso da Reserva: #030d4f sobre #e7edea -->
        <div class="w-full h-2 rounded-full bg-color1 overflow-hidden">
          <div
            class="h-full bg-color4 rounded-full transition-all duration-500"
            :style="{ width: `${Math.min(percentualReserva, 100)}%` }"
          />
        </div>

        <p v-if="mesesCobertura" class="text-[11px] text-slate-400 font-medium">
          Cobre {{ mesesCobertura }} {{ mesesCobertura === 1 ? 'mês' : 'meses' }} de despesas essenciais
        </p>
      </div>

      <!-- Estado Vazio da Reserva -->
      <EstadoVazio
        v-else
        mensagem="Nenhuma reserva definida"
        texto-acao="Criar reserva"
        @acao="$emit('abrirReservaEmergencia')"
      />
    </div>

    <!-- Bloco 2: Metas (Compras Futuras Excluindo a Reserva) -->
    <div class="space-y-2.5 pt-2 border-t border-slate-100">
      <div class="flex items-center justify-between">
        <span class="text-xs font-bold text-color4">Metas planejadas</span>
        <button
          type="button"
          @click="$emit('novaCompra')"
          class="text-[11px] font-semibold text-slate-500 hover:text-color4 transition active:scale-95 cursor-pointer"
        >
          Nova meta
        </button>
      </div>

      <!-- Lista de Metas -->
      <div v-if="metasFiltradas.length > 0" class="space-y-2.5">
        <div
          v-for="item in metasExibidas"
          :key="item.id"
          class="p-3 rounded-2xl bg-color1/30 hover:bg-color1/60 border border-slate-200/50 transition space-y-1.5 group"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="min-w-0">
              <h4 class="text-xs font-bold text-color4 truncate">{{ item.itemDesejado }}</h4>
              <p class="text-[10px] text-slate-400 font-medium">
                Alvo: {{ financeStore.hideSensitiveValues ? '••••' : formatBRL(item.custoTotalEstimadoCentavos) }}
                <span v-if="item.prazoDesejado"> • Prazo: {{ formatMonthBR(item.prazoDesejado) }}</span>
              </p>
            </div>

            <!-- Selo Cabe no Bolso e Ações -->
            <div class="flex items-center gap-1.5 shrink-0">
              <span
                v-if="item.cabeNoBolso !== undefined"
                class="px-2 py-0.5 rounded-full text-[9px] font-semibold select-none"
                :class="item.cabeNoBolso ? 'bg-emerald-100 text-emerald-800' : 'bg-rose-100 text-color3'"
              >
                {{ item.cabeNoBolso ? 'Cabe no bolso' : 'Ajustar prazo' }}
              </span>

              <button
                type="button"
                @click="$emit('editarCompra', item)"
                class="p-1 rounded text-slate-400 hover:text-color4 transition cursor-pointer opacity-0 group-hover:opacity-100"
                title="Editar meta"
                aria-label="Editar meta"
              >
                <Edit3 class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                @click="solicitarExclusao(item)"
                class="p-1 rounded text-slate-400 hover:text-color3 transition cursor-pointer opacity-0 group-hover:opacity-100"
                title="Excluir meta"
                aria-label="Excluir meta"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          <!-- Barra de Progresso da Meta: #030d4f sobre #e7edea -->
          <div class="space-y-1">
            <div class="flex items-center justify-between text-[10px] font-medium text-slate-500">
              <span>{{ financeStore.hideSensitiveValues ? '••••' : formatBRL(item.valorJaReservadoCentavos) }} poupados</span>
              <span class="text-color4 font-bold">{{ item.percentualReservado || 0 }}%</span>
            </div>
            <div class="w-full h-1.5 rounded-full bg-color1 overflow-hidden">
              <div
                class="h-full bg-color4 rounded-full transition-all duration-500"
                :style="{ width: `${Math.min(item.percentualReservado || 0, 100)}%` }"
              />
            </div>
          </div>
        </div>

        <!-- Botão Ver Todas / Recolher Expandindo Dentro do Card -->
        <button
          v-if="metasFiltradas.length > 3"
          type="button"
          @click="expandirMetas = !expandirMetas"
          class="w-full py-1 text-center text-[11px] font-semibold text-slate-500 hover:text-color4 transition cursor-pointer"
        >
          {{ expandirMetas ? 'Ver menos' : `Ver todas (${metasFiltradas.length})` }}
        </button>
      </div>

      <!-- Estado Vazio de Metas -->
      <EstadoVazio
        v-else
        mensagem="Nenhuma meta definida"
        texto-acao="Criar meta"
        @acao="$emit('novaCompra')"
      />
    </div>

    <!-- Modal In-App de Confirmação de Exclusão -->
    <Teleport to="body">
      <div v-if="metaParaExcluir" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="metaParaExcluir = null" />
        <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-sm p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
          <div class="flex items-center gap-3 mb-3">
            <div class="w-10 h-10 rounded-2xl bg-rose-50 text-color3 flex items-center justify-center">
              <Trash2 class="w-5 h-5 text-color3" />
            </div>
            <div>
              <h4 class="text-sm font-extrabold text-color4">Excluir meta</h4>
              <p class="text-xs text-slate-500">Esta ação não pode ser desfeita.</p>
            </div>
          </div>
          <p class="text-xs text-slate-600 mb-4">
            Deseja realmente remover a meta <strong>{{ metaParaExcluir.itemDesejado }}</strong>?
          </p>
          <div class="flex items-center justify-end gap-2">
            <button
              type="button"
              @click="metaParaExcluir = null"
              class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition cursor-pointer"
            >
              Cancelar
            </button>
            <button
              type="button"
              @click="confirmarExclusao"
              :disabled="excluindo"
              class="px-4 py-2 bg-color3 hover:bg-red-700 text-white rounded-full text-xs font-bold transition active:scale-95 disabled:opacity-50 cursor-pointer"
            >
              {{ excluindo ? 'Excluindo...' : 'Sim, excluir' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { Edit3, Trash2 } from 'lucide-vue-next'
import { useFinanceStore, type FuturePurchase } from '~/stores/finance'
import { useEmergencyFund } from '~/composables/useEmergencyFund'
import { formatBRL, formatMonthBR } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'
import EstadoVazio from '~/components/finance/EstadoVazio.vue'

defineEmits<{
  (e: 'novaCompra'): void
  (e: 'editarCompra', item: FuturePurchase): void
  (e: 'abrirReservaEmergencia'): void
}>()

const financeStore = useFinanceStore()
const toast = useToast()

/**
 * Débito técnico conhecido: A identificação do item de reserva no composable useEmergencyFund
 * baseia-se na checagem textual do título ('reserva de emergência'). Recomenda-se no futuro
 * adicionar um campo identificador no modelo do backend (ex: tipo: 'reserva' | 'meta').
 */
const {
  metaExistente,
  metaTotalCentavos,
  totalAcumuladoCentavos,
  mesesCobertura
} = useEmergencyFund()

const expandirMetas = ref(false)
const metaParaExcluir = ref<FuturePurchase | null>(null)
const excluindo = ref(false)

const totalPoupadoCentavos = computed(() => financeStore.summary?.totalReservado || 0)

const percentualReserva = computed(() => {
  if (metaTotalCentavos.value <= 0) return 0
  return Math.min(100, Math.round((totalAcumuladoCentavos.value / metaTotalCentavos.value) * 100))
})

// Ajuste 1: A lista de metas exclui o item da Reserva de Emergência para evitar duplicação visual
const metasFiltradas = computed(() => {
  const todas = financeStore.summary?.comprasFuturas || []
  return todas.filter((item) => {
    const nome = item.itemDesejado.toLowerCase()
    return !nome.includes('reserva de emergência') && !nome.includes('reserva emergencial')
  })
})

const metasExibidas = computed(() => {
  if (expandirMetas.value) return metasFiltradas.value
  return metasFiltradas.value.slice(0, 3)
})

function solicitarExclusao(item: FuturePurchase) {
  metaParaExcluir.value = item
}

async function confirmarExclusao() {
  if (!metaParaExcluir.value) return
  excluindo.value = true
  try {
    await financeStore.deleteFuturePurchase(metaParaExcluir.value.id)
    toast.success('Meta removida com sucesso.')
    metaParaExcluir.value = null
  } catch (err: any) {
    toast.error(err.message || 'Erro ao excluir meta.')
  } finally {
    excluindo.value = false
  }
}
</script>

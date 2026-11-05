<template>
  <div class="bg-surface rounded-3xl p-6 sm:p-7 border border-slate-200/80 shadow-bento flex flex-col justify-between">
    <div>
      <div class="flex items-center justify-between mb-4">
        <div>
          <span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">
            Fluxo de Entrada
          </span>
          <h3 class="text-lg font-extrabold text-color4">Rendas do Mês</h3>
        </div>
        <button
          @click="$emit('novaRenda')"
          class="p-2 rounded-full bg-color1 hover:bg-color2 text-color4 transition shadow-sm"
          title="Nova Renda"
        >
          <Plus class="w-4 h-4" />
        </button>
      </div>

      <!-- Lista de Rendas com Barra de Progresso Individual -->
      <div class="space-y-3.5 max-h-72 overflow-y-auto pr-1">
        <div
          v-for="inc in financeStore.summary?.rendas || []"
          :key="inc.id"
          class="p-3.5 rounded-2xl bg-color1/30 border border-slate-200/60 hover:border-slate-300 transition space-y-2 group"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="flex items-center gap-2.5">
              <button
                @click="financeStore.toggleIncome(inc.id)"
                class="w-6 h-6 rounded-full border-2 flex items-center justify-center transition active:scale-90"
                :class="inc.recebidoBool ? 'bg-emerald-500 border-emerald-500 text-white' : 'border-slate-300 hover:border-color2 text-transparent'"
                title="Alternar recebimento"
              >
                <Check class="w-3.5 h-3.5" />
              </button>
              <div>
                <h4 class="text-xs font-extrabold text-color4">{{ inc.descricao }}</h4>
                <p class="text-[10px] text-slate-400 font-medium">
                  Dia {{ inc.diaRecebimento }} • {{ inc.categoriaCarteira }} ({{ inc.tipo }})
                </p>
              </div>
            </div>

            <div class="text-right flex items-center gap-2">
              <span class="text-xs font-black text-color4">
                {{ formatBRL(inc.previsto) }}
              </span>
              <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition">
                <button
                  @click="$emit('editarRenda', inc)"
                  class="p-1 text-slate-400 hover:text-color4 transition"
                  title="Editar renda"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  @click.stop="solicitarExclusao(inc)"
                  class="p-1 text-slate-400 hover:text-color3 transition"
                  title="Excluir renda"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>

          <!-- Barra de Progresso (recebido / previsto) -->
          <div>
            <div class="w-full h-1.5 rounded-full bg-slate-100 overflow-hidden">
              <div
                class="h-full rounded-full transition-all duration-300"
                :class="inc.recebidoBool ? 'bg-emerald-500' : 'bg-slate-300'"
                :style="{ width: `${inc.percentual}%` }"
              />
            </div>
          </div>
        </div>

        <div
          v-if="!financeStore.summary?.rendas?.length"
          class="text-center py-8 text-xs text-slate-400"
        >
          Nenhuma renda cadastrada para este mês.
        </div>
      </div>
    </div>

    <!-- Modal In-App de Confirmação de Exclusão -->
    <Teleport to="body">
      <div v-if="rendaParaExcluir" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="rendaParaExcluir = null" />
        <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-sm p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
          <div class="flex items-center gap-3 mb-3">
            <div class="w-10 h-10 rounded-2xl bg-red-100 text-color3 flex items-center justify-center">
              <Trash2 class="w-5 h-5 text-color3" />
            </div>
            <div>
              <h4 class="text-sm font-extrabold text-color4">Excluir Renda</h4>
              <p class="text-xs text-slate-500">Esta ação não pode ser desfeita.</p>
            </div>
          </div>
          <p class="text-xs text-slate-600 mb-4">
            Deseja realmente excluir a renda <strong>{{ rendaParaExcluir.descricao }}</strong>?
          </p>
          <div class="flex items-center justify-end gap-2">
            <button type="button" @click="rendaParaExcluir = null" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">
              Cancelar
            </button>
            <button type="button" @click="executarExclusaoRenda" :disabled="excluindo" class="px-4 py-2 bg-color3 hover:bg-red-700 text-white rounded-full text-xs font-bold shadow-sm transition active:scale-95 disabled:opacity-50">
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
import { Plus, Check, Edit3, Trash2 } from 'lucide-vue-next'
import { useFinanceStore } from '~/stores/finance'
import { formatBRL } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'

defineEmits<{
  (e: 'novaRenda'): void
  (e: 'editarRenda', inc: any): void
}>()

const financeStore = useFinanceStore()
const toast = useToast()

const rendaParaExcluir = ref<any | null>(null)
const excluindo = ref(false)

function solicitarExclusao(item: any) {
  rendaParaExcluir.value = item
}

async function executarExclusaoRenda() {
  if (!rendaParaExcluir.value) return
  excluindo.value = true
  try {
    await financeStore.deleteIncome(rendaParaExcluir.value.id)
    toast.success('Renda removida com sucesso!')
    rendaParaExcluir.value = null
  } catch (err: any) {
    toast.error(err.message || 'Erro ao excluir renda')
  } finally {
    excluindo.value = false
  }
}
</script>

<template>
  <div class="p-3 rounded-2xl bg-color1/30 hover:bg-color1/60 border border-slate-200/50 transition flex items-center justify-between gap-3 group">
    <!-- Esquerda: Toggle de Conclusão e Informações Principais -->
    <div class="flex items-center gap-2.5 min-w-0">
      <!-- Alternância Renda (Recebido / Pendente) -->
      <button
        v-if="tx.tipo === 'renda' && !tx.amigo"
        type="button"
        @click="$emit('toggleIncome', Number(tx.originalId))"
        class="w-6 h-6 rounded-full border flex items-center justify-center shrink-0 transition active:scale-90 cursor-pointer"
        :class="tx.recebidoBool ? 'border-slate-300 text-slate-400 hover:border-slate-400' : 'border-amber-400 bg-amber-50 text-amber-600'"
        :title="tx.recebidoBool ? 'Recebido (clique para marcar como pendente)' : 'Pendente (clique para marcar como recebido)'"
        aria-label="Alternar status de recebimento"
      >
        <Check v-if="tx.recebidoBool" class="w-3.5 h-3.5" />
        <Clock v-else class="w-3 h-3 text-amber-600" />
      </button>

      <!-- Alternância Despesa (Paga / Pendente) -->
      <button
        v-else-if="tx.tipo === 'despesa'"
        type="button"
        @click="$emit('toggleExpense', Number(tx.originalId))"
        class="w-6 h-6 rounded-full border flex items-center justify-center shrink-0 transition active:scale-90 cursor-pointer"
        :class="tx.quitadaBool ? 'border-slate-300 text-slate-400 hover:border-slate-400' : 'border-rose-400 bg-rose-50 text-color3'"
        :title="tx.quitadaBool ? 'Paga (clique para marcar como pendente)' : 'Pendente (clique para marcar como paga)'"
        aria-label="Alternar status de pagamento"
      >
        <Check v-if="tx.quitadaBool" class="w-3.5 h-3.5" />
        <Clock v-else class="w-3 h-3 text-color3" />
      </button>

      <!-- Ícone Neutro para Devedor -->
      <div
        v-else
        class="w-6 h-6 rounded-full flex items-center justify-center shrink-0 bg-slate-200 text-color4"
      >
        <Users class="w-3.5 h-3.5" />
      </div>

      <!-- Descrição, Tag Discreta de Categoria e Subtítulo -->
      <div class="min-w-0">
        <div class="flex items-center gap-2 flex-wrap">
          <!-- Título Formatado com Primeira Letra Maiúscula -->
          <span class="text-xs font-bold text-color4 truncate block">
            {{ tituloFormatado }}
          </span>

          <!-- Tag de Categoria Exibida Apenas se For Diferente do Título -->
          <span
            v-if="deveExibirTag"
            class="px-2 py-0.5 rounded-full text-[10px] font-medium bg-slate-100 text-slate-600 border border-slate-200/70 shrink-0"
          >
            {{ tagFormatada }}
          </span>

          <span
            v-if="tx.parcelasInfo"
            class="px-2 py-0.5 rounded-full text-[10px] font-medium bg-slate-100 text-slate-600 shrink-0"
          >
            {{ tx.parcelasInfo }}
          </span>

          <span
            v-if="tx.amigo"
            class="px-2 py-0.5 rounded-full text-[10px] font-medium bg-color5/70 text-color4 shrink-0"
          >
            Devedor: {{ tx.amigo }}
          </span>
        </div>

        <p class="text-[11px] text-slate-400 font-medium truncate mt-0.5">
          {{ subtituloLimpo }}
        </p>
      </div>
    </div>

    <!-- Direita: Valor e Indicador de Pendência (Apenas Quando Não Concluído) -->
    <div class="flex items-center gap-2.5 shrink-0">
      <div class="text-right">
        <span
          class="text-xs sm:text-sm font-extrabold block"
          :class="tx.tipo === 'renda' ? 'text-emerald-600' : 'text-color3'"
        >
          {{ tx.tipo === 'renda' ? '+' : '-' }} {{ formatBRL(tx.valorCentavos) }}
        </span>
        <!-- Indicador exibido apenas quando for pendente ou aberto (não padrão) -->
        <span
          v-if="deveExibirIndicadorStatus"
          class="text-[10px] font-semibold block text-amber-700"
        >
          {{ tx.status }}
        </span>
      </div>

      <!-- Ações em Hover / Foco -->
      <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition">
        <!-- Renda -->
        <template v-if="tx.tipo === 'renda' && !tx.amigo">
          <button
            type="button"
            @click="$emit('editarRenda', tx.itemOriginal)"
            class="p-1 rounded-lg hover:bg-slate-200 text-slate-400 hover:text-color4 transition cursor-pointer"
            title="Editar renda"
            aria-label="Editar renda"
          >
            <Edit3 class="w-3.5 h-3.5" />
          </button>
          <button
            type="button"
            @click="$emit('excluirRenda', Number(tx.originalId))"
            class="p-1 rounded-lg hover:bg-red-50 text-slate-400 hover:text-color3 transition cursor-pointer"
            title="Excluir renda"
            aria-label="Excluir renda"
          >
            <Trash2 class="w-3.5 h-3.5" />
          </button>
        </template>

        <!-- Despesa -->
        <template v-else-if="tx.tipo === 'despesa'">
          <button
            type="button"
            @click="$emit('editarDespesa', tx.itemOriginal)"
            class="p-1 rounded-lg hover:bg-slate-200 text-slate-400 hover:text-color4 transition cursor-pointer"
            title="Editar despesa"
            aria-label="Editar despesa"
          >
            <Edit3 class="w-3.5 h-3.5" />
          </button>
          <button
            type="button"
            @click="$emit('excluirDespesa', Number(tx.originalId))"
            class="p-1 rounded-lg hover:bg-red-50 text-slate-400 hover:text-color3 transition cursor-pointer"
            title="Excluir despesa"
            aria-label="Excluir despesa"
          >
            <Trash2 class="w-3.5 h-3.5" />
          </button>
        </template>

        <!-- Devedor -->
        <template v-else-if="tx.amigo">
          <button
            type="button"
            @click="$emit('editarDevedor', tx.itemOriginal)"
            class="p-1 rounded-lg hover:bg-slate-200 text-slate-400 hover:text-color4 transition cursor-pointer"
            title="Editar devedor"
            aria-label="Editar devedor"
          >
            <Edit3 class="w-3.5 h-3.5" />
          </button>
          <button
            type="button"
            @click="$emit('excluirDevedor', Number(tx.originalId))"
            class="p-1 rounded-lg hover:bg-red-50 text-slate-400 hover:text-color3 transition cursor-pointer"
            title="Excluir devedor"
            aria-label="Excluir devedor"
          >
            <Trash2 class="w-3.5 h-3.5" />
          </button>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Check, Clock, Users, Edit3, Trash2 } from 'lucide-vue-next'
import { formatBRL } from '~/composables/useFormat'
import { formatCategoriaLabel, formatCapitalize } from '~/utils/categoriaLabel'

export interface ItemTransacaoVisual {
  id: string | number
  originalId?: number
  itemOriginal?: any
  descricao: string
  subtitulo: string
  categoriaTag?: string
  valorCentavos: number
  tipo: 'renda' | 'despesa'
  status: string
  recebidoBool?: boolean
  quitadaBool?: boolean
  subcategoriaRenda?: 'Fixa' | 'Avulsa' | string
  parcelasInfo?: string
  amigo?: string
}

const props = defineProps<{
  tx: ItemTransacaoVisual
}>()

defineEmits<{
  (e: 'toggleIncome', id: number): void
  (e: 'toggleExpense', id: number): void
  (e: 'editarRenda', inc: any): void
  (e: 'excluirRenda', id: number): void
  (e: 'editarDespesa', exp: any): void
  (e: 'excluirDespesa', id: number): void
  (e: 'editarDevedor', debtor: any): void
  (e: 'excluirDevedor', id: number): void
}>()

const tituloFormatado = computed(() => formatCapitalize(props.tx.descricao))

const tagFormatada = computed(() => {
  return formatCategoriaLabel(props.tx.categoriaTag)
})

// Exibir a tag de categoria somente quando for diferente do título/descrição
const deveExibirTag = computed(() => {
  if (!tagFormatada.value) return false
  const tagNorm = tagFormatada.value.trim().toLowerCase()
  const titNorm = tituloFormatado.value.trim().toLowerCase()
  return tagNorm !== titNorm && tagNorm !== 'geral'
})

// Subtítulo: remove "Carteira: X" se for igual ao nome ou à tag
const subtituloLimpo = computed(() => {
  let sub = props.tx.subtitulo || ''
  const tag = tagFormatada.value.toLowerCase()
  const tit = tituloFormatado.value.toLowerCase()

  // Se contiver Carteira: Livre / Salario / VA e já estiver no título/tag
  if (sub.includes('• Carteira:')) {
    const partes = sub.split('• Carteira:')
    const carteiraNome = partes[1]?.trim().toLowerCase() || ''
    if (carteiraNome === tag || carteiraNome === tit || (carteiraNome === 'salario' && tag.includes('livre'))) {
      sub = partes[0].trim()
    }
  }
  return sub
})

// Mostrar indicador apenas quando o status for diferente do padrão (não recebido ou não pago)
const deveExibirIndicadorStatus = computed(() => {
  const st = props.tx.status?.toLowerCase() || ''
  if (st === 'recebido' || st === 'paga') {
    return false
  }
  return true
})
</script>

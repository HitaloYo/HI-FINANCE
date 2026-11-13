<template>
  <span class="tabular-nums whitespace-nowrap" :class="classe">{{ texto }}</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useFinanceStore } from '~/stores/finance'
import { formatBRL } from '~/composables/useFormat'

// Exibe um valor em reais respeitando o modo "ocultar valores".
// sinal: mostra +/− e colore (verde entrada, vermelho saída).
const props = withDefaults(defineProps<{ centavos: number | null | undefined; sinal?: boolean; tipo?: 'entrada' | 'saida' | null }>(), { sinal: false, tipo: null })
const store = useFinanceStore()

const negativo = computed(() => props.tipo === 'saida' || (props.tipo === null && (props.centavos ?? 0) < 0))
const texto = computed(() => {
  if (store.hideSensitiveValues) return 'R$ •••'
  const abs = Math.abs(props.centavos ?? 0)
  const base = formatBRL(abs)
  if (props.sinal) return (negativo.value ? '− ' : '+ ') + base
  return (props.centavos ?? 0) < 0 ? '− ' + base : base
})
const classe = computed(() => {
  if (!props.sinal) return ''
  return negativo.value ? 'text-rose-700' : 'text-emerald-700'
})
</script>

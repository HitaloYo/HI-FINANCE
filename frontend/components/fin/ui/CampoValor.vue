<template>
  <div class="relative">
    <span class="absolute left-3 top-1/2 -translate-y-1/2 text-sm text-slate-500 pointer-events-none">R$</span>
    <input
      :id="id"
      v-model="texto"
      type="text"
      inputmode="decimal"
      autocomplete="off"
      class="campo pl-9 tabular-nums"
      placeholder="0,00"
      :required="required"
      @blur="formatar"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { reaisToCentavos } from '~/composables/useFormat'

// Campo de dinheiro: aceita "1.250,50", "1250.5" ou "1250" e emite centavos.
const props = defineProps<{ modelValue: number; id?: string; required?: boolean }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: number): void }>()

const fmt = (c: number) => c ? (c / 100).toLocaleString('pt-BR', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) : ''
const texto = ref(fmt(props.modelValue))

watch(texto, (v) => {
  const s = v.includes(',') ? v : v.replace('.', ',')
  emit('update:modelValue', reaisToCentavos(s))
})
watch(() => props.modelValue, (c) => {
  const s = texto.value.includes(',') ? texto.value : texto.value.replace('.', ',')
  if (reaisToCentavos(s) !== c) texto.value = fmt(c)
})
function formatar() {
  texto.value = fmt(props.modelValue)
}
</script>

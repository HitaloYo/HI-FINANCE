<template>
  <span class="inline-flex items-center select-none" :style="{ color: cor }" :aria-label="bandeira || 'Cartão'">
    <!-- Mastercard: círculos com halo sutil para não sumir sobre vermelho/laranja -->
    <svg v-if="chave === 'mastercard'" width="28" height="18" viewBox="0 0 28 18" fill="none" aria-hidden="true">
      <rect
        x="0.5"
        y="0.5"
        width="27"
        height="17"
        rx="8.5"
        :fill="variante === 'dark' ? 'rgba(9, 9, 11, 0.10)' : 'rgba(9, 9, 11, 0.28)'"
      />
      <circle cx="10.5" cy="9" r="6.5" fill="#EB001B" />
      <circle cx="17.5" cy="9" r="6.5" fill="#F79E1B" fill-opacity="0.92" />
    </svg>

    <!-- Visa -->
    <span v-else-if="chave === 'visa'" class="text-[15px] font-extrabold italic tracking-tight leading-none">
      VISA
    </span>

    <!-- Elo -->
    <span v-else-if="chave === 'elo'" class="inline-flex items-center gap-1 text-[13px] font-bold tracking-tight leading-none">
      <span>elo</span>
      <svg width="10" height="10" viewBox="0 0 10 10" fill="none" aria-hidden="true">
        <circle cx="2" cy="5" r="1.4" fill="#FFCB05" />
        <circle cx="5" cy="2.5" r="1.4" fill="#EF4123" />
        <circle cx="8" cy="5" r="1.4" fill="#00A4E0" />
      </svg>
    </span>

    <!-- American Express -->
    <span
      v-else-if="chave === 'amex'"
      class="px-1.5 py-0.5 rounded text-[10px] font-extrabold tracking-wider leading-none border"
      :style="{ borderColor: cor }"
    >
      AMEX
    </span>

    <!-- Hipercard -->
    <span v-else-if="chave === 'hipercard'" class="text-[12px] font-extrabold tracking-tight leading-none">
      Hipercard
    </span>

    <!-- Fallback para "Outra", string vazia (fatura importada) ou bandeira desconhecida -->
    <svg v-else width="22" height="16" viewBox="0 0 24 18" fill="none" aria-hidden="true">
      <rect x="1" y="1" width="22" height="16" rx="3" stroke="currentColor" stroke-width="1.6" />
      <path d="M1 6H23" stroke="currentColor" stroke-width="1.6" />
      <path d="M5 12H10" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" />
    </svg>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { normalizarBandeira, type VarianteLogoCartao } from '~/composables/usePaletaCartao'

const props = withDefaults(defineProps<{
  bandeira?: string | null
  variante?: VarianteLogoCartao
}>(), {
  bandeira: '',
  variante: 'light'
})

const chave = computed(() => normalizarBandeira(props.bandeira))
const cor = computed(() => (props.variante === 'dark' ? '#09090b' : '#ffffff'))
</script>

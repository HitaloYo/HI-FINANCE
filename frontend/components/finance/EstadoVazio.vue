<template>
  <div class="py-8 px-4 text-center flex flex-col items-center justify-center space-y-2.5">
    <div class="w-10 h-10 rounded-2xl bg-color1/80 border border-slate-200/60 flex items-center justify-center text-slate-400">
      <component :is="icone || Inbox" class="w-5 h-5" />
    </div>
    <div class="space-y-0.5 max-w-xs">
      <p class="text-xs font-bold text-color4">
        {{ mensagem }}
      </p>
      <p v-if="submensagem" class="text-[11px] text-slate-400">
        {{ submensagem }}
      </p>
    </div>
    <button
      v-if="textoAcao"
      type="button"
      @click="$emit('acao')"
      class="mt-1 px-3 py-1.5 rounded-full bg-color1 hover:bg-slate-200 border border-slate-200 text-color4 text-xs font-semibold transition active:scale-95 cursor-pointer"
    >
      {{ textoAcao }}
    </button>
  </div>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import { Inbox } from 'lucide-vue-next'

withDefaults(
  defineProps<{
    mensagem: string
    submensagem?: string
    textoAcao?: string
    icone?: Component
  }>(),
  {
    submensagem: '',
    textoAcao: '',
    icone: undefined
  }
)

defineEmits<{
  (e: 'acao'): void
}>()
</script>

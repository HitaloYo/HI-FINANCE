<template>
  <Teleport to="body">
    <div v-if="open" class="fixed inset-0 z-50 flex items-end sm:items-center justify-center sm:p-4 font-ui" role="dialog" aria-modal="true" :aria-label="titulo">
      <div class="absolute inset-0 bg-slate-900/40" @click="$emit('close')" />
      <div
        class="relative w-full bg-white sm:rounded-lg rounded-t-lg shadow-xl flex flex-col max-h-[92vh]"
        :class="largura"
      >
        <header class="flex items-start justify-between gap-4 px-5 pt-4 pb-3 border-b border-slate-200">
          <div>
            <h2 class="text-base font-semibold text-slate-900">{{ titulo }}</h2>
            <p v-if="subtitulo" class="text-sm text-slate-500 mt-0.5">{{ subtitulo }}</p>
          </div>
          <button type="button" class="p-1 -mr-1 rounded text-slate-400 hover:text-slate-700 hover:bg-slate-100" aria-label="Fechar" @click="$emit('close')">
            <X class="w-5 h-5" />
          </button>
        </header>
        <div class="px-5 py-4 overflow-y-auto">
          <slot />
        </div>
        <footer v-if="$slots.footer" class="px-5 py-3 border-t border-slate-200 flex items-center justify-end gap-2 bg-slate-50 sm:rounded-b-lg">
          <slot name="footer" />
        </footer>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, toRef } from 'vue'
import { X } from 'lucide-vue-next'
import { useScrollLock } from '~/composables/useScrollLock'

const props = withDefaults(defineProps<{ open: boolean; titulo: string; subtitulo?: string; tamanho?: 'sm' | 'md' | 'lg' | 'xl' }>(), { tamanho: 'md' })
const emit = defineEmits<{ (e: 'close'): void }>()

const largura = computed(() => ({ sm: 'sm:max-w-sm', md: 'sm:max-w-lg', lg: 'sm:max-w-3xl', xl: 'sm:max-w-4xl' })[props.tamanho])
useScrollLock(toRef(props, 'open'))

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.open) emit('close')
}
onMounted(() => document.addEventListener('keydown', onKey))
onBeforeUnmount(() => document.removeEventListener('keydown', onKey))
</script>

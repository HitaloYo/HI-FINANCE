<template>
  <div class="fixed top-6 right-6 z-50 flex flex-col gap-2 max-w-sm w-full pointer-events-none">
    <TransitionGroup
      enter-active-class="transform ease-out duration-300 transition"
      enter-from-class="translate-y-2 opacity-0 sm:translate-y-0 sm:translate-x-2"
      enter-to-class="translate-y-0 opacity-100 sm:translate-x-0"
      leave-active-class="transition ease-in duration-200"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-for="toast in toasts"
        :key="toast.id"
        class="pointer-events-auto flex items-center justify-between p-4 rounded-2xl shadow-xl border backdrop-blur-md"
        :class="getToastClass(toast.type)"
      >
        <div class="flex items-center gap-3">
          <CheckCircle2 v-if="toast.type === 'success'" class="w-5 h-5 text-emerald-600 flex-shrink-0" />
          <AlertCircle v-else-if="toast.type === 'error'" class="w-5 h-5 text-color3 flex-shrink-0" />
          <Info v-else class="w-5 h-5 text-color4 flex-shrink-0" />
          <p class="text-sm font-semibold text-color4">{{ toast.message }}</p>
        </div>
        <button
          @click="remove(toast.id)"
          class="p-1 rounded-full text-slate-400 hover:text-color4 hover:bg-black/5 transition"
          aria-label="Fechar notificação"
        >
          <X class="w-4 h-4" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<script setup lang="ts">
import { CheckCircle2, AlertCircle, Info, X } from 'lucide-vue-next'
import { useToast } from '~/composables/useToast'

const { toasts, remove } = useToast()

function getToastClass(type: string) {
  switch (type) {
    case 'success':
      return 'bg-white/95 border-emerald-200 text-emerald-950'
    case 'error':
      return 'bg-white/95 border-red-200 text-red-950'
    default:
      return 'bg-white/95 border-slate-200 text-color4'
  }
}
</script>

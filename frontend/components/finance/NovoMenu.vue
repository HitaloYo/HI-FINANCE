<template>
  <div class="relative" ref="menuRef">
    <button
      type="button"
      @click="toggleMenu"
      class="px-4 py-2 rounded-full bg-color2 hover:bg-amber-400 text-color4 font-extrabold text-xs flex items-center gap-1.5 shadow-xs transition active:scale-95 cursor-pointer"
      :aria-expanded="isOpen"
      aria-haspopup="true"
    >
      <Plus class="w-4 h-4 text-color4 transition-transform duration-200" :class="{ 'rotate-45': isOpen }" />
      <span>Novo</span>
    </button>

    <Transition
      enter-active-class="transition duration-150 ease-out"
      enter-from-class="transform scale-95 opacity-0 -translate-y-1"
      enter-to-class="transform scale-100 opacity-100 translate-y-0"
      leave-active-class="transition duration-100 ease-in"
      leave-from-class="transform scale-100 opacity-100 translate-y-0"
      leave-to-class="transform scale-95 opacity-0 -translate-y-1"
    >
      <div
        v-if="isOpen"
        class="absolute right-0 mt-2 w-48 bg-surface rounded-2xl border border-slate-200/90 shadow-xl p-1.5 z-40 space-y-0.5"
      >
        <button
          type="button"
          @click="selecionar('receita')"
          class="w-full flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs font-semibold text-color4 hover:bg-color1 transition text-left cursor-pointer"
        >
          <div class="w-6 h-6 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
            <ArrowDownLeft class="w-3.5 h-3.5" />
          </div>
          <span>Receita</span>
        </button>

        <button
          type="button"
          @click="selecionar('despesa')"
          class="w-full flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs font-semibold text-color4 hover:bg-color1 transition text-left cursor-pointer"
        >
          <div class="w-6 h-6 rounded-lg bg-rose-50 text-color3 flex items-center justify-center shrink-0">
            <ArrowUpRight class="w-3.5 h-3.5" />
          </div>
          <span>Despesa</span>
        </button>

        <button
          type="button"
          @click="selecionar('devedor')"
          class="w-full flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs font-semibold text-color4 hover:bg-color1 transition text-left cursor-pointer"
        >
          <div class="w-6 h-6 rounded-lg bg-color1 text-color4 flex items-center justify-center shrink-0">
            <UserPlus class="w-3.5 h-3.5" />
          </div>
          <span>Devedor</span>
        </button>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { Plus, ArrowDownLeft, ArrowUpRight, UserPlus } from 'lucide-vue-next'

const emit = defineEmits<{
  (e: 'novaRenda'): void
  (e: 'novaDespesa'): void
  (e: 'novoDevedor'): void
}>()

const isOpen = ref(false)
const menuRef = ref<HTMLElement | null>(null)

function toggleMenu() {
  isOpen.value = !isOpen.value
}

function selecionar(tipo: 'receita' | 'despesa' | 'devedor') {
  isOpen.value = false
  if (tipo === 'receita') emit('novaRenda')
  else if (tipo === 'despesa') emit('novaDespesa')
  else if (tipo === 'devedor') emit('novoDevedor')
}

function handleClickOutside(event: MouseEvent) {
  if (menuRef.value && !menuRef.value.contains(event.target as Node)) {
    isOpen.value = false
  }
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleKeydown)
})
</script>

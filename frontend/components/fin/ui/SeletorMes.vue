<template>
  <div class="inline-flex items-center rounded-md border border-slate-300 bg-white h-9">
    <button type="button" class="px-2 h-full text-slate-500 hover:text-slate-900" aria-label="Mês anterior" @click="mover(-1)">
      <ChevronLeft class="w-4 h-4" />
    </button>
    <label class="relative px-1 text-sm font-medium text-slate-900 min-w-[8.5rem] text-center cursor-pointer select-none">
      {{ rotulo }}
      <input type="month" :value="store.currentMonth" class="absolute inset-0 opacity-0 cursor-pointer" aria-label="Escolher mês" @change="escolher" />
    </label>
    <button type="button" class="px-2 h-full text-slate-500 hover:text-slate-900" aria-label="Próximo mês" @click="mover(1)">
      <ChevronRight class="w-4 h-4" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
import { useFinanceStore } from '~/stores/finance'
import { nomeMes, somarMes } from '~/utils/datas'

const store = useFinanceStore()
const rotulo = computed(() => nomeMes(store.currentMonth))

function mover(delta: number) {
  store.setMonth(somarMes(store.currentMonth, delta))
}
function escolher(e: Event) {
  const v = (e.target as HTMLInputElement).value
  if (v) store.setMonth(v)
}
</script>

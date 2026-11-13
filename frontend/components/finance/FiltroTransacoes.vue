<template>
  <div class="flex items-center p-1 bg-color1/70 border border-slate-200/50 rounded-full gap-1 overflow-x-auto scrollbar-none">
    <button
      v-for="aba in abas"
      :key="aba.id"
      type="button"
      @click="$emit('update:modelValue', aba.id)"
      class="py-1 px-3 rounded-full text-xs font-semibold transition text-center whitespace-nowrap active:scale-95 cursor-pointer"
      :class="modelValue === aba.id ? 'bg-white text-color4 shadow-xs border border-slate-200/60' : 'text-slate-500 hover:text-color4'"
    >
      {{ aba.nome }}
    </button>
  </div>
</template>

<script setup lang="ts">
export type TipoFiltroTransacao = 'todas' | 'receitas' | 'despesas' | 'devedores'

defineProps<{
  modelValue: TipoFiltroTransacao
}>()

defineEmits<{
  (e: 'update:modelValue', valor: TipoFiltroTransacao): void
}>()

const abas: { id: TipoFiltroTransacao; nome: string }[] = [
  { id: 'todas', nome: 'Todas' },
  { id: 'receitas', nome: 'Receitas' },
  { id: 'despesas', nome: 'Despesas' },
  { id: 'devedores', nome: 'Devedores' }
]
</script>

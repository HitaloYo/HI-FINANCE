<template>
  <div class="text-center py-10 px-4">
    <p class="text-sm font-medium text-slate-700">{{ titulo }}</p>
    <p v-if="texto" class="text-sm text-slate-500 mt-1 max-w-sm mx-auto">{{ texto }}</p>
    <div v-if="$slots.default" class="mt-4 flex justify-center gap-2"><slot /></div>
  </div>
</template>

<script setup lang="ts">
defineProps<{ titulo: string; texto?: string }>()
</script>

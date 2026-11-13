<template>
  <section class="bg-white border border-slate-200 rounded-lg">
    <header v-if="titulo || $slots.acoes" class="flex items-center justify-between gap-3 px-4 py-3 border-b border-slate-200">
      <div class="min-w-0">
        <h2 class="text-sm font-semibold text-slate-900">{{ titulo }}</h2>
        <p v-if="subtitulo" class="text-xs text-slate-500 mt-0.5">{{ subtitulo }}</p>
      </div>
      <div class="flex items-center gap-2 shrink-0"><slot name="acoes" /></div>
    </header>
    <div :class="semPadding ? '' : 'p-4'"><slot /></div>
  </section>
</template>

<script setup lang="ts">
defineProps<{ titulo?: string; subtitulo?: string; semPadding?: boolean }>()
</script>

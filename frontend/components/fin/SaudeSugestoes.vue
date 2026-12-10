<template>
  <FinUiPainel
    titulo="Sugestões práticas"
    subtitulo="Ações calculadas sobre seus dados reais, sem fórmulas genéricas."
    sem-padding
  >
    <ul v-if="sugestoes.length" class="divide-y divide-slate-100">
      <li v-for="item in sugestoes" :key="item.id" class="px-4 py-3.5 space-y-1.5">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <span class="etiqueta mb-1" :class="estiloPrioridadeSugestao(item.prioridade).badge">
              {{ estiloPrioridadeSugestao(item.prioridade).rotulo }}
            </span>
            <h3 class="text-sm font-semibold text-slate-900">{{ item.titulo }}</h3>
          </div>
          <NuxtLink
            v-if="item.acaoRota && item.acaoLabel"
            :to="item.acaoRota"
            class="btn-sec h-7 px-2.5 text-xs shrink-0 transition-[background-color,transform] duration-150 ease-out active:scale-[0.97]"
          >
            {{ item.acaoLabel }}
          </NuxtLink>
        </div>
        <p class="text-sm text-slate-600 leading-relaxed">
          {{ ocultar ? 'Valores ocultos no modo privacidade. Desative o ícone de olho para ler os valores.' : item.descricao }}
        </p>
        <p class="text-xs text-slate-400">Base: {{ item.fonte }}</p>
      </li>
    </ul>
    <FinUiVazio
      v-else
      titulo="Nenhum ponto crítico neste mês"
      texto="Seu fluxo de caixa, sua reserva e seus compromissos estão dentro das faixas saudáveis."
    />
  </FinUiPainel>
</template>

<script setup lang="ts">
import type { SugestaoSaude } from '~/stores/finance'
import { estiloPrioridadeSugestao } from '~/utils/saudeFormat'

defineProps<{
  sugestoes: SugestaoSaude[]
  ocultar: boolean
}>()
</script>

<template>
  <FinUiModal :open="ui.state.confirm.open" :titulo="ui.state.confirm.titulo" tamanho="sm" @close="ui.responder(false)">
    <p class="text-sm text-slate-600 whitespace-pre-line">{{ ui.state.confirm.mensagem }}</p>
    <template #footer>
      <button type="button" class="btn-sec" @click="ui.responder(false)">Cancelar</button>
      <button type="button" :class="ui.state.confirm.perigo ? 'btn-perigo' : 'btn'" @click="ui.responder(true)">{{ ui.state.confirm.confirmar }}</button>
    </template>
  </FinUiModal>
</template>

<script setup lang="ts">
import { useFinUI } from '~/composables/useFinUI'
const ui = useFinUI()
</script>

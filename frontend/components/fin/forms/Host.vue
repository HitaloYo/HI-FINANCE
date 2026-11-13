<template>
  <component :is="atual" v-if="atual" :key="chave" :payload="ui.state.payload" @close="ui.fechar()" />
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useFinUI } from '~/composables/useFinUI'
import Despesa from './Despesa.vue'
import Receita from './Receita.vue'
import Compra from './Compra.vue'
import Cartao from './Cartao.vue'
import Fatura from './Fatura.vue'
import Meta from './Meta.vue'
import Aporte from './Aporte.vue'
import Devedor from './Devedor.vue'
import Reserva from './Reserva.vue'

const ui = useFinUI()
const mapa = { despesa: Despesa, receita: Receita, compra: Compra, cartao: Cartao, fatura: Fatura, meta: Meta, aporte: Aporte, devedor: Devedor, reserva: Reserva }
const atual = computed(() => (ui.state.form ? mapa[ui.state.form] : null))
// Remonta o formulário a cada abertura para começar com os dados certos.
const chave = ref(0)
watch(() => ui.state.form, () => { chave.value++ })
</script>

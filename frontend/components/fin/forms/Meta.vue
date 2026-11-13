<template>
  <FinUiModal :open="true" :titulo="editando ? 'Editar meta' : 'Nova meta'" @close="$emit('close')">
    <form id="form-meta" class="space-y-4" @submit.prevent="salvar">
      <div>
        <label class="rotulo" for="m-item">O que você quer comprar ou juntar</label>
        <input id="m-item" v-model="f.itemDesejado" class="campo" required placeholder="Ex.: Notebook novo, viagem" />
      </div>
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="rotulo" for="m-custo">Quanto custa</label>
          <FinUiCampoValor id="m-custo" v-model="f.custoTotalEstimadoCentavos" required />
        </div>
        <div>
          <label class="rotulo" for="m-prazo">Até quando</label>
          <input id="m-prazo" v-model="f.prazoDesejado" type="month" class="campo" />
          <p class="ajuda">Deixe vazio se não tiver prazo.</p>
        </div>
      </div>
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="rotulo" for="m-res">Já guardado</label>
          <FinUiCampoValor id="m-res" v-model="f.valorJaReservadoCentavos" />
          <p class="ajuda">Os aportes mensais atualizam este valor.</p>
        </div>
        <div>
          <label class="rotulo" for="m-prio">Prioridade</label>
          <select id="m-prio" v-model="f.prioridade" class="campo">
            <option value="Alta">Alta</option>
            <option value="Media">Média</option>
            <option value="Baixa">Baixa</option>
          </select>
        </div>
      </div>
    </form>
    <template #footer>
      <button v-if="editando" type="button" class="btn-sec mr-auto text-rose-700" @click="excluir">Excluir</button>
      <button type="button" class="btn-sec" @click="$emit('close')">Cancelar</button>
      <button type="submit" form="form-meta" class="btn" :disabled="salvando">Salvar</button>
    </template>
  </FinUiModal>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useFinanceStore, type FuturePurchase } from '~/stores/finance'
import { useToast } from '~/composables/useToast'
import { useFinUI } from '~/composables/useFinUI'

const props = defineProps<{ payload: FuturePurchase | null }>()
const emit = defineEmits<{ (e: 'close'): void }>()
const store = useFinanceStore()
const toast = useToast()
const ui = useFinUI()

const editando = computed(() => !!props.payload?.id)
const p = props.payload
const f = reactive({
  itemDesejado: p?.itemDesejado || '',
  custoTotalEstimadoCentavos: p?.custoTotalEstimadoCentavos || 0,
  valorJaReservadoCentavos: p?.valorJaReservadoCentavos || 0,
  prazoDesejado: p?.prazoDesejado || '',
  prioridade: p?.prioridade || 'Media'
})

const salvando = ref(false)
async function salvar() {
  salvando.value = true
  try {
    if (editando.value) await store.updateFuturePurchase(p!.id, f)
    else await store.createFuturePurchase(f)
    toast.success('Meta salva')
    emit('close')
  } catch (e: any) {
    toast.error(e.message || 'Não foi possível salvar')
  } finally {
    salvando.value = false
  }
}
async function excluir() {
  const ok = await ui.confirmar({ titulo: 'Excluir meta?', mensagem: 'Os aportes registrados e as despesas geradas por eles também serão removidos.', confirmar: 'Excluir', perigo: true })
  if (!ok) return
  await store.deleteFuturePurchase(p!.id)
  emit('close')
}
</script>

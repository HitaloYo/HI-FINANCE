<template>
  <FinUiModal :open="true" :titulo="editando ? 'Editar valor a receber' : 'Alguém te deve'" tamanho="sm" @close="$emit('close')">
    <form id="form-devedor" class="space-y-4" @submit.prevent="salvar">
      <div>
        <label class="rotulo" for="v-nome">Pessoa</label>
        <input id="v-nome" v-model="f.nome" class="campo" required placeholder="Nome" />
      </div>
      <div>
        <label class="rotulo" for="v-valor">Quanto ela te deve</label>
        <FinUiCampoValor id="v-valor" v-model="f.valor" />
        <p class="ajuda">Quando a pessoa pagar, edite e coloque o valor restante (ou zero).</p>
      </div>
    </form>
    <template #footer>
      <button v-if="editando" type="button" class="btn-sec mr-auto text-rose-700" @click="excluir">Excluir</button>
      <button type="button" class="btn-sec" @click="$emit('close')">Cancelar</button>
      <button type="submit" form="form-devedor" class="btn" :disabled="salvando">Salvar</button>
    </template>
  </FinUiModal>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useReceiptStore, type DebtorAccount } from '~/stores/receipts'
import { useToast } from '~/composables/useToast'
import { useFinUI } from '~/composables/useFinUI'

const props = defineProps<{ payload: DebtorAccount | null }>()
const emit = defineEmits<{ (e: 'close'): void }>()
const store = useReceiptStore()
const toast = useToast()
const ui = useFinUI()

const editando = computed(() => !!props.payload?.id)
const f = reactive({ nome: props.payload?.pessoaAssociada || '', valor: props.payload?.saldoCentavos || 0 })

const salvando = ref(false)
async function salvar() {
  salvando.value = true
  try {
    if (editando.value) await store.updateDebtor(props.payload!.id, f.nome.trim(), f.valor)
    else await store.createDebtor(f.nome.trim(), f.valor)
    toast.success('Salvo')
    emit('close')
  } catch (e: any) {
    toast.error(e.message || 'Não foi possível salvar')
  } finally {
    salvando.value = false
  }
}
async function excluir() {
  const ok = await ui.confirmar({ titulo: `Remover ${f.nome}?`, mensagem: 'O histórico de rateios com essa pessoa também será apagado.', confirmar: 'Remover', perigo: true })
  if (!ok) return
  await store.deleteDebtor(props.payload!.id)
  emit('close')
}
</script>

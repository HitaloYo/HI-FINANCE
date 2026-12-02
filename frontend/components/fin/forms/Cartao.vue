<template>
  <FinUiModal :open="true" :titulo="editando ? 'Editar cartão' : 'Novo cartão'" tamanho="xl" @close="$emit('close')">
    <div class="grid gap-5 md:grid-cols-[360px_1fr] md:items-start">
      <div class="rounded-xl bg-slate-100 p-4 md:sticky md:top-0">
        <div class="max-w-[360px] mx-auto">
          <FinCartaoCarteira :cartao="cartaoPreview" acabamento="clean" ocultar-acoes />
        </div>
      </div>
      <form id="form-cartao" class="space-y-4 min-w-0" @submit.prevent="salvar">
        <div class="grid grid-cols-3 gap-3">
          <div class="col-span-2">
            <label class="rotulo" for="k-nome">Nome</label>
            <input id="k-nome" v-model="f.nome" class="campo" required placeholder="Ex.: Nubank" />
          </div>
          <div>
            <label class="rotulo" for="k-dig">Final</label>
            <input id="k-dig" v-model="f.ultimosDigitos" class="campo" maxlength="4" inputmode="numeric" placeholder="1234" />
          </div>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="rotulo" for="k-band">Bandeira</label>
            <select id="k-band" v-model="f.bandeira" class="campo">
              <option v-for="b in ['Mastercard', 'Visa', 'Elo', 'American Express', 'Hipercard', 'Outra']" :key="b">{{ b }}</option>
            </select>
          </div>
          <div>
            <label class="rotulo" for="k-lim">Limite</label>
            <FinUiCampoValor id="k-lim" v-model="f.limiteCentavos" />
          </div>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="rotulo" for="k-fech">Dia do fechamento</label>
            <input id="k-fech" v-model.number="f.diaFechamento" type="number" min="1" max="31" class="campo" required />
          </div>
          <div>
            <label class="rotulo" for="k-venc">Dia do vencimento</label>
            <input id="k-venc" v-model.number="f.diaVencimento" type="number" min="1" max="31" class="campo" required />
          </div>
        </div>
        <div>
          <span class="rotulo">Cor</span>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="c in PALETA_AMPLA_CORES" :key="c.hex" type="button" :title="c.nome"
              class="w-7 h-7 rounded-md border-2" :class="f.corHex === c.hex ? 'border-slate-900' : 'border-transparent'"
              :style="{ backgroundColor: c.hex }" @click="f.corHex = c.hex"
            />
          </div>
        </div>
      </form>
    </div>
    <template #footer>
      <button v-if="editando" type="button" class="btn-sec mr-auto text-rose-700" @click="excluir">Excluir</button>
      <button type="button" class="btn-sec" @click="$emit('close')">Cancelar</button>
      <button type="submit" form="form-cartao" class="btn" :disabled="salvando">Salvar</button>
    </template>
  </FinUiModal>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useFinanceStore, type CreditCard } from '~/stores/finance'
import { useToast } from '~/composables/useToast'
import { useFinUI } from '~/composables/useFinUI'
import { PALETA_AMPLA_CORES } from '~/composables/useColors'

const props = defineProps<{ payload: (Partial<CreditCard> & { aoSalvar?: () => void }) | null }>()
const emit = defineEmits<{ (e: 'close'): void }>()
const store = useFinanceStore()
const toast = useToast()
const ui = useFinUI()

const editando = computed(() => !!props.payload?.id)
const p = props.payload || {}
const f = reactive({
  nome: p.nome || '',
  bandeira: p.bandeira || 'Mastercard',
  ultimosDigitos: p.ultimosDigitos || '',
  limiteCentavos: p.limiteCentavos || 0,
  diaFechamento: p.diaFechamento || 1,
  diaVencimento: p.diaVencimento || 10,
  corHex: p.corHex || '#820ad1'
})

const cartaoPreview = computed(() => ({
  ...f,
  nome: f.nome.trim() || 'Nome do cartão'
}))

const salvando = ref(false)
async function salvar() {
  salvando.value = true
  try {
    if (editando.value) await store.updateCard(props.payload!.id!, f)
    else await store.createCard(f)
    toast.success('Cartão salvo')
    props.payload?.aoSalvar?.()
    emit('close')
  } catch (e: any) {
    toast.error(e.message || 'Não foi possível salvar')
  } finally {
    salvando.value = false
  }
}
async function excluir() {
  const ok = await ui.confirmar({ titulo: 'Excluir cartão?', mensagem: 'As faturas deste cartão e as despesas geradas por elas também serão removidas.', confirmar: 'Excluir', perigo: true })
  if (!ok) return
  await store.deleteCard(props.payload!.id!)
  props.payload?.aoSalvar?.()
  toast.success('Cartão excluído')
  emit('close')
}
</script>

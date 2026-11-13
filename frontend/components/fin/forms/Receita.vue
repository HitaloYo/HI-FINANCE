<template>
  <FinUiModal :open="true" :titulo="editando ? 'Editar receita' : 'Nova receita'" @close="$emit('close')">
    <form id="form-receita" class="space-y-4" @submit.prevent="salvar">
      <div>
        <label class="rotulo" for="r-desc">Descrição</label>
        <input id="r-desc" v-model="f.descricao" class="campo" required placeholder="Ex.: Salário" />
      </div>
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="rotulo" for="r-valor">Valor</label>
          <FinUiCampoValor id="r-valor" v-model="f.valorCentavos" required />
        </div>
        <div>
          <label class="rotulo" for="r-dia">Dia do recebimento</label>
          <input id="r-dia" v-model.number="f.diaRecebimento" type="number" min="1" max="31" class="campo" required />
        </div>
      </div>
      <div>
        <label class="rotulo" for="r-orig">Tipo</label>
        <select id="r-orig" v-model="f.categoriaCarteira" class="campo">
          <option v-for="o in origensRenda" :key="o.valor" :value="o.valor">{{ o.nome }}</option>
        </select>
        <p class="ajuda">Vales entram no saldo do próprio vale; salário e extras entram no saldo da conta.</p>
      </div>
      <div class="space-y-2 pt-1">
        <label class="flex items-center gap-2 text-sm text-slate-700">
          <input v-model="f.recebido" type="checkbox" class="rounded border-slate-300 text-brand focus:ring-brand/30" /> Já recebi
        </label>
        <label class="flex items-start gap-2 text-sm text-slate-700">
          <input v-model="fixa" type="checkbox" class="mt-0.5 rounded border-slate-300 text-brand focus:ring-brand/30" />
          <span>Recebo todo mês <span class="block text-xs text-slate-500">É copiada para os próximos meses como valor a receber.</span></span>
        </label>
      </div>
    </form>
    <template #footer>
      <button v-if="editando" type="button" class="btn-sec mr-auto text-rose-700" @click="excluir">Excluir</button>
      <button type="button" class="btn-sec" @click="$emit('close')">Cancelar</button>
      <button type="submit" form="form-receita" class="btn" :disabled="salvando">{{ salvando ? 'Salvando…' : 'Salvar' }}</button>
    </template>
  </FinUiModal>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useFinanceStore, type Income } from '~/stores/finance'
import { useToast } from '~/composables/useToast'
import { useFinUI } from '~/composables/useFinUI'
import { useCarteiras } from '~/composables/useCarteiras'

const props = defineProps<{ payload: Partial<Income> | null }>()
const emit = defineEmits<{ (e: 'close'): void }>()
const store = useFinanceStore()
const toast = useToast()
const ui = useFinUI()
const { origensRenda } = useCarteiras()

const editando = computed(() => !!props.payload?.id)
const p = props.payload || {}
const f = reactive({
  descricao: p.descricao || '',
  valorCentavos: p.valorCentavos || 0,
  categoriaCarteira: p.categoriaCarteira || 'Salario',
  diaRecebimento: p.diaRecebimento || new Date().getDate(),
  recebido: p.recebido ?? false,
  mesReferencia: p.mesReferencia || store.currentMonth
})
const fixa = ref((p.tipo || 'Avulsa') === 'Fixa')

const salvando = ref(false)
async function salvar() {
  if (f.valorCentavos <= 0) return toast.error('Informe o valor.')
  salvando.value = true
  try {
    const dados = { ...f, tipo: fixa.value ? 'Fixa' : 'Avulsa' }
    if (editando.value) await store.updateIncome(props.payload!.id!, dados)
    else await store.createIncome(dados)
    toast.success(editando.value ? 'Receita atualizada' : 'Receita adicionada')
    emit('close')
  } catch (e: any) {
    toast.error(e.message || 'Não foi possível salvar')
  } finally {
    salvando.value = false
  }
}
async function excluir() {
  const ok = await ui.confirmar({ titulo: 'Excluir receita?', mensagem: `"${f.descricao}" será removida.`, confirmar: 'Excluir', perigo: true })
  if (!ok) return
  await store.deleteIncome(props.payload!.id!)
  toast.success('Receita excluída')
  emit('close')
}
</script>

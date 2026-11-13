<template>
  <FinUiModal :open="true" :titulo="editando ? 'Editar despesa' : 'Nova despesa'" @close="$emit('close')">
    <form id="form-despesa" class="space-y-4" @submit.prevent="salvar">
      <div>
        <label class="rotulo" for="d-desc">Descrição</label>
        <input id="d-desc" v-model="f.descricao" class="campo" required placeholder="Ex.: Conta de luz" />
      </div>
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="rotulo" for="d-valor">{{ f.quantidade > 1 ? 'Valor unitário' : 'Valor' }}</label>
          <FinUiCampoValor id="d-valor" v-model="f.valorUnitarioCentavos" required />
        </div>
        <div>
          <label class="rotulo" for="d-venc">Vencimento</label>
          <input id="d-venc" v-model="f.dataVencimento" type="date" class="campo" required />
        </div>
      </div>
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="rotulo" for="d-cat">Categoria</label>
          <select id="d-cat" v-model="f.categoria" class="campo">
            <option v-for="c in categorias" :key="c" :value="c">{{ formatCategoriaLabel(c) }}</option>
          </select>
        </div>
        <div>
          <label class="rotulo" for="d-cart">Pago com</label>
          <select id="d-cart" v-model="f.metodoCarteira" class="campo">
            <option v-for="c in carteiras" :key="c.valor" :value="c.valor">{{ c.nome }}</option>
          </select>
        </div>
      </div>
      <details class="text-sm" :open="f.quantidade > 1">
        <summary class="cursor-pointer text-slate-600 select-none">Mais de uma unidade</summary>
        <div class="mt-2 grid grid-cols-2 gap-3 items-end">
          <div>
            <label class="rotulo" for="d-qtd">Quantidade</label>
            <input id="d-qtd" v-model.number="f.quantidade" type="number" min="1" class="campo" />
          </div>
          <p class="text-sm text-slate-600 pb-2">Total: <FinUiValor :centavos="total" /></p>
        </div>
      </details>
      <div class="space-y-2 pt-1">
        <label class="flex items-center gap-2 text-sm text-slate-700">
          <input v-model="f.quitada" type="checkbox" class="rounded border-slate-300 text-brand focus:ring-brand/30" /> Já está paga
        </label>
        <label class="flex items-start gap-2 text-sm text-slate-700">
          <input v-model="f.recorrenteMensal" type="checkbox" class="mt-0.5 rounded border-slate-300 text-brand focus:ring-brand/30" />
          <span>Repete todo mês <span class="block text-xs text-slate-500">É copiada automaticamente para os próximos meses como conta a pagar.</span></span>
        </label>
      </div>
    </form>
    <template #footer>
      <button v-if="editando" type="button" class="btn-sec mr-auto text-rose-700" @click="excluir">Excluir</button>
      <button type="button" class="btn-sec" @click="$emit('close')">Cancelar</button>
      <button type="submit" form="form-despesa" class="btn" :disabled="salvando">{{ salvando ? 'Salvando…' : 'Salvar' }}</button>
    </template>
  </FinUiModal>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useFinanceStore, type Expense } from '~/stores/finance'
import { useToast } from '~/composables/useToast'
import { useFinUI } from '~/composables/useFinUI'
import { formatCategoriaLabel } from '~/utils/categoriaLabel'
import { useCarteiras } from '~/composables/useCarteiras'

const props = defineProps<{ payload: Partial<Expense> | null }>()
const emit = defineEmits<{ (e: 'close'): void }>()
const store = useFinanceStore()
const toast = useToast()
const ui = useFinUI()
const { carteiras } = useCarteiras()

const editando = computed(() => !!props.payload?.id)
const p = props.payload || {}
const f = reactive({
  descricao: p.descricao || '',
  categoria: p.categoria || 'Gastos Avulsos / Compras',
  quantidade: p.quantidade || 1,
  valorUnitarioCentavos: p.valorUnitarioCentavos || 0,
  metodoCarteira: p.metodoCarteira || 'Livre',
  dataVencimento: p.dataVencimento || `${store.currentMonth}-${String(new Date().getDate()).padStart(2, '0')}`,
  quitada: p.quitada ?? false,
  recorrenteMensal: p.recorrenteMensal ?? false
})
const total = computed(() => f.valorUnitarioCentavos * Math.max(1, f.quantidade || 1))
const categorias = computed(() => {
  const lista = store.categories.map(c => c.nome)
  if (f.categoria && !lista.includes(f.categoria)) lista.unshift(f.categoria)
  return lista
})

const salvando = ref(false)
async function salvar() {
  if (f.valorUnitarioCentavos <= 0) return toast.error('Informe o valor.')
  salvando.value = true
  try {
    const dados = { ...f, mesReferencia: f.dataVencimento.slice(0, 7) }
    if (editando.value) await store.updateExpense(props.payload!.id!, dados)
    else await store.createExpense(dados)
    toast.success(editando.value ? 'Despesa atualizada' : 'Despesa adicionada')
    emit('close')
  } catch (e: any) {
    toast.error(e.message || 'Não foi possível salvar')
  } finally {
    salvando.value = false
  }
}
async function excluir() {
  const ok = await ui.confirmar({ titulo: 'Excluir despesa?', mensagem: `"${f.descricao}" será removida.`, confirmar: 'Excluir', perigo: true })
  if (!ok) return
  await store.deleteExpense(props.payload!.id!)
  toast.success('Despesa excluída')
  emit('close')
}
</script>

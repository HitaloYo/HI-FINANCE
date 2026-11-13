<template>
  <FinUiModal :open="true" titulo="Compra parcelada ou dividida" subtitulo="Gera uma despesa por parcela. A parte dos outros vira valor a receber deles." @close="$emit('close')">
    <form id="form-compra" class="space-y-4" @submit.prevent="salvar">
      <div>
        <label class="rotulo" for="c-desc">Descrição</label>
        <input id="c-desc" v-model="f.descricao" class="campo" required placeholder="Ex.: Geladeira, jantar de aniversário" />
      </div>
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="rotulo" for="c-total">Valor total</label>
          <FinUiCampoValor id="c-total" v-model="f.total" required />
        </div>
        <div>
          <label class="rotulo" for="c-data">Data da compra</label>
          <input id="c-data" v-model="f.data" type="date" class="campo" required />
        </div>
      </div>
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="rotulo" for="c-orig">Pago com</label>
          <select id="c-orig" v-model="f.origem" class="campo">
            <option v-for="c in carteiras" :key="c.valor" :value="'carteira:' + c.valor">{{ c.nome }}</option>
            <option v-for="c in cartoes" :key="c.id" :value="'cartao:' + c.id">Cartão {{ c.nome }}</option>
          </select>
        </div>
        <div>
          <label class="rotulo" for="c-parc">Parcelas</label>
          <select id="c-parc" v-model.number="f.parcelas" class="campo">
            <option v-for="n in 12" :key="n" :value="n">{{ n === 1 ? 'À vista' : `${n}x de ${valorParcela(n)}` }}</option>
          </select>
        </div>
      </div>
      <div>
        <label class="rotulo" for="c-cat">Categoria</label>
        <select id="c-cat" v-model="f.categoria" class="campo">
          <option v-for="c in store.categories" :key="c.id" :value="c.nome">{{ c.nome }}</option>
        </select>
      </div>

      <fieldset class="border-t border-slate-200 pt-4">
        <legend class="text-sm font-medium text-slate-700 pr-2">Dividir com outras pessoas</legend>
        <div v-for="(p, i) in f.pessoas" :key="i" class="flex gap-2 mt-2">
          <input v-model="p.nome" class="campo flex-1" placeholder="Nome" required list="lista-devedores" />
          <div class="w-36"><FinUiCampoValor v-model="p.valor" /></div>
          <button type="button" class="btn-icone" aria-label="Remover pessoa" @click="f.pessoas.splice(i, 1)"><X class="w-4 h-4" /></button>
        </div>
        <datalist id="lista-devedores">
          <option v-for="d in receipts.debtors" :key="d.id" :value="d.pessoaAssociada" />
        </datalist>
        <div class="flex items-center gap-3 mt-2">
          <button type="button" class="btn-sec h-8" @click="f.pessoas.push({ nome: '', valor: 0 })"><Plus class="w-4 h-4" /> Pessoa</button>
          <button v-if="f.pessoas.length" type="button" class="text-sm text-brand hover:underline" @click="dividirIgual">Dividir igualmente</button>
        </div>
        <p v-if="f.pessoas.length" class="text-sm mt-3" :class="minhaParte < 0 ? 'text-rose-700' : 'text-slate-600'">
          Sua parte: <FinUiValor :centavos="minhaParte" />
          <span v-if="minhaParte < 0"> — a soma das partes passou do total.</span>
        </p>
      </fieldset>
    </form>
    <template #footer>
      <button type="button" class="btn-sec" @click="$emit('close')">Cancelar</button>
      <button type="submit" form="form-compra" class="btn" :disabled="salvando || minhaParte < 0">{{ salvando ? 'Salvando…' : 'Salvar compra' }}</button>
    </template>
  </FinUiModal>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Plus, X } from 'lucide-vue-next'
import { useFinanceStore, type CreditCard } from '~/stores/finance'
import { useReceiptStore } from '~/stores/receipts'
import { useToast } from '~/composables/useToast'
import { useCarteiras } from '~/composables/useCarteiras'
import { formatBRL } from '~/composables/useFormat'
import { hojeISO } from '~/utils/datas'

const emit = defineEmits<{ (e: 'close'): void }>()
defineProps<{ payload: any }>()
const store = useFinanceStore()
const receipts = useReceiptStore()
const toast = useToast()
const { carteiras } = useCarteiras()

const cartoes = ref<CreditCard[]>([])
onMounted(async () => {
  cartoes.value = await store.fetchCards().catch(() => [])
  if (!receipts.debtors.length) receipts.fetchDebtors()
})

const f = reactive({
  descricao: '',
  total: 0,
  data: hojeISO(),
  origem: 'carteira:Livre',
  parcelas: 1,
  categoria: 'Gastos Avulsos / Compras',
  pessoas: [] as { nome: string; valor: number }[]
})

const minhaParte = computed(() => f.total - f.pessoas.reduce((s, p) => s + (p.valor || 0), 0))
const valorParcela = (n: number) => formatBRL(Math.round(f.total / n))

function dividirIgual() {
  const n = f.pessoas.length + 1
  const parte = Math.floor(f.total / n)
  f.pessoas.forEach(p => { p.valor = parte })
}

const salvando = ref(false)
async function salvar() {
  if (f.total <= 0) return toast.error('Informe o valor total.')
  const [tipo, ref_] = f.origem.split(':')
  const splits = f.pessoas.filter(p => p.nome.trim() && p.valor > 0).map(p => ({ nome: p.nome.trim(), valorCentavos: p.valor }))
  if (splits.length && minhaParte.value > 0) splits.push({ nome: 'eu', valorCentavos: minhaParte.value })
  salvando.value = true
  try {
    await store.createSplitPurchase({
      descricao: f.descricao,
      dataTransacao: f.data,
      origemTipo: tipo === 'cartao' ? 'CARTAO' : 'CARTEIRA',
      carteiraNome: tipo === 'cartao' ? 'Livre' : ref_,
      creditCardId: tipo === 'cartao' ? Number(ref_) : null,
      totalInstallments: f.parcelas,
      itens: [{ descricao: f.descricao, quantidade: 1, valorTotalCentavos: f.total, categoria: f.categoria, splits }]
    })
    if (splits.length) await receipts.fetchDebtors()
    toast.success(f.parcelas > 1 ? `Compra lançada em ${f.parcelas} parcelas` : 'Compra lançada')
    emit('close')
  } catch (e: any) {
    toast.error(e.message || 'Não foi possível salvar')
  } finally {
    salvando.value = false
  }
}
</script>

<template>
  <div class="space-y-6 max-w-3xl">
    <FinUiPainel titulo="Vales do trabalho" subtitulo="Desative os que você não recebe para eles sumirem dos formulários e do resumo.">
      <div class="space-y-3">
        <label v-for="v in vales" :key="v.chave" class="flex items-center justify-between gap-4">
          <span>
            <span class="block text-sm font-medium text-slate-800">{{ v.nome }}</span>
            <span class="block text-xs text-slate-500">{{ v.desc }}</span>
          </span>
          <input
            type="checkbox"
            class="h-5 w-5 rounded border-slate-300 text-brand focus:ring-brand/30"
            :checked="fin.config[v.chave]"
            @change="alternarVale(v.chave, ($event.target as HTMLInputElement).checked)"
          />
        </label>
      </div>
    </FinUiPainel>

    <FinUiPainel titulo="Categorias de gasto" subtitulo="Usadas nas despesas, no gráfico do resumo e na importação de extratos." sem-padding>
      <ul class="divide-y divide-slate-100">
        <li v-for="c in fin.categories" :key="c.id" class="flex items-center gap-3 px-4 py-2">
          <template v-if="editando?.id === c.id">
            <SeletorCor v-model="editando.corHex" />
            <input v-model="editando.nome" class="campo h-8 flex-1" aria-label="Nome da categoria" @keydown.enter.prevent="salvarCategoria" @keydown.esc="editando = null" />
            <button type="button" class="btn h-8" @click="salvarCategoria">Salvar</button>
            <button type="button" class="btn-sec h-8" @click="editando = null">Cancelar</button>
          </template>
          <template v-else>
            <span class="w-3 h-3 rounded-sm shrink-0" :style="{ backgroundColor: c.corHex }" />
            <span class="flex-1 text-sm">{{ formatCategoriaLabel(c.nome) }}</span>
            <button type="button" class="btn-icone" :aria-label="`Editar ${c.nome}`" @click="editando = { ...c }"><Pencil class="w-4 h-4" /></button>
            <button type="button" class="btn-icone hover:text-rose-700" :aria-label="`Excluir ${c.nome}`" @click="excluirCategoria(c)"><Trash2 class="w-4 h-4" /></button>
          </template>
        </li>
      </ul>
      <form class="flex items-center gap-3 px-4 py-3 border-t border-slate-200" @submit.prevent="criarCategoria">
        <SeletorCor v-model="nova.corHex" />
        <input v-model="nova.nome" class="campo h-8 flex-1" placeholder="Nova categoria" aria-label="Nome da nova categoria" />
        <button type="submit" class="btn-sec h-8" :disabled="!nova.nome.trim()"><Plus class="w-4 h-4" /> Adicionar</button>
      </form>
    </FinUiPainel>

    <FinUiPainel titulo="Regras da importação" subtitulo="O que você pediu para repetir nas próximas importações de extrato." sem-padding>
      <ul v-if="regras.length" class="divide-y divide-slate-100">
        <li v-for="r in regras" :key="r.id" class="flex items-center gap-3 px-4 py-2.5">
          <div class="min-w-0 flex-1">
            <span class="block text-sm truncate">{{ nomeRegra(r.padrao) }}</span>
            <span class="block text-xs text-slate-500">{{ efeitoRegra(r) }}</span>
          </div>
          <button type="button" class="btn-icone hover:text-rose-700" aria-label="Apagar regra" @click="apagarRegra(r)"><Trash2 class="w-4 h-4" /></button>
        </li>
      </ul>
      <FinUiVazio v-else titulo="Nenhuma regra ainda" texto="Na revisão de um extrato, edite uma linha e marque “Fazer o mesmo nas próximas importações”." />
    </FinUiPainel>

    <FinUiPainel titulo="Privacidade e exportação">
      <div class="space-y-4">
        <label class="flex items-center justify-between gap-4">
          <span>
            <span class="block text-sm font-medium text-slate-800">Ocultar valores na tela</span>
            <span class="block text-xs text-slate-500">Útil para abrir o app em público. Também no ícone de olho no topo.</span>
          </span>
          <input type="checkbox" class="h-5 w-5 rounded border-slate-300 text-brand focus:ring-brand/30" :checked="fin.hideSensitiveValues" @change="fin.togglePrivacy()" />
        </label>
        <div class="flex items-center justify-between gap-4">
          <span>
            <span class="block text-sm font-medium text-slate-800">Relatório em PDF</span>
            <span class="block text-xs text-slate-500">Extrato de {{ nomeMes(fin.currentMonth).toLowerCase() }} com rendas, despesas e saldos.</span>
          </span>
          <a :href="fin.exportPdfUrl()" target="_blank" rel="noopener" class="btn-sec h-8"><Download class="w-4 h-4" /> Baixar</a>
        </div>
      </div>
    </FinUiPainel>

    <details class="bg-white border border-slate-200 rounded-lg">
      <summary class="cursor-pointer select-none px-4 py-3 text-sm font-semibold text-slate-900">Plano de contas (avançado)</summary>
      <div class="border-t border-slate-200">
        <p class="px-4 py-3 text-xs text-slate-500">
          Contas contábeis usadas nas compras parceladas e divididas (partidas dobradas). Somente leitura.
        </p>
        <div v-if="contas.length" class="overflow-x-auto">
          <table class="tabela w-full">
            <thead><tr><th>Código</th><th>Conta</th><th>Tipo</th><th class="text-right">Saldo</th></tr></thead>
            <tbody>
              <tr v-for="a in contas" :key="a.id">
                <td class="font-mono text-xs text-slate-500">{{ a.codigo }}</td>
                <td>{{ a.nome }}</td>
                <td class="text-slate-600">{{ tiposConta[a.tipo] || a.tipo }}</td>
                <td class="text-right"><FinUiValor :centavos="a.saldoCentavos" /></td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="px-4 pb-4 text-sm text-slate-500">Nenhuma conta contábil criada ainda.</p>
      </div>
    </details>
  </div>
</template>

<script setup lang="ts">
import { defineComponent, h, onMounted, reactive, ref } from 'vue'
import { Download, Pencil, Plus, Trash2 } from 'lucide-vue-next'
import { useFinanceStore, type ExpenseCategory, type FinanceConfig } from '~/stores/finance'
import { useStatementsStore, type StatementRule } from '~/stores/statements'
import { useFinUI } from '~/composables/useFinUI'
import { useToast } from '~/composables/useToast'
import { useCarteiras } from '~/composables/useCarteiras'
import { useApi } from '~/composables/useApi'
import { PALETA_AMPLA_CORES } from '~/composables/useColors'
import { formatCategoriaLabel } from '~/utils/categoriaLabel'
import { nomeMes } from '~/utils/datas'

definePageMeta({ layout: 'financas' })

const fin = useFinanceStore()
const st = useStatementsStore()
const ui = useFinUI()
const toast = useToast()
const { nomeCarteira } = useCarteiras()

// Seletor de cor compacto: um <select> nativo com amostra, acessível e sem popover.
const SeletorCor = defineComponent({
  props: { modelValue: { type: String, required: true } },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () => h('label', { class: 'relative w-8 h-8 shrink-0 rounded-md border border-slate-300 cursor-pointer', style: { backgroundColor: props.modelValue }, title: 'Cor' }, [
      h('select', {
        class: 'absolute inset-0 opacity-0 cursor-pointer',
        'aria-label': 'Cor',
        value: props.modelValue,
        onChange: (e: Event) => emit('update:modelValue', (e.target as HTMLSelectElement).value)
      }, PALETA_AMPLA_CORES.map(c => h('option', { value: c.hex }, `${c.nome} (${c.grupo})`)))
    ])
  }
})

type ChaveVale = 'ativaVA' | 'ativaVR' | 'ativaVT'
const vales: { chave: ChaveVale; nome: string; desc: string }[] = [
  { chave: 'ativaVA', nome: 'Vale-alimentação (VA)', desc: 'Saldo separado para mercado.' },
  { chave: 'ativaVR', nome: 'Vale-refeição (VR)', desc: 'Saldo separado para restaurantes.' },
  { chave: 'ativaVT', nome: 'Vale-transporte (VT)', desc: 'Saldo separado para transporte.' }
]
async function alternarVale(chave: ChaveVale, valor: boolean) {
  try {
    await fin.updateConfig({ ...fin.config, [chave]: valor } as FinanceConfig)
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao salvar')
  }
}

const nova = reactive({ nome: '', corHex: '#475569' })
const editando = ref<ExpenseCategory | null>(null)
async function criarCategoria() {
  const nome = nova.nome.trim()
  if (!nome) return
  try {
    await fin.createCategory({ nome, corHex: nova.corHex })
    nova.nome = ''
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao criar categoria')
  }
}
async function salvarCategoria() {
  const c = editando.value
  if (!c || !c.nome.trim()) return
  try {
    await fin.updateCategory(c.id, { nome: c.nome.trim(), corHex: c.corHex })
    editando.value = null
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao salvar categoria')
  }
}
async function excluirCategoria(c: ExpenseCategory) {
  const ok = await ui.confirmar({
    titulo: `Excluir “${formatCategoriaLabel(c.nome)}”?`,
    mensagem: 'As despesas que já usam esta categoria continuam com o nome antigo.',
    confirmar: 'Excluir',
    perigo: true
  })
  if (!ok) return
  try {
    await fin.deleteCategory(c.id)
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao excluir categoria')
  }
}

const regras = ref<StatementRule[]>([])
const naturezas: Record<string, string> = {
  pix_enviado: 'Pix para', pix_recebido: 'Pix de', transf_enviada: 'Transferência para', transf_recebida: 'Transferência de',
  compra_debito: 'Compra em', cartao: 'Cartão:', boleto: 'Boleto de', debito_conta: 'Débito de', fatura: 'Fatura', outros: ''
}
function nomeRegra(padrao: string) {
  const i = padrao.indexOf(':')
  const nat = i >= 0 ? padrao.slice(0, i) : ''
  const nome = (i >= 0 ? padrao.slice(i + 1) : padrao).replace(/\b\w/g, l => l.toUpperCase())
  return [naturezas[nat] ?? '', nome].filter(Boolean).join(' ')
}
function efeitoRegra(r: StatementRule) {
  if (r.acao === 'ignorar') return 'Ignorar'
  if (r.acao === 'renda') return `Lançar como receita · ${nomeCarteira(r.carteira)}`
  return `Lançar como despesa · ${formatCategoriaLabel(r.categoria)}`
}
async function apagarRegra(r: StatementRule) {
  try {
    await st.deleteRule(r.id)
    regras.value = regras.value.filter(x => x.id !== r.id)
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao apagar regra')
  }
}

interface ContaContabil { id: number; codigo: string; nome: string; tipo: string; saldoCentavos: number }
const contas = ref<ContaContabil[]>([])
const tiposConta: Record<string, string> = { ASSET: 'Ativo', LIABILITY: 'Passivo', EXPENSE: 'Despesa', REVENUE: 'Receita' }

onMounted(async () => {
  const [r, c] = await Promise.allSettled([st.fetchRules(), useApi().get<ContaContabil[]>('/api/accounts'), fin.fetchConfig(), fin.fetchCategories()])
  if (r.status === 'fulfilled') regras.value = r.value || []
  if (c.status === 'fulfilled') contas.value = c.value || []
})
</script>

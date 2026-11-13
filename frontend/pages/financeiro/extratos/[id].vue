<template>
  <div class="space-y-6">
    <NuxtLink to="/financeiro/extratos" class="inline-flex items-center gap-1 text-sm text-slate-600 hover:text-slate-900">
      <ArrowLeft class="w-4 h-4" /> Extratos
    </NuxtLink>

    <div v-if="carregando" class="text-sm text-slate-500">Carregando extrato…</div>
    <FinUiVazio v-else-if="!imp" titulo="Extrato não encontrado" />

    <template v-else>
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h2 class="text-lg font-semibold text-slate-900">{{ imp.banco || 'Extrato' }} · {{ nomeMes(imp.mesReferencia) }}</h2>
          <p class="text-sm text-slate-500">
            {{ imp.nomeArquivo }} · {{ periodo }}
            <span v-if="imp.qtdDuplicadas"> · {{ imp.qtdDuplicadas }} já importada{{ imp.qtdDuplicadas > 1 ? 's' : '' }} antes (puladas)</span>
            <span v-if="imp.qtdForaDoMes"> · {{ imp.qtdForaDoMes }} de outros meses (fora)</span>
          </p>
        </div>
        <div class="flex gap-2">
          <button type="button" class="btn-sec" @click="descartar">{{ aplicado ? 'Desfazer importação' : 'Descartar' }}</button>
          <button v-if="!aplicado" type="button" class="btn" :disabled="aplicando || !linhas.length" @click="aplicar">
            <Check class="w-4 h-4" /> {{ aplicando ? 'Aplicando…' : 'Aplicar' }}
          </button>
        </div>
      </div>

      <div class="grid grid-cols-2 lg:grid-cols-4 gap-px bg-slate-200 border border-slate-200 rounded-lg overflow-hidden">
        <div class="bg-white px-4 py-3">
          <p class="text-xs text-slate-500">Entradas</p>
          <FinUiValor :centavos="imp.totalEntradasCentavos" class="text-base font-semibold text-emerald-700" />
        </div>
        <div class="bg-white px-4 py-3">
          <p class="text-xs text-slate-500">Saídas</p>
          <FinUiValor :centavos="-imp.totalSaidasCentavos" class="text-base font-semibold text-rose-700" />
        </div>
        <div class="bg-white px-4 py-3">
          <p class="text-xs text-slate-500">Resultado do período</p>
          <FinUiValor :centavos="imp.totalEntradasCentavos - imp.totalSaidasCentavos" class="text-base font-semibold" />
        </div>
        <div class="bg-white px-4 py-3">
          <p class="text-xs text-slate-500">Saldo no fim do extrato</p>
          <FinUiValor v-if="imp.saldoFinalCentavos !== null" :centavos="imp.saldoFinalCentavos" class="text-base font-semibold" />
          <span v-else class="text-sm text-slate-400">não informado</span>
        </div>
      </div>

      <p v-if="aplicado" class="rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
        Extrato aplicado. As contas encontradas foram marcadas como pagas e os novos lançamentos estão em <NuxtLink to="/financeiro/lancamentos" class="underline">Lançamentos</NuxtLink>.
        Para corrigir algo, desfaça a importação e envie o arquivo de novo.
      </p>
      <p v-else class="text-sm text-slate-600">
        Confira o que será feito com cada movimentação. Mude a ação ou a categoria direto na tabela; clique na descrição para editar o nome, escolher outra conta ou salvar como regra.
      </p>

      <div class="flex flex-wrap gap-1.5">
        <button
          v-for="f in filtros"
          :key="f.id"
          type="button"
          class="h-8 px-3 rounded-md text-sm border transition-colors"
          :class="filtro === f.id ? 'bg-brand text-white border-brand' : 'bg-white text-slate-700 border-slate-300 hover:bg-slate-50'"
          @click="filtro = f.id"
        >
          {{ f.nome }} <span class="tabular-nums opacity-70">{{ f.qtd }}</span>
        </button>
      </div>

      <div class="bg-white border border-slate-200 rounded-lg overflow-x-auto">
        <table class="tabela w-full">
          <thead>
            <tr>
              <th class="w-16">Data</th>
              <th>Descrição</th>
              <th class="text-right">Valor</th>
              <th class="w-44">O que fazer</th>
              <th class="w-56">Categoria / vínculo</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="l in visiveis" :key="l.id" :class="l.acao === 'ignorar' ? 'text-slate-400' : ''">
              <td class="whitespace-nowrap tabular-nums text-slate-600">{{ diaMes(l.data) }}</td>
              <td class="min-w-[14rem]">
                <button type="button" class="text-left w-full group" :disabled="aplicado" @click="editar(l)">
                  <span class="block group-enabled:group-hover:underline" :class="l.acao === 'ignorar' ? 'line-through' : ''">{{ l.descricao }}</span>
                  <span class="block text-xs text-slate-500 truncate max-w-[22rem]" :title="l.descricaoOriginal">
                    {{ l.motivo || l.descricaoOriginal }}
                  </span>
                </button>
              </td>
              <td class="text-right"><FinUiValor :centavos="l.valorCentavos" sinal /></td>
              <td>
                <span v-if="aplicado" class="etiqueta" :class="corStatus(l)">{{ textoStatus(l) }}</span>
                <select v-else class="campo h-8 text-sm" :value="l.acao" :aria-label="`Ação para ${l.descricao}`" @change="mudarAcao(l, ($event.target as HTMLSelectElement).value as AcaoLinha)">
                  <option v-for="a in acoesPara(l)" :key="a.valor" :value="a.valor">{{ a.nome }}</option>
                </select>
              </td>
              <td>
                <template v-if="l.acao === 'despesa'">
                  <span v-if="aplicado" class="text-sm">{{ formatCategoriaLabel(l.categoria) }}</span>
                  <select v-else class="campo h-8 text-sm" :value="l.categoria" aria-label="Categoria" @change="salvar(l, { categoria: ($event.target as HTMLSelectElement).value })">
                    <option v-for="c in categoriasPara(l)" :key="c" :value="c">{{ formatCategoriaLabel(c) }}</option>
                  </select>
                </template>
                <template v-else-if="l.acao === 'renda'">
                  <span v-if="aplicado" class="text-sm">{{ nomeCarteira(l.carteiraRenda) }}</span>
                  <select v-else class="campo h-8 text-sm" :value="l.carteiraRenda" aria-label="Tipo de entrada" @change="salvar(l, { carteiraRenda: ($event.target as HTMLSelectElement).value })">
                    <option v-for="o in origensRenda" :key="o.valor" :value="o.valor">{{ o.nome }}</option>
                  </select>
                </template>
                <template v-else-if="l.acao === 'vincular'">
                  <button type="button" class="text-left text-sm w-full" :disabled="aplicado" @click="editar(l)">
                    <span class="block truncate max-w-[14rem]" :class="aplicado ? '' : 'text-brand hover:underline'">{{ nomeVinculo(l) }}</span>
                  </button>
                </template>
                <span v-else class="text-xs text-slate-400">—</span>
              </td>
            </tr>
            <tr v-if="!visiveis.length">
              <td colspan="5" class="text-center text-slate-500 py-8">Nada neste filtro.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Edição detalhada de uma linha -->
    <FinUiModal :open="!!edicao" titulo="Editar movimentação" :subtitulo="edicao ? `${dataBR(edicao.linha.data)} · ${edicao.linha.descricaoOriginal}` : ''" @close="edicao = null">
      <form v-if="edicao" id="form-linha" class="space-y-4" @submit.prevent="salvarEdicao">
        <div>
          <label class="rotulo" for="l-desc">Descrição</label>
          <input id="l-desc" v-model="edicao.descricao" class="campo" required maxlength="255" />
        </div>
        <div>
          <label class="rotulo" for="l-acao">O que fazer</label>
          <select id="l-acao" v-model="edicao.acao" class="campo">
            <option v-for="a in acoesPara(edicao.linha)" :key="a.valor" :value="a.valor">{{ a.nome }}</option>
          </select>
        </div>

        <div v-if="edicao.acao === 'despesa'">
          <label class="rotulo" for="l-cat">Categoria</label>
          <select id="l-cat" v-model="edicao.categoria" class="campo">
            <option v-for="c in categoriasPara(edicao.linha)" :key="c" :value="c">{{ formatCategoriaLabel(c) }}</option>
          </select>
        </div>
        <div v-else-if="edicao.acao === 'renda'">
          <label class="rotulo" for="l-cart">Tipo de entrada</label>
          <select id="l-cart" v-model="edicao.carteiraRenda" class="campo">
            <option v-for="o in origensRenda" :key="o.valor" :value="o.valor">{{ o.nome }}</option>
          </select>
        </div>
        <div v-else-if="edicao.acao === 'vincular'">
          <label class="rotulo" for="l-vinc">{{ edicao.linha.valorCentavos < 0 ? 'Conta que foi paga' : 'Receita que foi recebida' }}</label>
          <select id="l-vinc" v-model="edicao.vinculo" class="campo" required>
            <option value="" disabled>Escolha…</option>
            <option v-for="o in opcoesVinculo(edicao.linha)" :key="o.id" :value="o.id">{{ o.nome }}</option>
          </select>
          <p class="ajuda">Mostrando {{ edicao.linha.valorCentavos < 0 ? 'contas' : 'receitas' }} de {{ nomeMes(imp?.mesReferencia || '').toLowerCase() }}. Valores iguais aparecem primeiro.</p>
        </div>

        <label v-if="edicao.acao !== 'vincular' && edicao.linha.contraparte" class="flex items-start gap-2 text-sm text-slate-700">
          <input v-model="edicao.lembrar" type="checkbox" class="mt-0.5 rounded border-slate-300 text-brand focus:ring-brand/30" />
          <span>Fazer o mesmo nas próximas importações
            <span class="block text-xs text-slate-500">Para movimentações de “{{ edicao.linha.contraparte }}”. Dá para apagar a regra em Ajustes.</span>
          </span>
        </label>
      </form>
      <template #footer>
        <button type="button" class="btn-sec" @click="edicao = null">Cancelar</button>
        <button type="submit" form="form-linha" class="btn" :disabled="salvando">Salvar</button>
      </template>
    </FinUiModal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ArrowLeft, Check } from 'lucide-vue-next'
import { useStatementsStore, type AcaoLinha, type StatementImport, type StatementLine } from '~/stores/statements'
import { useFinanceStore } from '~/stores/finance'
import { useFinUI } from '~/composables/useFinUI'
import { useCarteiras } from '~/composables/useCarteiras'
import { useToast } from '~/composables/useToast'
import { formatBRL } from '~/composables/useFormat'
import { formatCategoriaLabel } from '~/utils/categoriaLabel'
import { dataBR, diaMes, nomeMes } from '~/utils/datas'

definePageMeta({ layout: 'financas' })

const route = useRoute()
const st = useStatementsStore()
const fin = useFinanceStore()
const ui = useFinUI()
const toast = useToast()
const { origensRenda, nomeCarteira } = useCarteiras()

const imp = ref<StatementImport | null>(null)
const carregando = ref(true)
const aplicando = ref(false)
const salvando = ref(false)
const filtro = ref<'todas' | AcaoLinha>('todas')

const linhas = computed(() => imp.value?.transacoes || [])
const aplicado = computed(() => imp.value?.status === 'aplicado')
const periodo = computed(() => imp.value?.periodoInicio ? `${dataBR(imp.value.periodoInicio)} a ${dataBR(imp.value.periodoFim)}` : '')

const filtros = computed(() => {
  const qtd = (a: AcaoLinha) => linhas.value.filter(l => l.acao === a).length
  return [
    { id: 'todas' as const, nome: 'Todas', qtd: linhas.value.length },
    { id: 'vincular' as const, nome: 'Contas encontradas', qtd: qtd('vincular') },
    { id: 'despesa' as const, nome: 'Novas despesas', qtd: qtd('despesa') },
    { id: 'renda' as const, nome: 'Novas receitas', qtd: qtd('renda') },
    { id: 'ignorar' as const, nome: 'Ignoradas', qtd: qtd('ignorar') }
  ].filter(f => f.id === 'todas' || f.qtd > 0)
})
const visiveis = computed(() => filtro.value === 'todas' ? linhas.value : linhas.value.filter(l => l.acao === filtro.value))

function acoesPara(l: StatementLine) {
  const saida = l.valorCentavos < 0
  return [
    { valor: 'vincular', nome: saida ? 'Marcar conta como paga' : 'Marcar receita como recebida' },
    saida ? { valor: 'despesa', nome: 'Lançar despesa' } : { valor: 'renda', nome: 'Lançar receita' },
    { valor: 'ignorar', nome: 'Ignorar' }
  ]
}
function categoriasPara(l: StatementLine) {
  const nomes = fin.categories.map(c => c.nome)
  if (l.categoria && !nomes.includes(l.categoria)) nomes.unshift(l.categoria)
  return nomes
}

// Contas e receitas do mês do extrato (o mês selecionado é ajustado ao abrir a página).
const despesasMes = computed(() => fin.summary?.despesas || [])
const rendasMes = computed(() => fin.summary?.rendas || [])
function opcoesVinculo(l: StatementLine) {
  const alvo = Math.abs(l.valorCentavos)
  const lista = l.valorCentavos < 0
    ? despesasMes.value.map(e => ({ id: e.id, valor: e.valorTotalCentavos, nome: `${e.descricao} · ${formatBRL(e.valorTotalCentavos)} · vence ${diaMes(e.dataVencimento)}${e.quitada ? ' (já paga)' : ''}` }))
    : rendasMes.value.map(r => ({ id: r.id, valor: r.previsto, nome: `${r.descricao} · ${formatBRL(r.previsto)} · dia ${r.diaRecebimento}${r.recebidoBool ? ' (já recebida)' : ''}` }))
  return lista.sort((a, b) => Number(b.valor === alvo) - Number(a.valor === alvo))
}
function nomeVinculo(l: StatementLine) {
  if (l.expenseId) return despesasMes.value.find(e => e.id === l.expenseId)?.descricao || `Conta #${l.expenseId}`
  if (l.incomeId) return rendasMes.value.find(r => r.id === l.incomeId)?.descricao || `Receita #${l.incomeId}`
  return 'Escolher…'
}

function textoStatus(l: StatementLine) {
  if (l.status === 'ignorada') return 'Ignorada'
  if (l.acao === 'vincular') return l.valorCentavos < 0 ? 'Conta paga' : 'Receita recebida'
  return l.acao === 'despesa' ? 'Despesa lançada' : 'Receita lançada'
}
function corStatus(l: StatementLine) {
  return l.status === 'ignorada' ? 'bg-slate-100 text-slate-500' : 'bg-emerald-50 text-emerald-700'
}

function trocar(nova: StatementLine) {
  if (!imp.value?.transacoes) return
  const i = imp.value.transacoes.findIndex(x => x.id === nova.id)
  if (i >= 0) imp.value.transacoes[i] = nova
}
async function salvar(l: StatementLine, dados: Parameters<typeof st.updateLine>[1]) {
  try {
    trocar(await st.updateLine(l.id, dados))
    return true
  } catch (e: any) {
    toast.error(e?.message || 'Não foi possível salvar')
    // força o select a voltar ao valor anterior
    trocar({ ...l })
    return false
  }
}
async function mudarAcao(l: StatementLine, acao: AcaoLinha) {
  if (acao === 'vincular') {
    editar(l, 'vincular')
    trocar({ ...l })
    return
  }
  const dados: Parameters<typeof st.updateLine>[1] = { acao }
  if (acao === 'renda' && !l.carteiraRenda) dados.carteiraRenda = 'Extra'
  await salvar(l, dados)
}

const edicao = ref<null | {
  linha: StatementLine
  descricao: string
  acao: AcaoLinha
  categoria: string
  carteiraRenda: string
  vinculo: number | ''
  lembrar: boolean
}>(null)

function editar(l: StatementLine, acao?: AcaoLinha) {
  if (aplicado.value) return
  edicao.value = {
    linha: l,
    descricao: l.descricao,
    acao: acao || l.acao,
    categoria: l.categoria || 'Gastos Avulsos / Compras',
    carteiraRenda: l.carteiraRenda || 'Extra',
    vinculo: l.expenseId || l.incomeId || '',
    lembrar: false
  }
}
async function salvarEdicao() {
  const e = edicao.value
  if (!e) return
  const dados: Parameters<typeof st.updateLine>[1] = { descricao: e.descricao, acao: e.acao }
  if (e.acao === 'despesa') dados.categoria = e.categoria
  if (e.acao === 'renda') dados.carteiraRenda = e.carteiraRenda
  if (e.acao === 'vincular') {
    if (!e.vinculo) return toast.error('Escolha a conta ou receita')
    if (e.linha.valorCentavos < 0) dados.expenseId = Number(e.vinculo)
    else dados.incomeId = Number(e.vinculo)
  } else {
    dados.lembrar = e.lembrar
  }
  salvando.value = true
  const ok = await salvar(e.linha, dados)
  salvando.value = false
  if (ok) {
    edicao.value = null
    if (dados.lembrar) toast.success('Regra salva para as próximas importações')
  }
}

async function aplicar() {
  if (!imp.value) return
  const semVinculo = linhas.value.filter(l => l.acao === 'vincular' && !l.expenseId && !l.incomeId)
  if (semVinculo.length) return toast.error('Escolha a conta de todas as linhas marcadas como “conta paga”')
  const n = linhas.value.filter(l => l.acao !== 'ignorar').length
  const ok = await ui.confirmar({
    titulo: 'Aplicar extrato?',
    mensagem: `${n} movimentaç${n === 1 ? 'ão será lançada' : 'ões serão lançadas'} em ${nomeMes(imp.value.mesReferencia).toLowerCase()}. Você pode desfazer depois.`,
    confirmar: 'Aplicar'
  })
  if (!ok) return
  aplicando.value = true
  try {
    await st.apply(imp.value.id)
    await carregar()
    await fin.fetchSummaryOnly()
    toast.success('Extrato aplicado')
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao aplicar')
  } finally {
    aplicando.value = false
  }
}

async function descartar() {
  if (!imp.value) return
  const ok = await ui.confirmar({
    titulo: aplicado.value ? 'Desfazer esta importação?' : 'Descartar este extrato?',
    mensagem: aplicado.value
      ? 'Os lançamentos criados por ele serão apagados e as contas marcadas como pagas voltam a ficar pendentes.'
      : 'As sugestões serão descartadas. O arquivo poderá ser importado de novo.',
    confirmar: aplicado.value ? 'Desfazer' : 'Descartar',
    perigo: true
  })
  if (!ok) return
  try {
    await st.remove(imp.value.id)
    await fin.fetchSummaryOnly()
    toast.success(aplicado.value ? 'Importação desfeita' : 'Extrato descartado')
    await navigateTo('/financeiro/extratos')
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao desfazer')
  }
}

async function carregar() {
  imp.value = await st.get(Number(route.params.id))
}

onMounted(async () => {
  try {
    await carregar()
    // Mostra o mês do extrato para que os vínculos e o resumo batam com ele.
    if (imp.value && imp.value.mesReferencia !== fin.currentMonth) await fin.setMonth(imp.value.mesReferencia)
    else if (!fin.summary) await fin.syncAndFetch()
    if (!fin.categories.length) await fin.fetchCategories()
  } catch {
    imp.value = null
  } finally {
    carregando.value = false
  }
})
</script>

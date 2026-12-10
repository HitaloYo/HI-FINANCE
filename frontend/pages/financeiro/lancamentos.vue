<template>
  <div class="space-y-4">
    <!-- Filtros -->
    <div class="flex flex-col sm:flex-row gap-2 sm:items-center">
      <input v-model="busca" type="search" class="campo sm:max-w-xs" placeholder="Buscar descrição" aria-label="Buscar" />
      <select v-model="tipo" class="campo sm:w-40" aria-label="Tipo">
        <option value="">Entradas e saídas</option>
        <option value="saida">Só saídas</option>
        <option value="entrada">Só entradas</option>
      </select>
      <select v-model="status" class="campo sm:w-40" aria-label="Situação">
        <option value="">Qualquer situação</option>
        <option value="pendente">Pendentes</option>
        <option value="ok">Pagas / recebidas</option>
      </select>
      <select v-model="categoria" class="campo sm:w-52" aria-label="Categoria">
        <option value="">Todas as categorias</option>
        <option v-for="c in categoriasUsadas" :key="c" :value="c">{{ formatCategoriaLabel(c) }}</option>
      </select>
      <a :href="store.exportPdfUrl()" target="_blank" rel="noopener" class="btn-sec sm:ml-auto"><Download class="w-4 h-4" /> PDF do mês</a>
    </div>

    <div class="flex flex-wrap items-baseline gap-x-6 gap-y-1 text-sm text-slate-600">
      <span>
        Entradas (conta):
        <template v-if="totais.entradasContaRecebidas === 0 && totais.entradasContaPendentes > 0">
          <FinUiValor :centavos="totais.entradasContaPendentes" sinal tipo="entrada" />
          <span class="text-xs text-slate-500 ml-1">(a receber)</span>
        </template>
        <template v-else>
          <FinUiValor :centavos="totais.entradasContaRecebidas" sinal tipo="entrada" />
          <span v-if="totais.entradasContaPendentes > 0" class="text-xs text-slate-500 ml-1">
            (+ <FinUiValor :centavos="totais.entradasContaPendentes" /> a receber)
          </span>
        </template>
      </span>
      <span v-if="totais.entradasVales > 0">Vales: <FinUiValor :centavos="totais.entradasVales" sinal tipo="entrada" /></span>
      <span>Saídas (conta): <FinUiValor :centavos="totais.saidasConta" sinal tipo="saida" /></span>
      <span v-if="totais.saidasVales > 0">Saídas (vales): <FinUiValor :centavos="totais.saidasVales" sinal tipo="saida" /></span>
      <span>{{ linhas.length }} lançamento{{ linhas.length === 1 ? '' : 's' }}</span>
    </div>

    <div class="bg-white border border-slate-200 rounded-lg overflow-x-auto">
      <table v-if="linhas.length" class="tabela w-full min-w-[640px]">
        <thead>
          <tr>
            <th class="w-10"><span class="sr-only">Situação</span></th>
            <th class="w-20">Data</th>
            <th>Descrição</th>
            <th>Categoria</th>
            <th>Carteira</th>
            <th class="text-right">Valor</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="l in linhas" :key="l.chave" class="hover:bg-slate-50 cursor-pointer" @click="editar(l)">
            <td @click.stop>
              <input
                type="checkbox" :checked="l.ok"
                class="rounded border-slate-300 focus:ring-brand/30" :class="l.tipo === 'entrada' ? 'text-emerald-600' : 'text-brand'"
                :aria-label="l.tipo === 'entrada' ? 'Recebida' : 'Paga'" :title="l.tipo === 'entrada' ? 'Recebida' : 'Paga'"
                @change="alternar(l)"
              />
            </td>
            <td class="tabular-nums text-slate-600">{{ diaMes(l.data) }}</td>
            <td>
              <span :class="l.ok ? '' : 'text-slate-600'">{{ l.descricao }}</span>
              <span v-if="l.recorrente" class="etiqueta bg-slate-100 text-slate-600 ml-1.5">mensal</span>
              <span v-if="l.parcela" class="etiqueta bg-slate-100 text-slate-600 ml-1.5">{{ l.parcela }}</span>
              <span v-if="!l.ok" class="etiqueta ml-1.5" :class="l.tipo === 'entrada' ? 'bg-sky-50 text-sky-800' : diasAte(l.data) < 0 ? 'bg-rose-50 text-rose-800' : 'bg-amber-50 text-amber-800'">
                {{ l.tipo === 'entrada' ? 'a receber' : diasAte(l.data) < 0 ? 'vencida' : 'a pagar' }}
              </span>
            </td>
            <td class="text-slate-600">{{ l.categoria ? formatCategoriaLabel(l.categoria) : '—' }}</td>
            <td class="text-slate-600">{{ nomeCarteira(l.carteira) }}</td>
            <td class="text-right font-medium"><FinUiValor :centavos="l.valor" sinal :tipo="l.tipo" /></td>
          </tr>
        </tbody>
      </table>
      <FinUiVazio v-else titulo="Nenhum lançamento encontrado" :texto="filtrando ? 'Tente outros filtros.' : 'Adicione uma despesa, uma receita ou importe o extrato do banco.'">
        <template v-if="!filtrando">
          <button type="button" class="btn-sec" @click="ui.abrir('despesa')">Nova despesa</button>
          <NuxtLink to="/financeiro/extratos" class="btn">Importar extratos e faturas</NuxtLink>
        </template>
      </FinUiVazio>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Download } from 'lucide-vue-next'
import { useFinanceStore, type Income } from '~/stores/finance'
import { useFinUI } from '~/composables/useFinUI'
import { useCarteiras } from '~/composables/useCarteiras'
import { formatCategoriaLabel } from '~/utils/categoriaLabel'
import { diaMes, diasAte } from '~/utils/datas'
import { calcularTotaisLancamentos } from '~/utils/totaisLancamentos'

definePageMeta({ layout: 'financas' })

const store = useFinanceStore()
const ui = useFinUI()
const { nomeCarteira } = useCarteiras()

const busca = ref('')
const tipo = ref('')
const status = ref('')
const categoria = ref('')
const filtrando = computed(() => !!(busca.value || tipo.value || status.value || categoria.value))

// Rendas completas (o resumo não traz todos os campos necessários para editar)
const rendas = ref<Income[]>([])
async function carregarRendas() {
  rendas.value = await store.fetchIncomes().catch(() => [])
}
onMounted(carregarRendas)
watch(() => store.summary, carregarRendas)

interface Linha { chave: string; id: number; tipo: 'entrada' | 'saida'; data: string; descricao: string; categoria: string; carteira: string; valor: number; ok: boolean; recorrente: boolean; parcela: string; original: any }

const todas = computed<Linha[]>(() => {
  const l: Linha[] = []
  for (const d of store.summary?.despesas || []) {
    l.push({
      chave: 'd' + d.id, id: d.id, tipo: 'saida', data: d.dataVencimento, descricao: d.descricao, categoria: d.categoria,
      carteira: d.metodoCarteira, valor: d.valorTotalCentavos, ok: d.quitada, recorrente: d.recorrenteMensal,
      parcela: (d.totalInstallments || 1) > 1 ? `${d.currentInstallment}/${d.totalInstallments}` : '', original: d
    })
  }
  for (const r of rendas.value) {
    l.push({
      chave: 'r' + r.id, id: r.id, tipo: 'entrada', data: `${r.mesReferencia}-${String(r.diaRecebimento).padStart(2, '0')}`, descricao: r.descricao,
      categoria: '', carteira: r.categoriaCarteira, valor: r.valorCentavos, ok: r.recebido, recorrente: r.tipo === 'Fixa', parcela: '', original: r
    })
  }
  return l.sort((a, b) => b.data.localeCompare(a.data) || a.descricao.localeCompare(b.descricao))
})

const categoriasUsadas = computed(() => [...new Set((store.summary?.despesas || []).map(d => d.categoria))].sort())

const linhas = computed(() => {
  const q = busca.value.trim().toLowerCase()
  return todas.value.filter(l =>
    (!q || l.descricao.toLowerCase().includes(q)) &&
    (!tipo.value || l.tipo === tipo.value) &&
    (!status.value || (status.value === 'ok') === l.ok) &&
    (!categoria.value || l.categoria === categoria.value)
  )
})
const totais = computed(() => calcularTotaisLancamentos(linhas.value))

function editar(l: Linha) {
  ui.abrir(l.tipo === 'entrada' ? 'receita' : 'despesa', l.original)
}
async function alternar(l: Linha) {
  if (l.tipo === 'entrada') await store.toggleIncome(l.id)
  else await store.toggleExpense(l.id)
}
</script>

<template>
  <div class="space-y-6">
    <FinUiPainel titulo="Importar extratos e faturas" subtitulo="Envie quantos arquivos quiser: extratos da conta e faturas do cartão, em OFX ou CSV. Cada um vai para o mês dele.">
      <div
        class="rounded-lg border-2 border-dashed px-4 py-8 text-center transition-colors"
        :class="arrastando ? 'border-brand bg-brand-soft' : 'border-slate-300'"
        @dragover.prevent="arrastando = true"
        @dragleave.prevent="arrastando = false"
        @drop.prevent="soltar"
      >
        <FileUp class="w-6 h-6 mx-auto text-slate-400" />
        <p class="mt-2 text-sm text-slate-700">
          Arraste os arquivos aqui ou
          <button type="button" class="font-medium text-brand underline underline-offset-2" @click="seletor?.click()">escolha no computador</button>
        </p>
        <p class="mt-1 text-xs text-slate-500">.ofx ou .csv · até 5 MB cada · até 60 por vez</p>
        <input ref="seletor" type="file" accept=".ofx,.csv,.txt" multiple class="hidden" @change="escolher" />
      </div>

      <template v-if="fila.length">
        <ul class="mt-4 divide-y divide-slate-100 border border-slate-200 rounded-md max-h-72 overflow-y-auto">
          <li v-for="(a, i) in fila" :key="a.name + a.size" class="flex items-center gap-3 px-3 py-2 text-sm">
            <span class="etiqueta shrink-0" :class="tipoProvavel(a.name).classe">{{ tipoProvavel(a.name).nome }}</span>
            <span class="flex-1 min-w-0 truncate">{{ a.name }}</span>
            <span class="text-xs text-slate-500 shrink-0">{{ tamanho(a.size) }}</span>
            <button type="button" class="btn-icone shrink-0" :aria-label="`Remover ${a.name}`" :disabled="enviando" @click="fila.splice(i, 1)"><X class="w-4 h-4" /></button>
          </li>
        </ul>

        <div class="mt-4 flex flex-wrap items-center justify-between gap-3">
          <label class="flex items-start gap-2 text-sm text-slate-700">
            <input v-model="aplicar" type="checkbox" class="mt-0.5 rounded border-slate-300 text-brand focus:ring-brand/30" />
            <span>Lançar os extratos direto, sem revisar
              <span class="block text-xs text-slate-500">Dá para conferir e desfazer cada extrato depois. Faturas sempre entram direto.</span>
            </span>
          </label>
          <div class="flex gap-2">
            <button type="button" class="btn-sec" :disabled="enviando" @click="fila = []">Limpar</button>
            <button type="button" class="btn" :disabled="enviando" @click="importar">
              {{ enviando ? 'Importando…' : `Importar ${fila.length} arquivo${fila.length > 1 ? 's' : ''}` }}
            </button>
          </div>
        </div>
      </template>

      <details class="mt-4 text-sm text-slate-600">
        <summary class="cursor-pointer select-none text-slate-700">Como funciona</summary>
        <ul class="mt-2 ml-5 list-disc space-y-1">
          <li><strong>Extrato</strong> (no Nubank: Extrato → Exportar, arquivo <code>NU_…</code>): cada movimentação marca uma conta como paga ou vira despesa/receita. O mês é o das movimentações.</li>
          <li><strong>Fatura</strong> (no Nubank: Cartão → Faturas → Exportar, arquivo <code>Nubank_AAAA-MM-DD</code>): vira a conta a pagar do mês do vencimento, com as compras separadas por categoria. Faturas já vencidas entram como pagas; a atual fica em aberto.</li>
          <li>Se você reenviar a fatura em aberto mais tarde, ela é atualizada. Movimentações de extrato já importadas são puladas.</li>
          <li>Com a fatura importada, o pagamento dela no extrato não conta como gasto de novo: as compras já estão na fatura.</li>
        </ul>
      </details>
    </FinUiPainel>

    <FinUiPainel v-if="resultado.length" titulo="Resultado da importação" :subtitulo="resumoResultado" sem-padding>
      <template #acoes>
        <button type="button" class="btn-icone" aria-label="Fechar resultado" @click="resultado = []"><X class="w-4 h-4" /></button>
      </template>
      <div class="overflow-x-auto">
        <table class="tabela w-full">
          <thead><tr><th>Mês</th><th>Tipo</th><th>Arquivo</th><th>Resultado</th><th /></tr></thead>
          <tbody>
            <tr v-for="r in resultado" :key="r.arquivo">
              <td class="whitespace-nowrap">{{ r.mes ? nomeMes(r.mes) : '—' }}</td>
              <td>{{ r.tipo === 'fatura' ? 'Fatura' : r.tipo === 'extrato' ? 'Extrato' : '—' }}</td>
              <td class="max-w-[14rem] truncate text-slate-600" :title="r.arquivo">{{ r.arquivo }}</td>
              <td>
                <span class="etiqueta" :class="corResultado(r.status)">{{ textoResultado(r) }}</span>
                <span v-if="r.mensagem" class="block text-xs text-slate-500 mt-0.5">{{ r.mensagem }}</span>
              </td>
              <td class="text-right whitespace-nowrap">
                <NuxtLink v-if="r.importId" :to="`/financeiro/extratos/${r.importId}`" class="text-sm text-brand hover:underline">{{ r.status === 'revisao' ? 'Revisar' : 'Ver' }}</NuxtLink>
                <button v-else-if="r.invoiceId" type="button" class="text-sm text-brand hover:underline" @click="verFatura(r.mes)">Ver fatura</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </FinUiPainel>

    <FinUiPainel titulo="Meses" subtitulo="O que já foi importado em cada mês." sem-padding>
      <template #acoes>
        <button type="button" class="btn-icone" aria-label="Ano anterior" @click="ano--"><ChevronLeft class="w-4 h-4" /></button>
        <span class="text-sm font-medium tabular-nums w-12 text-center">{{ ano }}</span>
        <button type="button" class="btn-icone" aria-label="Próximo ano" @click="ano++"><ChevronRight class="w-4 h-4" /></button>
      </template>
      <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-px bg-slate-200">
        <div v-for="m in mesesDoAno" :key="m.ym" class="bg-white px-3 py-2.5">
          <p class="text-sm font-medium capitalize">{{ m.nome }}</p>
          <p class="mt-1 flex items-center gap-1.5 text-xs">
            <span class="w-1.5 h-1.5 rounded-full shrink-0" :class="m.extrato.ponto" />
            <NuxtLink v-if="m.extrato.link" :to="m.extrato.link" class="hover:underline" :class="m.extrato.classe">{{ m.extrato.texto }}</NuxtLink>
            <span v-else :class="m.extrato.classe">{{ m.extrato.texto }}</span>
          </p>
          <p class="mt-0.5 flex items-center gap-1.5 text-xs">
            <span class="w-1.5 h-1.5 rounded-full shrink-0" :class="m.fatura.ponto" />
            <button v-if="m.fatura.tem" type="button" class="hover:underline" :class="m.fatura.classe" @click="verFatura(m.ym)">{{ m.fatura.texto }}</button>
            <span v-else :class="m.fatura.classe">{{ m.fatura.texto }}</span>
          </p>
        </div>
      </div>
    </FinUiPainel>

    <FinUiPainel titulo="Extratos importados" sem-padding>
      <div v-if="st.loading && !st.imports.length" class="p-4 text-sm text-slate-500">Carregando…</div>
      <div v-else-if="st.imports.length" class="overflow-x-auto">
        <table class="tabela w-full">
          <thead>
            <tr>
              <th>Mês</th>
              <th>Banco / arquivo</th>
              <th>Período</th>
              <th class="text-right">Entradas</th>
              <th class="text-right">Saídas</th>
              <th>Situação</th>
              <th />
            </tr>
          </thead>
          <tbody>
            <tr v-for="i in st.imports" :key="i.id" class="cursor-pointer hover:bg-slate-50" @click="navigateTo(`/financeiro/extratos/${i.id}`)">
              <td class="whitespace-nowrap font-medium">{{ nomeMes(i.mesReferencia) }}</td>
              <td class="min-w-0">
                <span class="block">{{ i.banco || 'Banco não identificado' }}</span>
                <span class="block text-xs text-slate-500 truncate max-w-[16rem]">{{ i.nomeArquivo }} · {{ i.formato.toUpperCase() }}</span>
              </td>
              <td class="whitespace-nowrap text-slate-600">{{ periodo(i) }}</td>
              <td class="text-right"><FinUiValor :centavos="i.totalEntradasCentavos" tipo="entrada" sinal /></td>
              <td class="text-right"><FinUiValor :centavos="i.totalSaidasCentavos" tipo="saida" sinal /></td>
              <td>
                <span class="etiqueta" :class="i.status === 'aplicado' ? 'bg-emerald-50 text-emerald-700' : 'bg-amber-50 text-amber-700'">
                  {{ i.status === 'aplicado' ? 'Aplicado' : 'Aguardando revisão' }}
                </span>
              </td>
              <td class="text-right whitespace-nowrap" @click.stop>
                <button type="button" class="btn-icone" :title="i.status === 'aplicado' ? 'Desfazer importação' : 'Descartar'" @click="desfazer(i)">
                  <Undo2 v-if="i.status === 'aplicado'" class="w-4 h-4" />
                  <Trash2 v-else class="w-4 h-4" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <FinUiVazio v-else titulo="Nenhum extrato importado ainda" texto="Envie os extratos para marcar as contas pagas e lançar o que faltar." />
    </FinUiPainel>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ChevronLeft, ChevronRight, FileUp, Trash2, Undo2, X } from 'lucide-vue-next'
import { useStatementsStore, type ResultadoLote, type StatementImport } from '~/stores/statements'
import { useFinanceStore } from '~/stores/finance'
import { useFinUI } from '~/composables/useFinUI'
import { useToast } from '~/composables/useToast'
import { dataBR, mesCurto, nomeMes } from '~/utils/datas'

definePageMeta({ layout: 'financas' })

const st = useStatementsStore()
const fin = useFinanceStore()
const ui = useFinUI()
const toast = useToast()

const seletor = ref<HTMLInputElement | null>(null)
const fila = ref<File[]>([])
const aplicar = ref(true)
const arrastando = ref(false)
const enviando = ref(false)
const resultado = ref<ResultadoLote[]>([])
const ano = ref(Number(fin.currentMonth.slice(0, 4)))
watch(() => fin.currentMonth, (m) => { ano.value = Number(m.slice(0, 4)) })

function adicionar(lista: FileList | null | undefined) {
  if (!lista) return
  const recusados: string[] = []
  for (const f of Array.from(lista)) {
    if (!/\.(ofx|csv|txt)$/i.test(f.name)) { recusados.push(f.name); continue }
    if (!fila.value.some(x => x.name === f.name && x.size === f.size)) fila.value.push(f)
  }
  if (recusados.length) toast.error(`Ignorado (use .ofx ou .csv): ${recusados.join(', ')}`)
}
function soltar(e: DragEvent) {
  arrastando.value = false
  adicionar(e.dataTransfer?.files)
}
function escolher(e: Event) {
  adicionar((e.target as HTMLInputElement).files)
  if (seletor.value) seletor.value.value = ''
}

// Palpite pelo nome; o servidor confirma pelo conteúdo.
function tipoProvavel(nome: string) {
  if (/^nubank_\d{4}-\d{2}-\d{2}/i.test(nome)) return { nome: 'Fatura', classe: 'bg-violet-50 text-violet-700' }
  if (/^nu_\d+_/i.test(nome)) return { nome: 'Extrato', classe: 'bg-sky-50 text-sky-700' }
  return { nome: 'Arquivo', classe: 'bg-slate-100 text-slate-600' }
}
function tamanho(b: number) {
  return b < 1024 * 1024 ? `${Math.ceil(b / 1024)} KB` : `${(b / 1024 / 1024).toFixed(1)} MB`
}
function periodo(i: StatementImport) {
  if (!i.periodoInicio) return '—'
  return `${dataBR(i.periodoInicio)} a ${dataBR(i.periodoFim)}`
}

async function importar() {
  if (!fila.value.length) return
  enviando.value = true
  try {
    resultado.value = await st.importarLote(fila.value, aplicar.value)
    fila.value = []
    await fin.fetchSummaryOnly()
    const erros = resultado.value.filter(r => r.status === 'erro').length
    if (erros) toast.error(`${erros} arquivo${erros > 1 ? 's' : ''} com problema. Veja o resultado.`)
    else toast.success('Importação concluída')
  } catch (e: any) {
    const msg = String(e?.message || '')
    toast.error(/Cannot (GET|POST)|Failed to fetch|NetworkError/i.test(msg)
      ? 'O servidor não respondeu à importação. Reinicie o backend e tente de novo.'
      : msg || 'Não foi possível importar')
  } finally {
    enviando.value = false
  }
}

const resumoResultado = computed(() => {
  const n = (f: (r: ResultadoLote) => boolean) => resultado.value.filter(f).length
  const partes = [
    [n(r => r.tipo === 'extrato' && (r.status === 'aplicado' || r.status === 'revisao')), 'extrato(s)'],
    [n(r => r.tipo === 'fatura' && r.status !== 'erro'), 'fatura(s)'],
    [n(r => r.status === 'repetido'), 'já importado(s)'],
    [n(r => r.status === 'erro'), 'com erro']
  ].filter(([q]) => q) as [number, string][]
  return partes.map(([q, t]) => `${q} ${t}`).join(' · ')
})
function textoResultado(r: ResultadoLote) {
  return ({
    aplicado: `${r.quantidade} movimentações lançadas`,
    revisao: `${r.quantidade} movimentações para revisar`,
    importada: `${r.quantidade} compras`,
    atualizada: `Atualizada · ${r.quantidade} compras`,
    repetido: 'Já importado',
    erro: 'Erro'
  } as Record<string, string>)[r.status] || r.status
}
function corResultado(s: string) {
  if (s === 'erro') return 'bg-rose-50 text-rose-700'
  if (s === 'revisao') return 'bg-amber-50 text-amber-700'
  if (s === 'repetido') return 'bg-slate-100 text-slate-600'
  return 'bg-emerald-50 text-emerald-700'
}

const mesesDoAno = computed(() => Array.from({ length: 12 }, (_, i) => {
  const ym = `${ano.value}-${String(i + 1).padStart(2, '0')}`
  const extratos = st.imports.filter(x => x.mesReferencia === ym)
  const faturas = st.invoices.filter(x => x.mesReferencia === ym)
  const revisao = extratos.find(x => x.status === 'revisao')
  const extrato = revisao
    ? { texto: 'Extrato a revisar', classe: 'text-amber-700', ponto: 'bg-amber-500', link: `/financeiro/extratos/${revisao.id}` }
    : extratos.length
      ? { texto: 'Extrato lançado', classe: 'text-emerald-700', ponto: 'bg-emerald-500', link: `/financeiro/extratos/${extratos[0].id}` }
      : { texto: 'Sem extrato', classe: 'text-slate-400', ponto: 'bg-slate-300', link: '' }
  const aberta = faturas.some(f => !f.paga)
  const fatura = !faturas.length
    ? { tem: false, texto: 'Sem fatura', classe: 'text-slate-400', ponto: 'bg-slate-300' }
    : aberta
      ? { tem: true, texto: 'Fatura em aberto', classe: 'text-amber-700', ponto: 'bg-amber-500' }
      : { tem: true, texto: 'Fatura paga', classe: 'text-emerald-700', ponto: 'bg-emerald-500' }
  return { ym, nome: mesCurto(ym).split('/')[0], extrato, fatura }
}))

async function verFatura(mes: string) {
  if (mes && mes !== fin.currentMonth) await fin.setMonth(mes)
  await navigateTo('/financeiro/cartoes')
}

async function desfazer(i: StatementImport) {
  const aplicado = i.status === 'aplicado'
  const ok = await ui.confirmar({
    titulo: aplicado ? 'Desfazer esta importação?' : 'Descartar este extrato?',
    mensagem: aplicado
      ? 'Os lançamentos criados por ele serão apagados e as contas marcadas como pagas voltam a ficar pendentes. O arquivo poderá ser importado de novo.'
      : 'As sugestões serão descartadas. O arquivo poderá ser importado de novo.',
    confirmar: aplicado ? 'Desfazer' : 'Descartar',
    perigo: true
  })
  if (!ok) return
  try {
    await st.remove(i.id)
    if (aplicado) await fin.fetchSummaryOnly()
    toast.success(aplicado ? 'Importação desfeita' : 'Extrato descartado')
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao desfazer')
  }
}

onMounted(() => {
  Promise.all([st.fetchAll(), st.fetchInvoices()])
    .catch(() => toast.error('Não foi possível carregar as importações. O backend está rodando e atualizado?'))
})
</script>

<template>
  <div class="space-y-6">
    <FinUiPainel titulo="Importar extrato" subtitulo="Escolha o mês e envie o arquivo OFX ou CSV daquele mês. Nada é lançado antes da sua revisão.">
      <div class="space-y-5">
        <section>
          <div class="flex items-center justify-between mb-2">
            <h3 class="text-sm font-medium text-slate-800">1. Mês do extrato</h3>
            <div class="flex items-center gap-1">
              <button type="button" class="btn-icone" aria-label="Ano anterior" @click="ano--"><ChevronLeft class="w-4 h-4" /></button>
              <span class="text-sm font-medium tabular-nums w-12 text-center">{{ ano }}</span>
              <button type="button" class="btn-icone" aria-label="Próximo ano" @click="ano++"><ChevronRight class="w-4 h-4" /></button>
            </div>
          </div>
          <div class="grid grid-cols-3 sm:grid-cols-4 lg:grid-cols-6 gap-2">
            <button
              v-for="m in mesesDoAno"
              :key="m.ym"
              type="button"
              class="rounded-md border px-3 py-2 text-left transition-colors"
              :class="mes === m.ym ? 'border-brand bg-brand-soft ring-1 ring-brand' : 'border-slate-200 hover:bg-slate-50'"
              :aria-pressed="mes === m.ym"
              @click="mes = m.ym"
            >
              <span class="block text-sm font-medium capitalize">{{ m.nome }}</span>
              <span class="flex items-center gap-1 text-xs" :class="m.classe">
                <span class="w-1.5 h-1.5 rounded-full" :class="m.ponto" />{{ m.situacao }}
              </span>
            </button>
          </div>
        </section>

        <section>
          <h3 class="text-sm font-medium text-slate-800 mb-2">2. Arquivo de {{ nomeMes(mes).toLowerCase() }}</h3>
          <p v-if="importsDoMes.length" class="mb-2 text-xs text-amber-700">
            Este mês já tem {{ importsDoMes.length === 1 ? 'um extrato' : `${importsDoMes.length} extratos` }}. Enviar de novo só traz as movimentações que ainda não entraram.
          </p>
          <div
            class="rounded-lg border-2 border-dashed px-4 py-8 text-center transition-colors"
            :class="arrastando ? 'border-brand bg-brand-soft' : 'border-slate-300'"
            @dragover.prevent="arrastando = true"
            @dragleave.prevent="arrastando = false"
            @drop.prevent="soltar"
          >
            <template v-if="enviando">
              <p class="text-sm text-slate-700">Lendo {{ nomeArquivo }}…</p>
            </template>
            <template v-else>
              <FileUp class="w-6 h-6 mx-auto text-slate-400" />
              <p class="mt-2 text-sm text-slate-700">
                Arraste o arquivo aqui ou
                <button type="button" class="font-medium text-brand underline underline-offset-2" @click="seletor?.click()">escolha no computador</button>
              </p>
              <p class="mt-1 text-xs text-slate-500">.ofx ou .csv · até 5 MB · movimentações de outros meses no arquivo ficam de fora</p>
            </template>
            <input ref="seletor" type="file" accept=".ofx,.csv,.txt" class="hidden" @change="escolher" />
          </div>
        </section>

        <details class="text-sm text-slate-600">
          <summary class="cursor-pointer select-none text-slate-700">Como funciona</summary>
          <ol class="mt-2 ml-5 list-decimal space-y-1">
            <li>Exporte o extrato no app do banco (no Nubank: Extrato → Exportar, formato OFX ou CSV).</li>
            <li>Cada movimentação vira uma sugestão: marcar uma conta já cadastrada como paga, lançar uma despesa ou receita nova, ou ignorar.</li>
            <li>Revise, corrija o que precisar e clique em <strong>Aplicar</strong>. O que você corrigir pode virar regra para os próximos meses.</li>
            <li>Movimentações já importadas são puladas, mesmo que você envie o mesmo período em OFX e em CSV.</li>
          </ol>
        </details>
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
      <FinUiVazio v-else titulo="Nenhum extrato importado ainda" texto="Envie o extrato do mês para marcar as contas pagas e lançar o que faltar." />
    </FinUiPainel>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ChevronLeft, ChevronRight, FileUp, Trash2, Undo2 } from 'lucide-vue-next'
import { useStatementsStore, type StatementImport } from '~/stores/statements'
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
const mes = ref(fin.currentMonth)
const ano = ref(Number(fin.currentMonth.slice(0, 4)))
const arrastando = ref(false)
const enviando = ref(false)
const nomeArquivo = ref('')

// Acompanha o mês escolhido no topo da tela.
watch(() => fin.currentMonth, (m) => { mes.value = m; ano.value = Number(m.slice(0, 4)) })

const importsDoMes = computed(() => st.imports.filter(i => i.mesReferencia === mes.value))
const mesesDoAno = computed(() => Array.from({ length: 12 }, (_, i) => {
  const ym = `${ano.value}-${String(i + 1).padStart(2, '0')}`
  const doMes = st.imports.filter(x => x.mesReferencia === ym)
  const revisao = doMes.some(x => x.status === 'revisao')
  const aplicado = doMes.some(x => x.status === 'aplicado')
  const nome = mesCurto(ym).split('/')[0]
  if (revisao) return { ym, nome, situacao: 'Revisar', classe: 'text-amber-700', ponto: 'bg-amber-500' }
  if (aplicado) return { ym, nome, situacao: 'Importado', classe: 'text-emerald-700', ponto: 'bg-emerald-500' }
  return { ym, nome, situacao: 'Sem extrato', classe: 'text-slate-400', ponto: 'bg-slate-300' }
}))

function soltar(e: DragEvent) {
  arrastando.value = false
  enviar(e.dataTransfer?.files?.[0])
}
function escolher(e: Event) {
  enviar((e.target as HTMLInputElement).files?.[0])
  if (seletor.value) seletor.value.value = ''
}
function periodo(i: StatementImport) {
  if (!i.periodoInicio) return '—'
  return `${dataBR(i.periodoInicio)} a ${dataBR(i.periodoFim)}`
}

async function enviar(f: File | undefined | null) {
  if (!f || enviando.value) return
  if (!/\.(ofx|csv|txt)$/i.test(f.name)) {
    toast.error('Use um arquivo .ofx ou .csv')
    return
  }
  nomeArquivo.value = f.name
  enviando.value = true
  try {
    const imp = await st.upload(f, mes.value)
    if (imp.qtdForaDoMes) toast.info(`${imp.qtdForaDoMes} movimentaç${imp.qtdForaDoMes === 1 ? 'ão de outro mês ficou' : 'ões de outros meses ficaram'} de fora`)
    await navigateTo(`/financeiro/extratos/${imp.id}`)
  } catch (e: any) {
    const msg = String(e?.message || '')
    toast.error(/Cannot (GET|POST)|Failed to fetch|NetworkError/i.test(msg)
      ? 'O servidor não respondeu à importação. Reinicie o backend e tente de novo.'
      : msg || 'Não foi possível ler o extrato')
  } finally {
    enviando.value = false
  }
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
  st.fetchAll().catch(() => toast.error('Não foi possível carregar os extratos. O backend está rodando e atualizado?'))
})
</script>

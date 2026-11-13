<template>
  <div class="space-y-6">
    <FinUiPainel titulo="Importar extrato do mês" subtitulo="Arquivo OFX ou CSV exportado pelo app do banco. Nada é lançado antes da sua revisão.">
      <div
        class="rounded-lg border-2 border-dashed px-4 py-8 text-center transition-colors"
        :class="arrastando ? 'border-brand bg-brand-soft' : 'border-slate-300'"
        @dragover.prevent="arrastando = true"
        @dragleave.prevent="arrastando = false"
        @drop.prevent="soltar"
      >
        <FileUp class="w-6 h-6 mx-auto text-slate-400" />
        <p class="mt-2 text-sm text-slate-700">
          Arraste o arquivo aqui ou
          <button type="button" class="font-medium text-brand underline underline-offset-2" @click="seletor?.click()">escolha no computador</button>
        </p>
        <p class="mt-1 text-xs text-slate-500">.ofx ou .csv · até 5 MB</p>
        <input ref="seletor" type="file" accept=".ofx,.csv,.txt" class="hidden" @change="escolher" />
      </div>

      <div v-if="arquivo" class="mt-4 flex flex-wrap items-end gap-3">
        <div class="min-w-0 flex-1">
          <span class="rotulo">Arquivo</span>
          <p class="text-sm truncate">{{ arquivo.name }} <span class="text-slate-500">({{ tamanho(arquivo.size) }})</span></p>
        </div>
        <div>
          <label class="rotulo" for="ex-mes">Mês de referência</label>
          <input id="ex-mes" v-model="mes" type="month" class="campo w-44" />
        </div>
        <div class="flex gap-2">
          <button type="button" class="btn-sec" :disabled="enviando" @click="limpar">Cancelar</button>
          <button type="button" class="btn" :disabled="enviando" @click="enviar">{{ enviando ? 'Lendo…' : 'Ler extrato' }}</button>
        </div>
        <p class="ajuda w-full">Deixe o mês em branco para usar o mês com mais movimentações do arquivo.</p>
      </div>

      <details class="mt-4 text-sm text-slate-600">
        <summary class="cursor-pointer select-none text-slate-700">Como funciona</summary>
        <ol class="mt-2 ml-5 list-decimal space-y-1">
          <li>Exporte o extrato do mês no app do banco (no Nubank: Extrato → Exportar, formato OFX ou CSV).</li>
          <li>Cada movimentação vira uma sugestão: marcar uma conta já cadastrada como paga, lançar uma despesa ou receita nova, ou ignorar.</li>
          <li>Revise, corrija o que precisar e clique em <strong>Aplicar</strong>. O que você corrigir pode virar regra para os próximos meses.</li>
          <li>Movimentações já importadas são puladas, mesmo que você envie o mesmo período em OFX e em CSV.</li>
        </ol>
      </details>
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
import { onMounted, ref } from 'vue'
import { FileUp, Trash2, Undo2 } from 'lucide-vue-next'
import { useStatementsStore, type StatementImport } from '~/stores/statements'
import { useFinanceStore } from '~/stores/finance'
import { useFinUI } from '~/composables/useFinUI'
import { useToast } from '~/composables/useToast'
import { dataBR, nomeMes } from '~/utils/datas'

definePageMeta({ layout: 'financas' })

const st = useStatementsStore()
const fin = useFinanceStore()
const ui = useFinUI()
const toast = useToast()

const seletor = ref<HTMLInputElement | null>(null)
const arquivo = ref<File | null>(null)
const mes = ref('')
const arrastando = ref(false)
const enviando = ref(false)

function definir(f: File | undefined | null) {
  if (!f) return
  if (!/\.(ofx|csv|txt)$/i.test(f.name)) {
    toast.error('Use um arquivo .ofx ou .csv')
    return
  }
  arquivo.value = f
}
function soltar(e: DragEvent) {
  arrastando.value = false
  definir(e.dataTransfer?.files?.[0])
}
function escolher(e: Event) {
  definir((e.target as HTMLInputElement).files?.[0])
}
function limpar() {
  arquivo.value = null
  mes.value = ''
  if (seletor.value) seletor.value.value = ''
}
function tamanho(b: number) {
  return b < 1024 * 1024 ? `${Math.ceil(b / 1024)} KB` : `${(b / 1024 / 1024).toFixed(1)} MB`
}
function periodo(i: StatementImport) {
  if (!i.periodoInicio) return '—'
  return `${dataBR(i.periodoInicio)} a ${dataBR(i.periodoFim)}`
}

async function enviar() {
  if (!arquivo.value) return
  enviando.value = true
  try {
    const imp = await st.upload(arquivo.value, mes.value || undefined)
    limpar()
    await navigateTo(`/financeiro/extratos/${imp.id}`)
  } catch (e: any) {
    toast.error(e?.message || 'Não foi possível ler o extrato')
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

onMounted(() => { st.fetchAll() })
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <p class="text-sm text-slate-600 max-w-2xl">
        Cadastre seus cartões e lance a fatura de cada mês. A fatura vira uma conta a pagar no vencimento e,
        quando o pagamento aparece no extrato, é marcada como paga.
      </p>
      <button type="button" class="btn" @click="novoCartao"><Plus class="w-4 h-4" /> Cartão</button>
    </div>

    <div v-if="cartoes.length" class="grid grid-cols-2 lg:grid-cols-3 gap-px bg-slate-200 border border-slate-200 rounded-lg overflow-hidden">
      <div class="bg-white px-4 py-3">
        <p class="text-xs text-slate-500">Faturas de {{ nomeMes(fin.currentMonth).toLowerCase() }}</p>
        <FinUiValor :centavos="totalFaturas" class="text-base font-semibold" />
      </div>
      <div class="bg-white px-4 py-3">
        <p class="text-xs text-slate-500">Ainda a pagar</p>
        <FinUiValor :centavos="totalAberto" class="text-base font-semibold" :class="totalAberto ? 'text-rose-700' : ''" />
      </div>
      <div class="bg-white px-4 py-3 col-span-2 lg:col-span-1">
        <p class="text-xs text-slate-500">Limite somado</p>
        <FinUiValor :centavos="limiteTotal" class="text-base font-semibold" />
      </div>
    </div>

    <div v-if="carregando && !cartoes.length" class="text-sm text-slate-500">Carregando…</div>

    <div v-else-if="cartoes.length" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <article v-for="c in cartoes" :key="c.id" class="bg-white border border-slate-200 rounded-lg overflow-hidden">
        <header class="flex items-start justify-between gap-3 px-4 py-3 border-l-4" :style="{ borderLeftColor: c.corHex || '#030d4f' }">
          <div class="min-w-0">
            <h3 class="text-sm font-semibold text-slate-900 truncate">{{ c.nome }}</h3>
            <p class="text-xs text-slate-500">
              {{ [c.bandeira, c.ultimosDigitos ? `final ${c.ultimosDigitos}` : ''].filter(Boolean).join(' · ') || 'Cartão de crédito' }}
            </p>
          </div>
          <button type="button" class="btn-icone -mr-2" :aria-label="`Editar ${c.nome}`" @click="ui.abrir('cartao', { ...c, aoSalvar: carregar })">
            <Pencil class="w-4 h-4" />
          </button>
        </header>

        <dl class="grid grid-cols-3 gap-2 px-4 pb-3 text-xs">
          <div><dt class="text-slate-500">Limite</dt><dd><FinUiValor :centavos="c.limiteCentavos" class="text-sm" /></dd></div>
          <div><dt class="text-slate-500">Fecha dia</dt><dd class="text-sm tabular-nums">{{ c.diaFechamento }}</dd></div>
          <div><dt class="text-slate-500">Vence dia</dt><dd class="text-sm tabular-nums">{{ c.diaVencimento }}</dd></div>
        </dl>

        <div class="border-t border-slate-200 px-4 py-3">
          <template v-if="fatura(c)">
            <div class="flex items-center justify-between gap-3">
              <div>
                <p class="text-xs text-slate-500">Fatura de {{ mesCurto(fin.currentMonth) }}</p>
                <FinUiValor :centavos="fatura(c)!.valorCentavos" class="text-lg font-semibold" />
              </div>
              <span class="etiqueta" :class="fatura(c)!.paga ? 'bg-emerald-50 text-emerald-700' : 'bg-amber-50 text-amber-700'">
                {{ fatura(c)!.paga ? 'Paga' : (fatura(c)!.dataVencimento ? textoVencimento(fatura(c)!.dataVencimento) : 'Em aberto') }}
              </span>
            </div>
            <p v-if="fatura(c)!.observacao" class="mt-1 text-xs text-slate-500">{{ fatura(c)!.observacao }}</p>
            <p v-if="fatura(c)!.nomeArquivo" class="mt-1 text-xs text-slate-500">
              Importada de {{ fatura(c)!.nomeArquivo }} · vence {{ dataBR(fatura(c)!.dataVencimento) }}
            </p>
            <div class="mt-3 flex gap-2">
              <button type="button" class="btn-sec h-8 flex-1" @click="alternarPaga(c)">{{ fatura(c)!.paga ? 'Marcar como não paga' : 'Paguei' }}</button>
              <button type="button" class="btn-sec h-8" @click="ui.abrir('fatura', { cartao: c, fatura: fatura(c), aoSalvar: carregar })">Editar</button>
            </div>

            <template v-if="fatura(c)!.qtdItens">
              <button type="button" class="mt-3 flex w-full items-center justify-between text-sm text-brand hover:underline" :aria-expanded="!!compras[fatura(c)!.id]" @click="alternarCompras(fatura(c)!.id)">
                <span>{{ compras[fatura(c)!.id] ? 'Esconder compras' : `Ver ${fatura(c)!.qtdItens} compras` }}</span>
                <ChevronDown class="w-4 h-4 transition-transform" :class="compras[fatura(c)!.id] ? 'rotate-180' : ''" />
              </button>
              <ul v-if="compras[fatura(c)!.id]" class="mt-2 -mx-4 divide-y divide-slate-100 border-t border-slate-100">
                <li v-for="it in compras[fatura(c)!.id]" :key="it.id" class="px-4 py-2">
                  <div class="flex items-baseline justify-between gap-2 text-sm">
                    <span class="min-w-0 truncate">{{ it.descricao }}<span v-if="it.parcela" class="text-slate-500"> · {{ it.parcela }}</span></span>
                    <FinUiValor :centavos="it.valorCentavos" class="shrink-0" :class="it.valorCentavos < 0 ? 'text-emerald-700' : ''" />
                  </div>
                  <div class="mt-1 flex items-center gap-2">
                    <span class="text-xs text-slate-500 tabular-nums w-10 shrink-0">{{ diaMes(it.data) }}</span>
                    <select class="campo h-7 py-0 text-xs" :value="it.categoria" :aria-label="`Categoria de ${it.descricao}`" @change="mudarCategoria(fatura(c)!.id, it, ($event.target as HTMLSelectElement).value)">
                      <option v-for="cat in categoriasPara(it.categoria)" :key="cat" :value="cat">{{ formatCategoriaLabel(cat) }}</option>
                    </select>
                  </div>
                </li>
              </ul>
              <p v-if="compras[fatura(c)!.id]" class="mt-2 text-xs text-slate-500">A categoria escolhida vale também para compras iguais e para as próximas faturas.</p>
            </template>
          </template>
          <div v-else class="flex items-center justify-between gap-3">
            <p class="text-sm text-slate-500">Sem fatura lançada em {{ mesCurto(fin.currentMonth) }}.</p>
            <button type="button" class="btn-sec h-8" @click="ui.abrir('fatura', { cartao: c, aoSalvar: carregar })">Lançar fatura</button>
          </div>
        </div>
      </article>
    </div>

    <FinUiPainel v-else>
      <FinUiVazio titulo="Nenhum cartão cadastrado" texto="Cadastre um cartão para acompanhar as faturas e as compras parceladas.">
        <button type="button" class="btn" @click="novoCartao"><Plus class="w-4 h-4" /> Cadastrar cartão</button>
      </FinUiVazio>
    </FinUiPainel>

    <p v-if="cartoes.length" class="text-sm text-slate-500">
      Comprou parcelado ou dividiu com alguém? Use
      <button type="button" class="text-brand underline underline-offset-2" @click="ui.abrir('compra')">Compra parcelada ou dividida</button>:
      as parcelas entram nos meses certos e o que os outros devem fica em Contas a pagar → Pessoas que te devem.
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ChevronDown, Pencil, Plus } from 'lucide-vue-next'
import { useStatementsStore, type InvoiceItem } from '~/stores/statements'
import { formatCategoriaLabel } from '~/utils/categoriaLabel'
import { useFinanceStore, type CreditCard } from '~/stores/finance'
import { useFinUI } from '~/composables/useFinUI'
import { useToast } from '~/composables/useToast'
import { dataBR, diaMes, mesCurto, nomeMes, textoVencimento } from '~/utils/datas'

definePageMeta({ layout: 'financas' })

const fin = useFinanceStore()
const ui = useFinUI()
const toast = useToast()

const cartoes = ref<CreditCard[]>([])
const carregando = ref(true)

const fatura = (c: CreditCard) => c.invoices?.[0] || null
const totalFaturas = computed(() => cartoes.value.reduce((t, c) => t + (fatura(c)?.valorCentavos || 0), 0))
const totalAberto = computed(() => cartoes.value.reduce((t, c) => t + (fatura(c) && !fatura(c)!.paga ? fatura(c)!.valorCentavos : 0), 0))
const limiteTotal = computed(() => cartoes.value.reduce((t, c) => t + (c.limiteCentavos || 0), 0))

const st = useStatementsStore()
const compras = reactive<Record<number, InvoiceItem[] | undefined>>({})

async function alternarCompras(id: number) {
  if (compras[id]) {
    delete compras[id]
    return
  }
  try {
    compras[id] = (await st.getInvoice(id)).itens || []
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao carregar as compras')
  }
}
function categoriasPara(atual: string) {
  const nomes = fin.categories.map(c => c.nome)
  if (atual && !nomes.includes(atual)) nomes.unshift(atual)
  return nomes
}
async function mudarCategoria(faturaId: number, it: InvoiceItem, categoria: string) {
  try {
    await st.updateInvoiceItem(it.id, categoria, true)
    // Compras iguais (mesma descrição) também mudaram.
    for (const x of compras[faturaId] || []) if (x.descricao === it.descricao) x.categoria = categoria
    await fin.fetchSummaryOnly()
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao trocar a categoria')
  }
}

async function carregar() {
  carregando.value = true
  try {
    cartoes.value = await fin.fetchCards()
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao carregar cartões')
  } finally {
    carregando.value = false
  }
}
function novoCartao() {
  ui.abrir('cartao', { aoSalvar: carregar })
}
async function alternarPaga(c: CreditCard) {
  const f = fatura(c)
  if (!f) return
  try {
    await fin.toggleInvoicePaid(f.id)
    await carregar()
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao atualizar fatura')
  }
}

watch(() => fin.currentMonth, () => {
  for (const k of Object.keys(compras)) delete compras[Number(k)]
  carregar()
})
onMounted(() => {
  carregar()
  if (!fin.categories.length) fin.fetchCategories()
})
</script>

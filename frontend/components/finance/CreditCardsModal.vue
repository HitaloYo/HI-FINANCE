<template>
  <Teleport to="body">
    <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm cursor-pointer" @click="closeModal" />

      <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-2xl p-6 sm:p-7 z-10 animate-in fade-in zoom-in-95 duration-200 max-h-[90vh] overflow-y-auto">
        <!-- Topo -->
        <div class="flex items-center justify-between pb-4 border-b border-slate-100">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-2xl bg-color2/30 text-color4 flex items-center justify-center font-bold">
              <CreditCard class="w-5 h-5 text-color4" />
            </div>
            <div>
              <h3 class="text-lg font-extrabold text-color4">Cartões de Crédito & Faturas</h3>
              <p class="text-xs text-slate-500">Mês de Referência: {{ formatMonthBR(financeStore.currentMonth) }}</p>
            </div>
          </div>
          <div class="flex items-center gap-1.5">
            <button type="button" @click="abrirNovoCartao" class="px-3 py-1.5 rounded-full bg-color1 hover:bg-slate-200 text-color4 text-xs font-bold transition flex items-center gap-1">
              <Plus class="w-3.5 h-3.5" />
              <span>Cartão</span>
            </button>
            <button v-if="cards.length > 0" type="button" @click="abrirNovaFatura(null)" class="px-3 py-1.5 rounded-full bg-color2 hover:bg-amber-400 text-color4 text-xs font-bold shadow-sm transition flex items-center gap-1">
              <Calendar class="w-3.5 h-3.5" />
              <span>Fatura</span>
            </button>
            <button type="button" @click="closeModal" class="p-1.5 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition">
              <X class="w-5 h-5" />
            </button>
          </div>
        </div>

      <!-- Grid de Cartões Físicos/Virtuais -->
      <div class="mt-5 space-y-4">
        <div v-if="cards.length > 0" class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <div
            v-for="card in cards"
            :key="card.id"
            class="p-4 rounded-2xl text-white relative overflow-hidden shadow-sm flex flex-col justify-between h-40 transition hover:shadow-md"
            :style="{ backgroundColor: card.corHex || '#030d4f' }"
          >
            <!-- Detalhe decorativo circular -->
            <div class="absolute -right-6 -bottom-6 w-24 h-24 rounded-full bg-white/10 pointer-events-none" />

            <div class="flex items-start justify-between relative z-10">
              <div>
                <span class="text-[10px] uppercase font-bold tracking-wider opacity-75 block">Cartão de Crédito</span>
                <h4 class="text-base font-extrabold tracking-tight truncate max-w-[170px]">{{ card.nome }}</h4>
              </div>
              <div class="flex items-center gap-1">
                <button type="button" @click.stop="editarCartao(card)" class="p-1 rounded-full hover:bg-white/20 text-white/80 transition" title="Editar cartão">
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button type="button" @click.stop="confirmarExclusao('cartao', card.id, card.nome)" class="p-1 rounded-full hover:bg-white/20 text-white/80 transition" title="Excluir cartão">
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <div class="relative z-10 space-y-1">
              <div class="flex items-center justify-between text-[11px] opacity-80">
                <span>Fecha dia {{ card.diaFechamento }}</span>
                <span>Vence dia {{ card.diaVencimento }}</span>
              </div>
              <div class="flex items-center justify-between pt-1 border-t border-white/20 text-xs">
                <span class="font-mono tracking-widest">•••• {{ card.ultimosDigitos || '••••' }}</span>
                <span v-if="card.limiteCentavos > 0" class="text-[11px] font-bold">Limite: {{ formatBRL(card.limiteCentavos) }}</span>
              </div>
            </div>
          </div>
        </div>

        <div v-else class="text-center py-8 rounded-2xl bg-color1/30 border border-dashed border-slate-200">
          <CreditCard class="w-8 h-8 text-slate-300 mx-auto mb-2" />
          <p class="text-xs font-semibold text-slate-500">Nenhum cartão cadastrado ainda.</p>
          <button type="button" @click="abrirNovoCartao" class="mt-2 text-xs font-bold text-color4 underline hover:text-amber-600">Cadastrar primeiro cartão</button>
        </div>

        <!-- Seção: Faturas do Mês Selecionado -->
        <div v-if="cards.length > 0" class="pt-2">
          <div class="flex items-center justify-between mb-3">
            <span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">
              Faturas do Mês ({{ formatMonthBR(financeStore.currentMonth) }})
            </span>
            <span class="text-xs font-bold text-color4">
              Total em Faturas: <strong class="text-color3">{{ formatBRL(totalFaturasMesCentavos) }}</strong>
            </span>
          </div>

          <div class="space-y-2 max-h-56 overflow-y-auto pr-1">
            <div
              v-for="inv in todasFaturasMes"
              :key="inv.id"
              class="p-3 rounded-2xl border transition flex items-center justify-between gap-3"
              :class="inv.paga ? 'bg-slate-50/70 border-slate-200/50' : 'bg-white border-slate-200/80 shadow-xs'"
            >
              <div class="flex items-center gap-3">
                <button
                  @click="toggleFaturaPaga(inv.id)"
                  class="w-7 h-7 rounded-full flex items-center justify-center transition active:scale-90"
                  :class="inv.paga ? 'bg-emerald-100 text-emerald-700' : 'bg-red-100 text-color3'"
                  :title="inv.paga ? 'Marcar fatura como pendente' : 'Marcar fatura como paga'"
                >
                  <Check v-if="inv.paga" class="w-3.5 h-3.5" />
                  <X v-else class="w-3.5 h-3.5" />
                </button>
                <div>
                  <h5 class="text-xs font-extrabold text-color4" :class="{ 'line-through text-slate-400': inv.paga }">
                    {{ getCardNome(inv.cardId) }}
                  </h5>
                  <p class="text-[10px] text-slate-400">Fecha {{ formatDateBR(inv.dataFechamento) }} • Vence {{ formatDateBR(inv.dataVencimento) }}</p>
                </div>
              </div>
              <div class="flex items-center gap-2">
                <span class="text-xs font-black" :class="inv.paga ? 'text-slate-400' : 'text-color3'">{{ formatBRL(inv.valorCentavos) }}</span>
                <button type="button" @click.stop="confirmarExclusao('fatura', inv.id, `Fatura ${getCardNome(inv.cardId)}`)" class="p-1 text-slate-400 hover:text-color3 transition" title="Excluir fatura">
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
            <div v-if="todasFaturasMes.length === 0" class="text-center py-6 text-xs text-slate-400">
              Nenhuma fatura lançada para {{ formatMonthBR(financeStore.currentMonth) }}.
            </div>
          </div>
        </div>
      </div>
    </div>

      <!-- Modal de Confirmação de Exclusão -->
      <div v-if="itemParaExcluir" class="fixed inset-0 z-[70] flex items-center justify-center p-4">
        <div class="fixed inset-0 bg-color4/40 backdrop-blur-sm cursor-pointer" @click="itemParaExcluir = null" />
        <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-sm p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
          <div class="flex items-center gap-3 mb-3">
            <div class="w-10 h-10 rounded-2xl bg-red-100 text-color3 flex items-center justify-center"><Trash2 class="w-5 h-5 text-color3" /></div>
            <div>
              <h4 class="text-sm font-extrabold text-color4">Excluir {{ itemParaExcluir.tipo === 'cartao' ? 'Cartão' : 'Fatura' }}</h4>
              <p class="text-xs text-slate-500">Esta ação não pode ser desfeita.</p>
            </div>
          </div>
          <p class="text-xs text-slate-600 mb-4">Deseja realmente excluir <strong>{{ itemParaExcluir.nome }}</strong>?</p>
          <div class="flex items-center justify-end gap-2">
            <button type="button" @click="itemParaExcluir = null" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">Cancelar</button>
            <button type="button" @click="executarExclusaoItem" :disabled="excluindo" class="px-4 py-2 bg-color3 hover:bg-red-700 text-white rounded-full text-xs font-bold shadow-sm transition active:scale-95 disabled:opacity-50">
              {{ excluindo ? 'Excluindo...' : 'Sim, Excluir' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Submodais de Cartão e Fatura -->
      <CardFormModal :is-open="isCardFormOpen" :card-to-edit="cardToEdit" @close="fecharCardForm" @saved="onCardSalvo" />
      <InvoiceFormModal :is-open="isInvoiceFormOpen" :cards="cards" :preselected-card-id="cardPreselecionadoId" @close="isInvoiceFormOpen = false" @saved="carregarDados" />
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { CreditCard, Calendar, Plus, X, Edit3, Trash2, Check } from 'lucide-vue-next'
import { useFinanceStore, type CreditCard as ICreditCard, type CreditCardInvoice } from '~/stores/finance'
import { formatBRL, formatMonthBR, formatDateBR } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'
import { useScrollLock } from '~/composables/useScrollLock'
import CardFormModal from '~/components/finance/CardFormModal.vue'
import InvoiceFormModal from '~/components/finance/InvoiceFormModal.vue'

const props = defineProps<{ isOpen: boolean }>()
const emit = defineEmits<{ (e: 'close'): void }>()
useScrollLock(() => props.isOpen)

const financeStore = useFinanceStore()
const toast = useToast()

const cards = ref<ICreditCard[]>([])
const isCardFormOpen = ref(false)
const cardToEdit = ref<ICreditCard | null>(null)

const isInvoiceFormOpen = ref(false)
const cardPreselecionadoId = ref<number | null>(null)

async function carregarDados() {
  try {
    cards.value = await financeStore.fetchCards(financeStore.currentMonth)
  } catch {
    cards.value = []
  }
}

const todasFaturasMes = computed<CreditCardInvoice[]>(() => {
  const lista: CreditCardInvoice[] = []
  cards.value.forEach(c => {
    if (c.invoices) lista.push(...c.invoices)
  })
  return lista
})

const totalFaturasMesCentavos = computed(() => {
  return todasFaturasMes.value.reduce((acc, f) => acc + f.valorCentavos, 0)
})

function getCardNome(cardId: number): string {
  const card = cards.value.find(c => c.id === cardId)
  return card ? card.nome : 'Cartão'
}

watch(() => props.isOpen, async (open) => {
  if (open) await carregarDados()
})

function closeModal() {
  fecharCardForm()
  isInvoiceFormOpen.value = false
  itemParaExcluir.value = null
  emit('close')
}

function abrirNovoCartao() {
  cardToEdit.value = null
  isCardFormOpen.value = true
}

function editarCartao(card: ICreditCard) {
  cardToEdit.value = { ...card }
  isCardFormOpen.value = true
}

function fecharCardForm() {
  isCardFormOpen.value = false
  cardToEdit.value = null
}

async function onCardSalvo() {
  await carregarDados()
  fecharCardForm()
}

const itemParaExcluir = ref<{ tipo: 'cartao' | 'fatura', id: number, nome: string } | null>(null)
const excluindo = ref(false)

function confirmarExclusao(tipo: 'cartao' | 'fatura', id: number, nome: string) {
  itemParaExcluir.value = { tipo, id, nome }
}

async function executarExclusaoItem() {
  if (!itemParaExcluir.value) return
  excluindo.value = true
  try {
    if (itemParaExcluir.value.tipo === 'cartao') {
      await financeStore.deleteCard(itemParaExcluir.value.id)
      toast.success('Cartão excluído com sucesso!')
    } else {
      await financeStore.deleteInvoice(itemParaExcluir.value.id)
      toast.success('Fatura excluída com sucesso!')
    }
    await carregarDados()
    itemParaExcluir.value = null
  } catch (err: any) {
    toast.error(err.message || 'Erro ao excluir')
  } finally {
    excluindo.value = false
  }
}

function abrirNovaFatura(cardId: number | null) {
  cardPreselecionadoId.value = cardId
  isInvoiceFormOpen.value = true
}

async function toggleFaturaPaga(id: number) {
  try {
    await financeStore.toggleInvoicePaid(id)
    await carregarDados()
    toast.success('Fatura atualizada!')
  } catch (err: any) {
    toast.error(err.message || 'Erro ao alterar')
  }
}
</script>

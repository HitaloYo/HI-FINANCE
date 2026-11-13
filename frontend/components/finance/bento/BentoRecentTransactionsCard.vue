<template>
  <div class="bg-surface rounded-3xl p-5 sm:p-6 border border-slate-200/80 shadow-bento flex flex-col justify-between">
    <div>
      <!-- Topo: Título Limpo e Filtro de Abas Único -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 mb-4">
        <div class="flex items-center gap-2">
          <h3 class="text-base font-extrabold text-color4">Transações</h3>
          <span v-if="transacoesExibidas.length > 0" class="text-xs font-semibold text-slate-400">
            ({{ transacoesExibidas.length }})
          </span>
        </div>

        <!-- Abas por Tipo de Transação -->
        <FiltroTransacoes v-model="abaAtiva" />
      </div>

      <!-- Lista Rolável de Transações -->
      <div class="space-y-2 max-h-[480px] overflow-y-auto pr-1 scrollbar-thin">
        <BentoTransactionRow
          v-for="tx in transacoesPaginadas"
          :key="tx.id"
          :tx="tx"
          @toggle-income="handleToggleIncome"
          @toggle-expense="handleToggleExpense"
          @editar-renda="inc => $emit('editarRenda', inc)"
          @excluir-renda="handleExcluirRenda"
          @editar-despesa="exp => $emit('editarDespesa', exp)"
          @excluir-despesa="handleExcluirDespesa"
          @editar-devedor="d => $emit('editarDevedor', d)"
          @excluir-devedor="handleExcluirDevedor"
        />

        <!-- Botão Ver Todas / Ver Menos Dentro do Próprio Card (Ajuste 4) -->
        <button
          v-if="transacoesExibidas.length > 5"
          type="button"
          @click="expandirTodas = !expandirTodas"
          class="w-full py-2 text-center text-xs font-semibold text-slate-500 hover:text-color4 transition cursor-pointer border-t border-slate-100 mt-2"
        >
          {{ expandirTodas ? 'Ver menos' : `Ver todas (${transacoesExibidas.length})` }}
        </button>

        <!-- Estado Vazio Contextual com Ação -->
        <EstadoVazio
          v-if="transacoesExibidas.length === 0"
          mensagem="Nenhuma transação neste mês"
          texto-acao="Adicionar primeira receita"
          @acao="$emit('novaRenda')"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useFinanceStore } from '~/stores/finance'
import { useReceiptStore } from '~/stores/receipts'
import { formatDateBR } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'
import FiltroTransacoes, { type TipoFiltroTransacao } from '~/components/finance/FiltroTransacoes.vue'
import EstadoVazio from '~/components/finance/EstadoVazio.vue'
import BentoTransactionRow, { type ItemTransacaoVisual } from './BentoTransactionRow.vue'

defineEmits<{
  (e: 'novaRenda'): void
  (e: 'editarRenda', inc: any): void
  (e: 'editarDespesa', exp: any): void
  (e: 'editarDevedor', debtor: any): void
}>()

const financeStore = useFinanceStore()
const receiptStore = useReceiptStore()
const toast = useToast()

const abaAtiva = ref<TipoFiltroTransacao>('todas')
const expandirTodas = ref(false)

async function handleToggleIncome(id: number) {
  await financeStore.toggleIncome(id)
}

async function handleToggleExpense(id: number) {
  await financeStore.toggleExpense(id)
}

async function handleExcluirRenda(id: number) {
  try {
    await financeStore.deleteIncome(id)
    toast.success('Renda removida com sucesso.')
  } catch (err: any) {
    toast.error(err.message || 'Erro ao excluir renda.')
  }
}

async function handleExcluirDespesa(id: number) {
  try {
    await financeStore.deleteExpense(id)
    toast.success('Despesa removida com sucesso.')
  } catch (err: any) {
    toast.error(err.message || 'Erro ao excluir despesa.')
  }
}

async function handleExcluirDevedor(id: number) {
  try {
    await receiptStore.deleteDebtor(id)
    toast.success('Devedor removido com sucesso.')
  } catch (err: any) {
    toast.error(err.message || 'Erro ao excluir devedor.')
  }
}

const transacoesExibidas = computed<ItemTransacaoVisual[]>(() => {
  const lista: ItemTransacaoVisual[] = []

  // 1. Receitas do mês
  if (abaAtiva.value === 'todas' || abaAtiva.value === 'receitas') {
    const rendas = financeStore.summary?.rendas || []
    for (const inc of rendas) {
      lista.push({
        id: `inc-${inc.id}`,
        originalId: inc.id,
        itemOriginal: inc,
        descricao: inc.descricao,
        subtitulo: `Dia ${inc.diaRecebimento} • Carteira: ${inc.categoriaCarteira}`,
        categoriaTag: inc.categoriaCarteira || 'Receita',
        valorCentavos: inc.previsto || inc.recebido || 0,
        tipo: 'renda',
        status: inc.recebidoBool ? 'Recebido' : 'Pendente',
        recebidoBool: inc.recebidoBool,
        subcategoriaRenda: inc.tipo || 'Fixa'
      })
    }
  }

  // 2. Despesas do mês
  if (abaAtiva.value === 'todas' || abaAtiva.value === 'despesas') {
    const despesas = financeStore.summary?.despesas || []
    for (const exp of despesas) {
      let parcelas = undefined
      if (exp.totalInstallments && exp.totalInstallments > 1) {
        parcelas = `${exp.currentInstallment}/${exp.totalInstallments}x`
      }
      lista.push({
        id: `exp-${exp.id}`,
        originalId: exp.id,
        itemOriginal: exp,
        descricao: exp.descricao,
        subtitulo: `Vencimento: ${formatDateBR(exp.dataVencimento)}`,
        categoriaTag: exp.categoria || 'Geral',
        valorCentavos: exp.valorTotalCentavos,
        tipo: 'despesa',
        status: exp.quitada ? 'Paga' : 'Pendente',
        quitadaBool: exp.quitada,
        parcelasInfo: parcelas
      })
    }
  }

  // 3. Devedores (Contas a receber de terceiros)
  if (abaAtiva.value === 'todas' || abaAtiva.value === 'devedores') {
    const devedores = receiptStore.debtors || []
    for (const d of devedores) {
      if (d && d.saldoCentavos > 0) {
        lista.push({
          id: `debtor-${d.id}`,
          originalId: d.id,
          itemOriginal: d,
          descricao: `A receber de ${d.pessoaAssociada}`,
          subtitulo: 'Partidas dobradas • Ativo',
          categoriaTag: 'Devedor',
          valorCentavos: d.saldoCentavos,
          tipo: 'renda',
          status: 'Aberto',
          amigo: d.pessoaAssociada
        })
      }
    }
  }

  return lista
})

// Ajuste 4: Limita a 5 itens por padrão com link "Ver todas", sem forçar scroll desmedido
const transacoesPaginadas = computed(() => {
  if (expandirTodas.value) return transacoesExibidas.value
  return transacoesExibidas.value.slice(0, 5)
})
</script>

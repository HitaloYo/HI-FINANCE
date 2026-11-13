<template>
  <div class="min-h-screen bg-color1 text-color4 p-4 lg:p-6 font-sans selection:bg-color2 selection:text-color4">
    <!-- Grid Bento Principal: Sidebar Estreita + Conteúdo Principal -->
    <div class="grid grid-cols-12 gap-4 lg:gap-6 max-w-[1600px] mx-auto min-h-[calc(100vh-3rem)]">
      
      <!-- Bloco 1: Sidebar de Navegação Exclusiva entre Módulos -->
      <BentoSidebar
        class="col-span-12 lg:col-span-1"
        @editar-perfil="openProfileModalEdit"
      />

      <!-- Bloco 2: Fluxo Financeiro Estruturado (col-span-11) -->
      <main class="col-span-12 lg:col-span-11 flex flex-col gap-4 lg:gap-6">
        
        <!-- Nível 1: Header Superior Unificado -->
        <BentoFinanceHeader
          v-model:visao="filtroVisao"
          @abrir-cartoes="isCardsModalOpen = true"
          @abrir-configuracoes="isSettingsModalOpen = true"
          @nova-renda="abrirNovaRenda"
          @nova-despesa="abrirNovaDespesa"
          @novo-devedor="abrirNovoDevedor"
        />

        <!-- Nível 2: Métricas Centrais + Gráfico (Esquerda) e Gastos por Categoria (Direita) -->
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-4 lg:gap-6 items-stretch">
          <BentoMainChartCard
            class="lg:col-span-2"
            :visao="filtroVisao"
          />
          <BentoBudgetProgressCard
            class="lg:col-span-1"
          />
        </div>

        <!-- Nível 3: Linha Inferior com Transações e Metas/Reserva -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 lg:gap-6 items-start">
          <!-- Coluna 1: Histórico de Transações -->
          <BentoRecentTransactionsCard
            @nova-renda="abrirNovaRenda"
            @editar-renda="abrirEditarRenda"
            @editar-despesa="abrirEditarDespesa"
            @editar-devedor="abrirEditarDevedor"
          />

          <!-- Coluna 2: Metas e Reserva de Emergência -->
          <MetasReservaCard
            @nova-compra="abrirNovaCompra"
            @editar-compra="abrirEditarCompra"
            @abrir-reserva-emergencia="isEmergencyModalOpen = true"
          />
        </div>
      </main>
    </div>

    <!-- Modais do Módulo Financeiro -->
    <IncomeModal
      :is-open="isIncomeModalOpen"
      :income-to-edit="incomeToEdit"
      @close="isIncomeModalOpen = false"
      @saved="onFinanceDataChanged"
    />
    <ExpenseModal
      :is-open="isExpenseModalOpen"
      :expense-to-edit="expenseToEdit"
      @close="isExpenseModalOpen = false"
      @saved="onFinanceDataChanged"
    />
    <CreditCardsModal
      :is-open="isCardsModalOpen"
      @close="isCardsModalOpen = false"
    />
    <FinanceSettingsModal
      :is-open="isSettingsModalOpen"
      @close="isSettingsModalOpen = false"
    />
    <DebtorModal
      :is-open="isDebtorModalOpen"
      :debtor-to-edit="debtorToEdit"
      @close="isDebtorModalOpen = false"
      @saved="receiptStore.fetchDebtors"
    />
    <FuturePurchaseModal
      :is-open="isPurchaseModalOpen"
      :purchase-to-edit="purchaseToEdit"
      @close="isPurchaseModalOpen = false"
      @saved="onFinanceDataChanged"
    />
    <EmergencyFundModal
      :is-open="isEmergencyModalOpen"
      @close="isEmergencyModalOpen = false"
      @saved="onFinanceDataChanged"
    />
    <ProfileModal
      :is-open="isProfileModalOpen"
      :profile-to-edit="profileToEdit"
      @close="isProfileModalOpen = false"
      @saved="onProfileSaved"
    />
    <ToastContainer />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useFinanceStore } from '~/stores/finance'
import { useReceiptStore } from '~/stores/receipts'
import { useProfilesStore, type Profile } from '~/stores/profiles'
import { useFinanceModals } from '~/composables/useFinanceModals'
import BentoSidebar from '~/components/finance/bento/BentoSidebar.vue'
import BentoFinanceHeader from '~/components/finance/bento/BentoFinanceHeader.vue'
import BentoMainChartCard from '~/components/finance/bento/BentoMainChartCard.vue'
import BentoRecentTransactionsCard from '~/components/finance/bento/BentoRecentTransactionsCard.vue'
import BentoBudgetProgressCard from '~/components/finance/bento/BentoBudgetProgressCard.vue'
import MetasReservaCard from '~/components/finance/bento/MetasReservaCard.vue'
import IncomeModal from '~/components/finance/IncomeModal.vue'
import ExpenseModal from '~/components/finance/ExpenseModal.vue'
import CreditCardsModal from '~/components/finance/CreditCardsModal.vue'
import FinanceSettingsModal from '~/components/finance/FinanceSettingsModal.vue'
import DebtorModal from '~/components/finance/DebtorModal.vue'
import FuturePurchaseModal from '~/components/finance/FuturePurchaseModal.vue'
import EmergencyFundModal from '~/components/finance/EmergencyFundModal.vue'
import ProfileModal from '~/components/talenthub/ProfileModal.vue'
import ToastContainer from '~/components/ToastContainer.vue'
import type { DebtorAccount } from '~/stores/receipts'

definePageMeta({
  layout: false
})

const financeStore = useFinanceStore()
const receiptStore = useReceiptStore()
const profilesStore = useProfilesStore()

const filtroVisao = ref<'geral' | 'carteiras'>('geral')

const {
  isIncomeModalOpen, incomeToEdit,
  isExpenseModalOpen, expenseToEdit,
  isCardsModalOpen, isSettingsModalOpen,
  isPurchaseModalOpen, purchaseToEdit,
  isEmergencyModalOpen,
  abrirNovaRenda, abrirEditarRenda,
  abrirNovaDespesa, abrirEditarDespesa,
  abrirNovaCompra, abrirEditarCompra
} = useFinanceModals()

const isProfileModalOpen = ref(false)
const profileToEdit = ref<Profile | null>(null)

const isDebtorModalOpen = ref(false)
const debtorToEdit = ref<DebtorAccount | null>(null)

function abrirNovoDevedor() {
  debtorToEdit.value = null
  isDebtorModalOpen.value = true
}

function abrirEditarDevedor(debtor: DebtorAccount) {
  debtorToEdit.value = debtor
  isDebtorModalOpen.value = true
}

function openProfileModalEdit() {
  if (profilesStore.activeProfile) {
    profileToEdit.value = profilesStore.activeProfile
    isProfileModalOpen.value = true
  }
}

function onProfileSaved(profile: Profile) {
  profilesStore.setActiveProfile(profile)
}

async function onFinanceDataChanged() {
  await financeStore.fetchSummaryOnly()
}

onMounted(async () => {
  await financeStore.syncAndFetch()
  await Promise.all([
    financeStore.fetchConfig(),
    financeStore.fetchCategories(),
    receiptStore.fetchDebtors(),
    profilesStore.fetchProfiles()
  ])
})
</script>

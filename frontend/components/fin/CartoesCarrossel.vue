<template>
  <FinUiPainel
    titulo="Meus cartões"
    :subtitulo="cartoes.length > 1 ? `${indice + 1} de ${cartoes.length} cadastrados` : ''"
  >
    <template #acoes>
      <div v-if="cartoes.length > 1" class="flex items-center gap-1">
        <button
          type="button"
          class="btn-icone w-7 h-7"
          aria-label="Cartão anterior"
          @click="anterior"
        >
          <ChevronLeft class="w-4 h-4" />
        </button>
        <button
          type="button"
          class="btn-icone w-7 h-7"
          aria-label="Próximo cartão"
          @click="proximo"
        >
          <ChevronRight class="w-4 h-4" />
        </button>
      </div>
      <NuxtLink to="/financeiro/cartoes" class="text-sm text-brand hover:underline">Ver todos</NuxtLink>
    </template>

    <div v-if="carregando && !cartoes.length" class="text-sm text-slate-500 py-8 text-center">Carregando…</div>

    <div
      v-else-if="atual"
      class="space-y-3"
      @mouseenter="pausado = true"
      @mouseleave="pausado = false"
      @focusin="pausado = true"
      @focusout="pausado = false"
    >
      <div class="overflow-hidden rounded-[28px]">
        <Transition :name="direcao === 'prev' ? 'cartao-prev' : 'cartao-next'" mode="out-in">
          <div :key="atual.id">
            <FinCartaoCarteira
              :cartao="atual"
              acabamento="clean"
              :label-cta="faturaAtual ? 'Editar fatura' : 'Lançar fatura'"
              @editar="abrirEdicao"
              @acao-principal="abrirFatura"
            />
          </div>
        </Transition>
      </div>

      <!-- Resumo da fatura do cartão exibido -->
      <div class="flex items-center justify-between gap-3 rounded-lg bg-slate-50 border border-slate-200 px-3 py-2">
        <template v-if="faturaAtual">
          <div class="min-w-0">
            <p class="text-[11px] text-slate-500">Fatura de {{ mesCurto(mes) }}</p>
            <div class="flex items-center gap-2">
              <FinUiValor :centavos="faturaAtual.valorCentavos" class="text-sm font-semibold text-slate-900" />
              <span
                class="etiqueta"
                :class="faturaAtual.paga ? 'bg-emerald-50 text-emerald-700' : 'bg-amber-50 text-amber-700'"
              >
                {{ faturaAtual.paga ? 'Paga' : (faturaAtual.dataVencimento ? textoVencimento(faturaAtual.dataVencimento) : 'Em aberto') }}
              </span>
            </div>
          </div>
          <button
            type="button"
            class="btn-sec h-7 px-2.5 text-xs shrink-0"
            @click="alternarPaga"
          >
            {{ faturaAtual.paga ? 'Reabrir' : 'Paguei' }}
          </button>
        </template>
        <template v-else>
          <p class="text-xs text-slate-500">Sem fatura lançada em {{ mesCurto(mes) }}.</p>
          <button type="button" class="text-xs font-medium text-brand hover:underline shrink-0" @click="abrirFatura">
            Lançar
          </button>
        </template>
      </div>

      <!-- Indicadores do carrossel -->
      <div v-if="cartoes.length > 1" class="flex items-center justify-center gap-1.5 pt-0.5">
        <button
          v-for="(c, i) in cartoes"
          :key="c.id"
          type="button"
          class="h-1.5 rounded-full transition-all"
          :class="i === indice ? 'w-5 bg-brand' : 'w-1.5 bg-slate-300 hover:bg-slate-400'"
          :aria-label="`Mostrar cartão ${c.nome}`"
          :aria-current="i === indice ? 'true' : undefined"
          @click="irPara(i)"
        />
      </div>
    </div>

    <FinUiVazio v-else titulo="Nenhum cartão cadastrado" texto="Cadastre um cartão para acompanhar limites e faturas.">
      <button type="button" class="btn" @click="novoCartao"><Plus class="w-4 h-4" /> Cadastrar cartão</button>
    </FinUiVazio>
  </FinUiPainel>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ChevronLeft, ChevronRight, Plus } from 'lucide-vue-next'
import { useFinanceStore, type CreditCard } from '~/stores/finance'
import { useFinUI } from '~/composables/useFinUI'
import { useToast } from '~/composables/useToast'
import { mesCurto, textoVencimento } from '~/utils/datas'

const props = withDefaults(defineProps<{
  cartoes: CreditCard[]
  mes: string
  carregando?: boolean
}>(), {
  carregando: false
})

const emit = defineEmits<{ (e: 'atualizado'): void }>()

const fin = useFinanceStore()
const ui = useFinUI()
const toast = useToast()

const indice = ref(0)
const direcao = ref<'next' | 'prev'>('next')
const pausado = ref(false)
let timer: ReturnType<typeof setInterval> | null = null

const atual = computed(() => props.cartoes[indice.value] || null)
const faturaAtual = computed(() => atual.value?.invoices?.[0] || null)

function proximo() {
  if (props.cartoes.length <= 1) return
  direcao.value = 'next'
  indice.value = (indice.value + 1) % props.cartoes.length
}

function anterior() {
  if (props.cartoes.length <= 1) return
  direcao.value = 'prev'
  indice.value = (indice.value - 1 + props.cartoes.length) % props.cartoes.length
}

function irPara(i: number) {
  if (i === indice.value || i < 0 || i >= props.cartoes.length) return
  direcao.value = i > indice.value ? 'next' : 'prev'
  indice.value = i
}

function novoCartao() {
  ui.abrir('cartao', { aoSalvar: () => emit('atualizado') })
}

function abrirEdicao() {
  if (!atual.value) return
  ui.abrir('cartao', { ...atual.value, aoSalvar: () => emit('atualizado') })
}

function abrirFatura() {
  if (!atual.value) return
  ui.abrir('fatura', { cartao: atual.value, fatura: faturaAtual.value, aoSalvar: () => emit('atualizado') })
}

async function alternarPaga() {
  if (!faturaAtual.value) return
  try {
    await fin.toggleInvoicePaid(faturaAtual.value.id)
    emit('atualizado')
  } catch (e: any) {
    toast.error(e?.message || 'Erro ao atualizar fatura')
  }
}

watch(() => props.cartoes.length, (len) => {
  if (len === 0 || indice.value >= len) indice.value = 0
})

onMounted(() => {
  const reduzido = typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (reduzido) return
  timer = setInterval(() => {
    if (!pausado.value && !ui.state.form && props.cartoes.length > 1) {
      proximo()
    }
  }, 5500)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<style scoped>
.cartao-next-enter-active,
.cartao-next-leave-active,
.cartao-prev-enter-active,
.cartao-prev-leave-active {
  transition: opacity 220ms cubic-bezier(0.22, 1, 0.36, 1), transform 220ms cubic-bezier(0.22, 1, 0.36, 1);
}

.cartao-next-enter-from {
  opacity: 0;
  transform: translateX(16px);
}
.cartao-next-leave-to {
  opacity: 0;
  transform: translateX(-16px);
}

.cartao-prev-enter-from {
  opacity: 0;
  transform: translateX(-16px);
}
.cartao-prev-leave-to {
  opacity: 0;
  transform: translateX(16px);
}
</style>

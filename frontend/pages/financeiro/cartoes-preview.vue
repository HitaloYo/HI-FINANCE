<template>
  <div class="min-h-screen bg-slate-50 font-ui text-slate-900">
    <!-- Barra superior fixa para testar variações ao vivo -->
    <header class="sticky top-0 z-30 bg-white border-b border-slate-200">
      <div class="max-w-6xl mx-auto px-4 lg:px-6 py-3 flex flex-wrap items-center justify-between gap-3">
        <div>
          <div class="flex items-center gap-2">
            <h1 class="text-base font-semibold text-slate-900">Preview Cartão — Modelo 2</h1>
            <span class="etiqueta bg-brand-soft text-brand">30 cores + 6 bandeiras + fallbacks</span>
          </div>
          <p class="text-xs text-slate-500 mt-0.5">
            Validação visual de contraste WCAG (<code class="font-mono">usePaletaCartao</code>) e encaixe no layout de <code class="font-mono">cartoes.vue</code>.
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <select v-model="bandeiraTeste" class="campo h-8 py-0 text-xs w-40" aria-label="Bandeira para testar nas 30 cores">
            <option v-for="b in bandeirasSelect" :key="b" :value="b">{{ b }}</option>
          </select>

          <div class="inline-flex rounded-md border border-slate-300 bg-white p-0.5">
            <button
              type="button"
              class="px-2.5 h-7 rounded text-xs font-medium transition-colors"
              :class="acabamento === 'costurado' ? 'bg-brand text-white' : 'text-slate-600 hover:text-slate-900'"
              @click="acabamento = 'costurado'"
            >
              Costurado
            </button>
            <button
              type="button"
              class="px-2.5 h-7 rounded text-xs font-medium transition-colors"
              :class="acabamento === 'clean' ? 'bg-brand text-white' : 'text-slate-600 hover:text-slate-900'"
              @click="acabamento = 'clean'"
            >
              Clean
            </button>
          </div>

          <button type="button" class="btn-sec h-8 text-xs" @click="fin.togglePrivacy()">
            {{ fin.hideSensitiveValues ? 'Mostrar valores' : 'Ocultar valores' }}
          </button>

          <NuxtLink to="/financeiro/cartoes" class="btn-sec h-8 text-xs">
            Voltar para Cartões
          </NuxtLink>
        </div>
      </div>
    </header>

    <main class="max-w-6xl mx-auto p-4 lg:p-6 space-y-10">
      <!-- Seção 1: 4 casos críticos -->
      <section class="space-y-3">
        <div>
          <h2 class="text-sm font-semibold text-slate-900">1. Os 4 casos críticos (luminância e cores escuras)</h2>
          <p class="text-xs text-slate-500">
            Âmbar, Verde Lima e Ciano alternam texto e logo para escuro; Zinco Grafite inverte a carteira/bolso para tom mais claro e adiciona borda de realce.
          </p>
        </div>

        <div class="grid gap-5 sm:grid-cols-2 xl:grid-cols-4">
          <div v-for="caso in casosCriticos" :key="caso.hex" class="space-y-2">
            <div class="flex items-center justify-between text-xs">
              <span class="font-semibold text-slate-900">{{ caso.nome }}</span>
              <span
                class="etiqueta"
                :class="caso.paleta.ehEscuro ? 'bg-slate-200 text-slate-800' : 'bg-amber-50 text-amber-800'"
              >
                {{ caso.paleta.varianteLogo }} · {{ caso.paleta.contrasteTexto }}:1
              </span>
            </div>
            <FinCartaoCarteira :cartao="caso.cartao" :acabamento="acabamento" />
          </div>
        </div>
      </section>

      <!-- Seção 2: 6 bandeiras + fallbacks -->
      <section class="space-y-3">
        <div>
          <h2 class="text-sm font-semibold text-slate-900">2. Todas as 6 bandeiras + fallbacks de strings livres</h2>
          <p class="text-xs text-slate-500">
            Inclui string vazia (caso real de cartão criado por importação OFX/CSV), bandeira desconhecida e hex inválido.
          </p>
        </div>

        <div class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          <div v-for="item in casosBandeiras" :key="item.rotulo" class="space-y-2">
            <div class="flex items-center justify-between text-xs">
              <span class="font-semibold text-slate-900">{{ item.rotulo }}</span>
              <code class="text-[11px] text-slate-500">{{ item.detalhe }}</code>
            </div>
            <FinCartaoCarteira :cartao="item.cartao" :acabamento="acabamento" />
          </div>
        </div>
      </section>

      <!-- Seção 3: Simulação de encaixe na tela cartoes.vue -->
      <section class="space-y-3">
        <div>
          <h2 class="text-sm font-semibold text-slate-900">3. Encaixe na tela real (<code class="font-mono">pages/financeiro/cartoes.vue</code>)</h2>
          <p class="text-xs text-slate-500">
            Simulação com a barra de resumo e os blocos de fatura do mês abaixo do cartão. Alterne entre <strong>Costurado</strong> e <strong>Clean</strong> no topo para comparar.
          </p>
        </div>

        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4 lg:p-6 space-y-6">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <p class="text-sm text-slate-600 max-w-2xl">
              Cadastre seus cartões e lance a fatura de cada mês. A fatura vira uma conta a pagar no vencimento e,
              quando o pagamento aparece no extrato, é marcada como paga.
            </p>
            <button type="button" class="btn">+ Cartão</button>
          </div>

          <div class="grid grid-cols-2 lg:grid-cols-3 gap-px bg-slate-200 border border-slate-200 rounded-lg overflow-hidden">
            <div class="bg-white px-4 py-3">
              <p class="text-xs text-slate-500">Faturas de dezembro</p>
              <FinUiValor :centavos="342890" class="text-base font-semibold" />
            </div>
            <div class="bg-white px-4 py-3">
              <p class="text-xs text-slate-500">Ainda a pagar</p>
              <FinUiValor :centavos="215040" class="text-base font-semibold text-rose-700" />
            </div>
            <div class="bg-white px-4 py-3 col-span-2 lg:col-span-1">
              <p class="text-xs text-slate-500">Limite somado</p>
              <FinUiValor :centavos="2650000" class="text-base font-semibold" />
            </div>
          </div>

          <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3 items-start">
            <article
              v-for="ex in exemplosTela"
              :key="ex.cartao.nome"
              class="bg-white border border-slate-200 rounded-2xl p-3 space-y-3"
            >
              <FinCartaoCarteira
                :cartao="ex.cartao"
                :acabamento="acabamento"
                :label-cta="ex.fatura ? 'Nova fatura' : 'Lançar fatura'"
              />

              <div class="px-1 pb-1">
                <template v-if="ex.fatura">
                  <div class="flex items-center justify-between gap-3">
                    <div>
                      <p class="text-xs text-slate-500">Fatura de dez</p>
                      <FinUiValor :centavos="ex.fatura.valorCentavos" class="text-lg font-semibold" />
                    </div>
                    <span
                      class="etiqueta"
                      :class="ex.fatura.paga ? 'bg-emerald-50 text-emerald-700' : 'bg-amber-50 text-amber-700'"
                    >
                      {{ ex.fatura.paga ? 'Paga' : 'Vence em 5 dias' }}
                    </span>
                  </div>
                  <p v-if="ex.fatura.arquivo" class="mt-1 text-xs text-slate-500">
                    Importada de {{ ex.fatura.arquivo }}
                  </p>
                  <div class="mt-3 flex gap-2">
                    <button type="button" class="btn-sec h-8 flex-1">
                      {{ ex.fatura.paga ? 'Marcar como não paga' : 'Paguei' }}
                    </button>
                    <button type="button" class="btn-sec h-8">Editar</button>
                  </div>
                </template>
                <div v-else class="flex items-center justify-between gap-3 py-2">
                  <p class="text-sm text-slate-500">Sem fatura lançada em dez.</p>
                </div>
              </div>
            </article>
          </div>
        </div>
      </section>

      <!-- Seção 4: Todas as 30 cores -->
      <section class="space-y-3">
        <div>
          <h2 class="text-sm font-semibold text-slate-900">4. Todas as 30 cores da <code class="font-mono">PALETA_AMPLA_CORES</code></h2>
          <p class="text-xs text-slate-500">
            Visualização completa com a bandeira selecionada no topo ({{ bandeiraTeste }}).
          </p>
        </div>

        <div class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          <div v-for="c in todasAsCores" :key="c.hex" class="space-y-2">
            <div class="flex items-center justify-between text-xs">
              <div class="flex items-center gap-2 min-w-0">
                <span class="w-3 h-3 rounded-sm border border-slate-300 shrink-0" :style="{ backgroundColor: c.hex }" />
                <span class="font-semibold text-slate-900 truncate">{{ c.nome }}</span>
                <code class="text-[11px] text-slate-500">{{ c.hex }}</code>
              </div>
              <span class="etiqueta bg-slate-200/80 text-slate-700 shrink-0">
                {{ c.paleta.varianteLogo }} · {{ c.paleta.contrasteTexto }}:1
              </span>
            </div>

            <FinCartaoCarteira :cartao="c.cartao" :acabamento="acabamento" />
          </div>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { PALETA_AMPLA_CORES } from '~/composables/useColors'
import { calcularPaletaCartao } from '~/composables/usePaletaCartao'
import { useFinanceStore } from '~/stores/finance'
import type { CartaoVisualData } from '~/components/fin/CartaoCarteira.vue'

definePageMeta({ layout: false })

const fin = useFinanceStore()
const acabamento = ref<'costurado' | 'clean'>('costurado')
const bandeirasSelect = ['Visa', 'Mastercard', 'Elo', 'American Express', 'Hipercard', 'Outra']
const bandeiraTeste = ref('Visa')

const cardBase = (overrides: Partial<CartaoVisualData>): CartaoVisualData => ({
  nome: 'Nubank',
  bandeira: bandeiraTeste.value,
  ultimosDigitos: '4829',
  limiteCentavos: 850000,
  diaFechamento: 5,
  diaVencimento: 12,
  corHex: '#820ad1',
  ...overrides
})

const casosCriticos = computed(() => {
  const alvos = [
    { hex: '#ffc52c', nome: 'Âmbar RH Destaque', titulo: 'Inter Gold', dig: '3012' },
    { hex: '#84cc16', nome: 'Verde Lima', titulo: 'C6 Carbon', dig: '9140' },
    { hex: '#06b6d4', nome: 'Ciano Tropical', titulo: 'Mercado Pago', dig: '5518' },
    { hex: '#18181b', nome: 'Zinco Grafite', titulo: 'XP Black', dig: '7701' }
  ]
  return alvos.map(a => ({
    ...a,
    paleta: calcularPaletaCartao(a.hex),
    cartao: cardBase({ nome: a.titulo, ultimosDigitos: a.dig, corHex: a.hex })
  }))
})

const casosBandeiras = computed(() => [
  { rotulo: 'Mastercard', detalhe: 'bandeira: "Mastercard"', cartao: cardBase({ nome: 'Nubank', bandeira: 'Mastercard', corHex: '#820ad1' }) },
  { rotulo: 'Visa', detalhe: 'bandeira: "Visa"', cartao: cardBase({ nome: 'Itaú Click', bandeira: 'Visa', corHex: '#e85d04' }) },
  { rotulo: 'Elo', detalhe: 'bandeira: "Elo"', cartao: cardBase({ nome: 'Bradesco Elo', bandeira: 'Elo', corHex: '#dc2626' }) },
  { rotulo: 'American Express', detalhe: 'bandeira: "American Express"', cartao: cardBase({ nome: 'Amex Green', bandeira: 'American Express', corHex: '#059669' }) },
  { rotulo: 'Hipercard', detalhe: 'bandeira: "Hipercard"', cartao: cardBase({ nome: 'Hipercard Zero', bandeira: 'Hipercard', corHex: '#fb0c06' }) },
  { rotulo: 'Outra', detalhe: 'bandeira: "Outra"', cartao: cardBase({ nome: 'Cartão Loja', bandeira: 'Outra', corHex: '#64748b' }) },
  { rotulo: 'Fallback vazio (OFX/CSV)', detalhe: 'bandeira: ""', cartao: cardBase({ nome: 'Nubank Importado', bandeira: '', corHex: '#820ad1' }) },
  { rotulo: 'Fallback desconhecida', detalhe: 'bandeira: "Diners Club"', cartao: cardBase({ nome: 'Diners Exclusive', bandeira: 'Diners Club', corHex: '#0f172a' }) },
  { rotulo: 'Fallback hex inválido', detalhe: 'corHex: "invalido"', cartao: cardBase({ nome: 'Sem Cor Válida', bandeira: 'Visa', corHex: 'invalido' }) }
])

const exemplosTela = computed(() => [
  {
    cartao: cardBase({ nome: 'Nubank', bandeira: 'Mastercard', ultimosDigitos: '4829', limiteCentavos: 850000, corHex: '#820ad1' }),
    fatura: { valorCentavos: 215040, paga: false, arquivo: 'nubank_2026-12-12.csv' }
  },
  {
    cartao: cardBase({ nome: 'Inter Gold', bandeira: 'Visa', ultimosDigitos: '3012', limiteCentavos: 600000, diaFechamento: 1, diaVencimento: 8, corHex: '#ffc52c' }),
    fatura: { valorCentavos: 127850, paga: true, arquivo: '' }
  },
  {
    cartao: cardBase({ nome: 'XP Black', bandeira: 'Visa', ultimosDigitos: '7701', limiteCentavos: 1200000, diaFechamento: 10, diaVencimento: 17, corHex: '#18181b' }),
    fatura: null
  }
])

const todasAsCores = computed(() =>
  PALETA_AMPLA_CORES.map(c => ({
    ...c,
    paleta: calcularPaletaCartao(c.hex),
    cartao: cardBase({ nome: c.nome, corHex: c.hex })
  }))
)
</script>

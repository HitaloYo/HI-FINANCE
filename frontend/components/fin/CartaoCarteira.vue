<template>
  <div
    class="relative w-full rounded-[28px] p-3 pb-2.5 overflow-hidden select-none transition-colors"
    :style="{
      backgroundColor: paleta.carteira,
      boxShadow: '0 14px 30px -12px rgba(15, 23, 42, 0.28)'
    }"
  >
    <!-- Costura externa opcional da carteira -->
    <div
      v-if="acabamento === 'costurado'"
      class="pointer-events-none absolute inset-2 rounded-[21px] border border-dashed"
      :style="{ borderColor: paleta.costura }"
    />

    <!-- Pilha de cartões saindo do bolso -->
    <div class="relative mx-auto w-[88%] pt-1">
      <!-- Aba secundária atrás para profundidade da carteira -->
      <div
        class="h-11 rounded-t-2xl px-4 pt-2 flex items-start justify-between border border-b-0"
        :style="{
          backgroundColor: paleta.cartaoSecundario,
          borderColor: 'rgba(255, 255, 255, 0.12)'
        }"
      >
        <span class="text-[10px] font-semibold tracking-wider uppercase text-white/75">Crédito</span>
        <span v-if="digitos" class="text-[11px] font-semibold tracking-wider text-white/85 tabular-nums">•••• {{ digitos }}</span>
      </div>

      <!-- Cartão principal na cor escolhida pelo usuário -->
      <div
        class="-mt-5 h-16 rounded-t-2xl px-4 pt-3 flex items-start justify-between border border-b-0 shadow-[0_-4px_12px_rgba(0,0,0,0.22)]"
        :style="{
          background: `linear-gradient(180deg, ${paleta.cartao} 0%, ${paleta.cartaoFim} 100%)`,
          borderColor: paleta.cartaoBorda,
          color: paleta.textoCartao
        }"
      >
        <div class="flex items-center gap-2.5">
          <!-- Chip EMV -->
          <svg width="22" height="16" viewBox="0 0 24 18" fill="none" aria-hidden="true">
            <rect
              x="0.75"
              y="0.75"
              width="22.5"
              height="16.5"
              rx="3.25"
              :fill="paleta.chipFundo"
              :stroke="paleta.chipLinha"
              stroke-width="1"
            />
            <path d="M8 1V17M16 1V17M1 9H8M16 9H23" :stroke="paleta.chipLinha" stroke-width="1" />
          </svg>
          <span v-if="digitos" class="text-xs font-bold tracking-wider tabular-nums">•••• {{ digitos }}</span>
        </div>

        <FinCartaoBandeira :bandeira="cartao.bandeira" :variante="paleta.varianteLogo" />
      </div>
    </div>

    <!-- Bolso frontal sobreposto aos cartões -->
    <div class="relative -mt-6">
      <svg
        class="pointer-events-none absolute inset-0 w-full h-full"
        viewBox="0 0 340 236"
        preserveAspectRatio="none"
        fill="none"
        aria-hidden="true"
      >
        <path
          d="M0 12C0 5.37258 5.37258 0 12 0H76C84 0 90 2 96 7C102 12 108 14 116 14H224C232 14 238 12 244 7C250 2 256 0 264 0H328C334.627 0 340 5.37258 340 12V208C340 223.464 327.464 236 312 236H28C12.536 236 0 223.464 0 208V12Z"
          :fill="paleta.bolso"
          stroke="rgba(255,255,255,0.10)"
          stroke-width="1"
        />
        <path
          v-if="acabamento === 'costurado'"
          d="M8 14C8 10.6863 10.6863 8 14 8H75C81 8 86 9.5 91 14C96 18.5 103 21 114 21H226C237 21 244 18.5 249 14C254 9.5 259 8 265 8H326C329.314 8 332 10.6863 332 14V206C332 218.15 322.15 228 310 228H30C17.8503 228 8 218.15 8 206V14Z"
          :stroke="paleta.costura"
          stroke-width="1"
          stroke-dasharray="3 4"
        />
        <circle cx="162" cy="24" r="1.5" fill="rgba(255,255,255,0.42)" />
        <circle cx="170" cy="24" r="1.5" fill="rgba(255,255,255,0.42)" />
        <circle cx="178" cy="24" r="1.5" fill="rgba(255,255,255,0.42)" />
      </svg>

      <div class="relative px-5 pt-9 pb-4 flex flex-col gap-5">
        <!-- Nome, bandeira e botão editar -->
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <h3 class="text-lg font-semibold text-white tracking-tight truncate">{{ cartao.nome }}</h3>
            <p class="text-xs text-white/60 truncate">{{ subtituloBandeira }}</p>
          </div>
          <button
            v-if="!ocultarAcoes"
            type="button"
            class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-[11px] font-medium text-white/90 bg-white/10 border border-white/10 hover:bg-white/15 transition-colors shrink-0"
            :aria-label="`Editar ${cartao.nome}`"
            @click="$emit('editar')"
          >
            <span>Editar</span>
            <Pencil class="w-3 h-3" />
          </button>
        </div>

        <!-- Limite com centavos suavizados e respeito ao modo ocultar valores -->
        <div>
          <p class="text-xs text-white/60">Limite do cartão</p>
          <p class="text-2xl sm:text-[26px] font-semibold text-white tracking-tight tabular-nums leading-tight mt-0.5">
            <FinUiValor v-if="fin.hideSensitiveValues" :centavos="cartao.limiteCentavos" />
            <template v-else>
              <span>{{ limitePartes.inteiro }}</span>
              <span class="font-medium text-white/45">{{ limitePartes.centavos }}</span>
            </template>
          </p>
        </div>

        <!-- Fechamento, vencimento e CTA principal -->
        <div class="pt-3 border-t border-white/10 flex items-center justify-between gap-2">
          <div class="flex items-center gap-1.5 flex-wrap">
            <span class="px-2 py-1 rounded-md bg-white/10 text-[11px] font-medium text-white/90 tabular-nums">
              Fecha {{ diaPad(cartao.diaFechamento) }}
            </span>
            <span class="px-2 py-1 rounded-md bg-white/10 text-[11px] font-medium text-white/90 tabular-nums">
              Vence {{ diaPad(cartao.diaVencimento) }}
            </span>
          </div>

          <button
            v-if="!ocultarAcoes"
            type="button"
            class="px-3 py-1.5 rounded-lg bg-white text-slate-950 text-xs font-semibold hover:bg-slate-100 transition-colors shrink-0"
            @click="$emit('acao-principal')"
          >
            {{ labelCta }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Pencil } from 'lucide-vue-next'
import { useFinanceStore } from '~/stores/finance'
import { formatBRL } from '~/composables/useFormat'
import { usePaletaCartao } from '~/composables/usePaletaCartao'

export interface CartaoVisualData {
  id?: number
  nome: string
  bandeira?: string | null
  ultimosDigitos?: string | null
  limiteCentavos: number
  diaFechamento: number
  diaVencimento: number
  corHex?: string | null
}

const props = withDefaults(defineProps<{
  cartao: CartaoVisualData
  acabamento?: 'costurado' | 'clean'
  ocultarAcoes?: boolean
  labelCta?: string
}>(), {
  acabamento: 'clean',
  ocultarAcoes: false,
  labelCta: 'Lançar fatura'
})

defineEmits<{
  (e: 'editar'): void
  (e: 'acao-principal'): void
}>()

const fin = useFinanceStore()
const paleta = computed(() => usePaletaCartao(props.cartao.corHex))
const digitos = computed(() => (props.cartao.ultimosDigitos ?? '').trim().slice(-4))

const subtituloBandeira = computed(() => {
  const b = (props.cartao.bandeira ?? '').trim()
  return [b, digitos.value ? `final ${digitos.value}` : ''].filter(Boolean).join(' · ') || 'Cartão de crédito'
})

const limitePartes = computed(() => {
  const formatado = formatBRL(props.cartao.limiteCentavos)
  const idx = formatado.lastIndexOf(',')
  if (idx === -1) return { inteiro: formatado, centavos: '' }
  return { inteiro: formatado.slice(0, idx), centavos: formatado.slice(idx) }
})

const diaPad = (n: number) => String(n || 1).padStart(2, '0')
</script>

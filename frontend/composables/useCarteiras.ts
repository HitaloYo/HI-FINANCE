import { computed } from 'vue'
import { useFinanceStore } from '~/stores/finance'

/** Carteiras disponíveis conforme os ajustes (VA/VR/VT podem ser desativados). */
export function useCarteiras() {
  const store = useFinanceStore()
  const carteiras = computed(() => {
    const l = [{ valor: 'Livre', nome: 'Conta / dinheiro' }]
    if (store.config.ativaVA) l.push({ valor: 'VA', nome: 'Vale-alimentação' })
    if (store.config.ativaVR) l.push({ valor: 'VR', nome: 'Vale-refeição' })
    if (store.config.ativaVT) l.push({ valor: 'VT', nome: 'Vale-transporte' })
    return l
  })
  const origensRenda = computed(() => {
    const l = [{ valor: 'Salario', nome: 'Salário' }, { valor: 'Extra', nome: 'Entrada extra' }]
    if (store.config.ativaVA) l.push({ valor: 'VA', nome: 'Vale-alimentação' })
    if (store.config.ativaVR) l.push({ valor: 'VR', nome: 'Vale-refeição' })
    if (store.config.ativaVT) l.push({ valor: 'VT', nome: 'Vale-transporte' })
    return l
  })
  function nomeCarteira(v: string) {
    return ({ Livre: 'Conta', VA: 'VA', VR: 'VR', VT: 'VT', Salario: 'Salário', Extra: 'Extra' } as Record<string, string>)[v] || v
  }
  return { carteiras, origensRenda, nomeCarteira }
}

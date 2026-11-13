import { reactive } from 'vue'

export type FormName =
  | 'receita' | 'despesa' | 'compra' | 'cartao' | 'fatura'
  | 'meta' | 'aporte' | 'devedor' | 'reserva'

interface ConfirmState {
  open: boolean
  titulo: string
  mensagem: string
  confirmar: string
  perigo: boolean
  resolve: ((ok: boolean) => void) | null
}

// Estado global único: qualquer página pode abrir um formulário ou pedir confirmação.
const state = reactive({
  form: null as FormName | null,
  payload: null as any,
  confirm: { open: false, titulo: '', mensagem: '', confirmar: 'Confirmar', perigo: false, resolve: null } as ConfirmState
})

export function useFinUI() {
  function abrir(form: FormName, payload: any = null) {
    state.payload = payload
    state.form = form
  }
  function fechar() {
    state.form = null
    state.payload = null
  }
  function confirmar(opts: { titulo: string; mensagem?: string; confirmar?: string; perigo?: boolean }) {
    return new Promise<boolean>((resolve) => {
      Object.assign(state.confirm, {
        open: true,
        titulo: opts.titulo,
        mensagem: opts.mensagem || '',
        confirmar: opts.confirmar || 'Confirmar',
        perigo: opts.perigo ?? false,
        resolve
      })
    })
  }
  function responder(ok: boolean) {
    state.confirm.resolve?.(ok)
    state.confirm.open = false
    state.confirm.resolve = null
  }
  return { state, abrir, fechar, confirmar, responder }
}

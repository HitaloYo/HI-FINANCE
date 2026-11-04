import { ref } from 'vue'

export interface Toast {
  id: string
  type: 'success' | 'error' | 'info'
  message: string
}

const toasts = ref<Toast[]>([])

export function useToast() {
  function show(message: string, type: 'success' | 'error' | 'info' = 'info', durationMs = 3500) {
    const id = Math.random().toString(36).substring(2, 9)
    toasts.value.push({ id, type, message })

    setTimeout(() => {
      remove(id)
    }, durationMs)
  }

  function success(message: string) {
    show(message, 'success')
  }

  function error(message: string) {
    show(message, 'error', 4500)
  }

  function info(message: string) {
    show(message, 'info')
  }

  function remove(id: string) {
    toasts.value = toasts.value.filter(t => t.id !== id)
  }

  return {
    toasts,
    show,
    success,
    error,
    info,
    remove
  }
}

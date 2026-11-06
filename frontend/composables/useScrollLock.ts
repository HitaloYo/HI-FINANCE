import { watch, onBeforeUnmount, type Ref } from 'vue'

let activeModalsCount = 0

export function useScrollLock(isOpen: Ref<boolean> | (() => boolean)) {
  if (import.meta.server) return

  const getter = typeof isOpen === 'function' ? isOpen : () => isOpen.value
  let wasLocked = false

  function lock() {
    if (wasLocked) return
    activeModalsCount++
    wasLocked = true
    document.body.style.overflow = 'hidden'
  }

  function unlock() {
    if (!wasLocked) return
    activeModalsCount = Math.max(0, activeModalsCount - 1)
    wasLocked = false
    if (activeModalsCount === 0) {
      document.body.style.overflow = ''
    }
  }

  watch(getter, (open) => {
    if (open) {
      lock()
    } else {
      unlock()
    }
  }, { immediate: true })

  onBeforeUnmount(() => {
    unlock()
  })
}

import { defineStore } from 'pinia'

export interface Task {
  id: number
  titulo: string
  concluida: boolean
  createdAt?: string
}

export const useTasksStore = defineStore('tasks', {
  state: () => ({
    tasks: [] as Task[],
    loading: false,
    isPanelOpen: false
  }),

  actions: {
    async fetchTasks() {
      const api = useApi()
      this.loading = true
      try {
        const data = await api.get<Task[]>('/api/tasks')
        this.tasks = data || []
      } finally {
        this.loading = false
      }
    },

    async createTask(titulo: string) {
      if (!titulo.trim()) return
      const api = useApi()
      const nova = await api.post<Task>('/api/tasks', { titulo })
      this.tasks.unshift(nova)
      return nova
    },

    async toggleTask(id: number) {
      const api = useApi()
      // Atualização otimista
      const item = this.tasks.find(t => t.id === id)
      if (item) item.concluida = !item.concluida

      try {
        await api.patch(`/api/tasks/${id}/toggle`)
      } catch (e) {
        // Reverte em caso de erro
        if (item) item.concluida = !item.concluida
        throw e
      }
    },

    async deleteTask(id: number) {
      const api = useApi()
      this.tasks = this.tasks.filter(t => t.id !== id)
      await api.del(`/api/tasks/${id}`)
    },

    openPanel() {
      this.isPanelOpen = true
    },

    closePanel() {
      this.isPanelOpen = false
    },

    togglePanel() {
      this.isPanelOpen = !this.isPanelOpen
    }
  }
})

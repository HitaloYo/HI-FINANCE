import { defineStore } from 'pinia'

export interface Profile {
  id: number
  nomeCompleto: string
  email: string
  telefone: string
  linkedIn: string
  gitHub: string
  cidade: string
  fotoUrl: string
  createdAt?: string
  updatedAt?: string
}

export const useProfilesStore = defineStore('profiles', {
  state: () => ({
    profiles: [] as Profile[],
    activeProfile: null as Profile | null,
    loading: false
  }),

  actions: {
    async fetchProfiles() {
      const api = useApi()
      this.loading = true
      try {
        const data = await api.get<Profile[]>('/api/profiles')
        this.profiles = data || []
        // Se ainda não tiver ativo ou se o ativo foi removido, seleciona o primeiro
        if (!this.activeProfile && this.profiles.length > 0) {
          this.activeProfile = this.profiles[0]
        } else if (this.activeProfile) {
          const found = this.profiles.find(p => p.id === this.activeProfile!.id)
          this.activeProfile = found || (this.profiles.length > 0 ? this.profiles[0] : null)
        }
      } finally {
        this.loading = false
      }
    },

    setActiveProfile(profile: Profile) {
      this.activeProfile = profile
    },

    async createProfile(formData: FormData) {
      const api = useApi()
      const novo = await api.post<Profile>('/api/profiles', formData)
      this.profiles.unshift(novo)
      this.activeProfile = novo
      return novo
    },

    async updateProfile(id: number, formData: FormData) {
      const api = useApi()
      const atualizado = await api.put<Profile>(`/api/profiles/${id}`, formData)
      const index = this.profiles.findIndex(p => p.id === id)
      if (index !== -1) {
        this.profiles[index] = atualizado
      }
      if (this.activeProfile?.id === id) {
        this.activeProfile = atualizado
      }
      return atualizado
    },

    async deleteProfile(id: number) {
      const api = useApi()
      await api.del(`/api/profiles/${id}`)
      this.profiles = this.profiles.filter(p => p.id !== id)
      if (this.activeProfile?.id === id) {
        this.activeProfile = this.profiles.length > 0 ? this.profiles[0] : null
      }
    }
  }
})

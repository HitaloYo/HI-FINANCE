import { defineStore } from 'pinia'

export interface Education {
  id?: number
  resumeId?: number
  instituicao: string
  curso: string
  nivel: 'Tecnico' | 'Superior' | 'PosGraduacao' | string
  dataInicio: string
  dataConclusaoOuPrevisao: string
  emAndamento: boolean
}

export interface Experience {
  id?: number
  resumeId?: number
  empresa: string
  cargo: string
  dataInicio: string
  dataFim: string
  atual: boolean
  descricaoAtividades: string
}

export interface Skill {
  id?: number
  resumeId?: number
  nome: string
  tipo: 'HardSkill' | 'SoftSkill' | string
  nivel: 'Basico' | 'Intermediario' | 'Avancado' | string
}

export interface Resume {
  id: number
  profileId: number
  tituloCurriculo: string
  resumoProfissional: string
  createdAt?: string
  updatedAt?: string
  educations?: Education[]
  experiences?: Experience[]
  skills?: Skill[]
}

export const useResumesStore = defineStore('resumes', {
  state: () => ({
    resumes: [] as Resume[],
    activeResume: null as Resume | null,
    loading: false
  }),

  actions: {
    async fetchByProfile(profileId: number) {
      if (!profileId) return
      const api = useApi()
      this.loading = true
      try {
        const data = await api.get<Resume[]>(`/api/resumes/profile/${profileId}`)
        this.resumes = data || []
      } finally {
        this.loading = false
      }
    },

    async getResume(id: number) {
      const api = useApi()
      this.loading = true
      try {
        const data = await api.get<Resume>(`/api/resumes/${id}`)
        this.activeResume = data
        return data
      } finally {
        this.loading = false
      }
    },

    async createResume(data: Partial<Resume>) {
      const api = useApi()
      const novo = await api.post<Resume>('/api/resumes', data)
      this.resumes.unshift(novo)
      return novo
    },

    async updateResume(id: number, data: Partial<Resume>) {
      const api = useApi()
      const atualizado = await api.put<Resume>(`/api/resumes/${id}`, data)
      const index = this.resumes.findIndex(r => r.id === id)
      if (index !== -1) {
        this.resumes[index] = atualizado
      }
      if (this.activeResume?.id === id) {
        this.activeResume = atualizado
      }
      return atualizado
    },

    async deleteResume(id: number) {
      const api = useApi()
      await api.del(`/api/resumes/${id}`)
      this.resumes = this.resumes.filter(r => r.id !== id)
      if (this.activeResume?.id === id) {
        this.activeResume = null
      }
    },

    getExportPdfUrl(id: number) {
      const api = useApi()
      return `${api.apiBase}/api/resumes/${id}/export/pdf`
    },

    getExportDocxUrl(id: number) {
      const api = useApi()
      return `${api.apiBase}/api/resumes/${id}/export/docx`
    }
  }
})

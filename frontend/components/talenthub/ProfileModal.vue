<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="closeModal" />

    <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-lg p-6 overflow-hidden z-10 animate-in fade-in zoom-in-95 duration-200">
      <div class="flex items-center justify-between pb-4 border-b border-slate-100">
        <h3 class="text-xl font-bold text-color4">
          {{ isEditing ? 'Editar Perfil' : 'Novo Perfil de Candidato' }}
        </h3>
        <button
          @click="closeModal"
          class="p-1.5 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition"
          aria-label="Fechar"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <form @submit.prevent="handleSubmit" class="mt-4 space-y-4">
        <!-- Preview e Upload de Foto -->
        <div class="flex items-center gap-4">
          <div class="relative w-20 h-20 rounded-2xl bg-color1 flex items-center justify-center overflow-hidden border border-slate-200 group">
            <img
              v-if="fotoPreview"
              :src="fotoPreview"
              alt="Foto do perfil"
              class="w-full h-full object-cover"
            />
            <User v-else class="w-8 h-8 text-slate-400" />

            <label
              class="absolute inset-0 bg-color4/60 text-white flex flex-col items-center justify-center opacity-0 group-hover:opacity-100 transition cursor-pointer"
            >
              <Camera class="w-5 h-5" />
              <span class="text-[10px] font-semibold mt-1">Alterar</span>
              <input type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="handleFileChange" />
            </label>
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Foto de Perfil</label>
            <p class="text-xs text-slate-500">JPG, PNG ou WebP (máx. 5MB)</p>
            <label
              class="mt-2 inline-block px-3 py-1 bg-color1 hover:bg-slate-200 text-color4 text-xs font-semibold rounded-full cursor-pointer transition"
            >
              Escolher imagem
              <input type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="handleFileChange" />
            </label>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="sm:col-span-2">
            <label class="block text-xs font-semibold text-color4 mb-1">Nome Completo *</label>
            <input
              v-model="form.nomeCompleto"
              type="text"
              required
              placeholder="Ex: Ana Clara Silva"
              class="w-full bg-color1/60 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none transition"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">E-mail *</label>
            <input
              v-model="form.email"
              type="email"
              required
              placeholder="ana@email.com"
              class="w-full bg-color1/60 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none transition"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Telefone / Celular</label>
            <input
              v-model="form.telefone"
              type="text"
              placeholder="(11) 98888-7777"
              class="w-full bg-color1/60 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none transition"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Cidade - UF</label>
            <input
              v-model="form.cidade"
              type="text"
              placeholder="São Paulo - SP"
              class="w-full bg-color1/60 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none transition"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">LinkedIn</label>
            <input
              v-model="form.linkedIn"
              type="text"
              placeholder="linkedin.com/in/usuario"
              class="w-full bg-color1/60 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none transition"
            />
          </div>

          <div class="sm:col-span-2">
            <label class="block text-xs font-semibold text-color4 mb-1">GitHub</label>
            <input
              v-model="form.gitHub"
              type="text"
              placeholder="github.com/usuario"
              class="w-full bg-color1/60 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none transition"
            />
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="closeModal"
            class="px-4 py-2 rounded-full text-sm font-semibold text-slate-500 hover:bg-color1 transition"
          >
            Cancelar
          </button>
          <button
            type="submit"
            :disabled="salvando"
            class="px-6 py-2 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-sm font-bold shadow transition active:scale-95 disabled:opacity-50"
          >
            {{ salvando ? 'Salvando...' : 'Salvar Perfil' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { X, User, Camera } from 'lucide-vue-next'
import { useProfilesStore, type Profile } from '~/stores/profiles'
import { useToast } from '~/composables/useToast'
import { useApi } from '~/composables/useApi'
import { useScrollLock } from '~/composables/useScrollLock'

const props = defineProps<{
  isOpen: boolean
  profileToEdit?: Profile | null
}>()

useScrollLock(() => props.isOpen)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved', profile: Profile): void
}>()

const profilesStore = useProfilesStore()
const toast = useToast()
const api = useApi()

const isEditing = ref(false)
const salvando = ref(false)
const fotoArquivo = ref<File | null>(null)
const fotoPreview = ref('')

const form = reactive({
  nomeCompleto: '',
  email: '',
  telefone: '',
  cidade: '',
  linkedIn: '',
  gitHub: ''
})

watch(() => props.isOpen, (open) => {
  if (open) {
    if (props.profileToEdit) {
      isEditing.value = true
      form.nomeCompleto = props.profileToEdit.nomeCompleto
      form.email = props.profileToEdit.email
      form.telefone = props.profileToEdit.telefone || ''
      form.cidade = props.profileToEdit.cidade || ''
      form.linkedIn = props.profileToEdit.linkedIn || ''
      form.gitHub = props.profileToEdit.gitHub || ''
      fotoPreview.value = api.getFileUrl(props.profileToEdit.fotoUrl)
    } else {
      isEditing.value = false
      form.nomeCompleto = ''
      form.email = ''
      form.telefone = ''
      form.cidade = ''
      form.linkedIn = ''
      form.gitHub = ''
      fotoPreview.value = ''
    }
    fotoArquivo.value = null
  }
})

function handleFileChange(e: Event) {
  const target = e.target as HTMLInputElement
  if (target.files && target.files[0]) {
    const file = target.files[0]
    fotoArquivo.value = file
    fotoPreview.value = URL.createObjectURL(file)
  }
}

function closeModal() {
  emit('close')
}

async function handleSubmit() {
  if (!form.nomeCompleto || !form.email) {
    toast.error('Preencha os campos obrigatórios')
    return
  }

  salvando.value = true
  const formData = new FormData()
  formData.append('nomeCompleto', form.nomeCompleto)
  formData.append('email', form.email)
  formData.append('telefone', form.telefone)
  formData.append('cidade', form.cidade)
  formData.append('linkedIn', form.linkedIn)
  formData.append('gitHub', form.gitHub)
  if (fotoArquivo.value) {
    formData.append('foto', fotoArquivo.value)
  }

  try {
    let saved: Profile
    if (isEditing.value && props.profileToEdit) {
      saved = await profilesStore.updateProfile(props.profileToEdit.id, formData)
      toast.success('Perfil atualizado com sucesso!')
    } else {
      saved = await profilesStore.createProfile(formData)
      toast.success('Perfil criado com sucesso!')
    }
    emit('saved', saved)
    closeModal()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar perfil')
  } finally {
    salvando.value = false
  }
}
</script>

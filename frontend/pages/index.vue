<template>
  <div class="space-y-6">
    <!-- Card Bento de Destaque do Perfil Ativo -->
    <div v-if="profilesStore.activeProfile" class="bg-surface rounded-3xl p-6 sm:p-8 border border-slate-200/80 shadow-bento flex flex-col md:flex-row items-center justify-between gap-6">
      <div class="flex flex-col sm:flex-row items-center gap-5 text-center sm:text-left">
        <div class="w-24 h-24 rounded-3xl bg-color5 border-4 border-white shadow-md overflow-hidden flex items-center justify-center text-color4 text-2xl font-black flex-shrink-0">
          <img
            v-if="profilesStore.activeProfile.fotoUrl"
            :src="api.getFileUrl(profilesStore.activeProfile.fotoUrl)"
            alt="Foto"
            class="w-full h-full object-cover"
          />
          <span v-else>{{ profilesStore.activeProfile.nomeCompleto.substring(0, 2).toUpperCase() }}</span>
        </div>

        <div class="space-y-1">
          <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-color1 text-color4 text-xs font-bold">
            <span class="w-2 h-2 rounded-full bg-emerald-500" />
            Perfil Selecionado
          </div>
          <h2 class="text-2xl sm:text-3xl font-extrabold text-color4">
            {{ profilesStore.activeProfile.nomeCompleto }}
          </h2>
          <div class="flex flex-wrap items-center justify-center sm:justify-start gap-x-4 gap-y-1 text-xs text-slate-500 font-medium">
            <span v-if="profilesStore.activeProfile.email" class="flex items-center gap-1">
              <Mail class="w-3.5 h-3.5 text-slate-400" /> {{ profilesStore.activeProfile.email }}
            </span>
            <span v-if="profilesStore.activeProfile.telefone" class="flex items-center gap-1">
              <Phone class="w-3.5 h-3.5 text-slate-400" /> {{ profilesStore.activeProfile.telefone }}
            </span>
            <span v-if="profilesStore.activeProfile.cidade" class="flex items-center gap-1">
              <MapPin class="w-3.5 h-3.5 text-slate-400" /> {{ profilesStore.activeProfile.cidade }}
            </span>
          </div>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button
          @click="openEditProfileModal"
          class="px-4 py-2.5 rounded-full bg-color1 hover:bg-slate-200 text-color4 font-bold text-xs shadow-sm transition flex items-center gap-1.5 active:scale-95"
          title="Editar dados do perfil"
        >
          <Edit3 class="w-4 h-4" />
          <span>Editar Perfil</span>
        </button>

        <button
          @click="openNewResumeModal"
          class="px-5 py-2.5 rounded-full bg-color2 hover:bg-amber-400 text-color4 font-bold text-xs shadow-md transition flex items-center gap-2 active:scale-95"
        >
          <PlusCircle class="w-4 h-4" />
          <span>Novo Currículo</span>
        </button>

        <button
          v-if="profilesStore.profiles.length > 1"
          @click="confirmDeleteProfile"
          class="p-2.5 rounded-full text-slate-400 hover:text-color3 hover:bg-red-50 transition"
          title="Excluir este perfil"
          aria-label="Excluir este perfil"
        >
          <Trash2 class="w-4 h-4" />
        </button>
      </div>
    </div>

    <!-- Se Nenhum Perfil Cadastrado -->
    <div v-else-if="!profilesStore.loading" class="bg-surface rounded-3xl p-12 text-center border border-slate-200/80 shadow-bento space-y-4">
      <div class="w-16 h-16 rounded-full bg-color1 text-slate-400 flex items-center justify-center mx-auto">
        <UserPlus class="w-8 h-8" />
      </div>
      <h3 class="text-xl font-bold text-color4">Nenhum perfil de candidato encontrado</h3>
      <p class="text-xs text-slate-500 max-w-md mx-auto">
        Crie seu primeiro perfil profissional para cadastrar e gerenciar múltiplos currículos.
      </p>
    </div>

    <!-- Seção de Currículos em Bento Grid -->
    <div v-if="profilesStore.activeProfile">
      <div class="flex items-center justify-between mb-4 px-1">
        <div>
          <h3 class="text-lg font-extrabold text-color4">Currículos Cadastrados</h3>
          <p class="text-xs text-slate-500">
            {{ resumesStore.resumes.length }} currículo(s) disponível(is) para exportação
          </p>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="resumesStore.loading" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div v-for="i in 3" :key="i" class="h-64 rounded-3xl bg-surface/50 border border-slate-200 animate-pulse" />
      </div>

      <!-- Grid de Currículos -->
      <div v-else-if="resumesStore.resumes.length > 0" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <ResumeCard
          v-for="resume in resumesStore.resumes"
          :key="resume.id"
          :resume="resume"
          @edit="openEditResumeModal"
          @delete="handleDeleteResume"
        />
      </div>

      <!-- Empty State de Currículos -->
      <div v-else class="bg-surface rounded-3xl p-10 text-center border border-slate-200/80 shadow-bento">
        <div class="w-14 h-14 rounded-2xl bg-color1 text-slate-400 flex items-center justify-center mx-auto mb-3">
          <FileText class="w-7 h-7" />
        </div>
        <h4 class="text-base font-bold text-color4">Nenhum currículo cadastrado neste perfil</h4>
        <p class="text-xs text-slate-500 mt-1 mb-4">
          Crie seu primeiro modelo de currículo customizado para exportar em PDF ou DOCX.
        </p>
        <button
          @click="openNewResumeModal"
          class="px-5 py-2.5 rounded-full bg-color2 hover:bg-amber-400 text-color4 text-xs font-bold shadow-sm transition active:scale-95"
        >
          Criar Primeiro Currículo
        </button>
      </div>
    </div>

    <!-- Modal de Edição/Criação de Currículo -->
    <ResumeEditorModal
      v-if="profilesStore.activeProfile"
      :is-open="isResumeModalOpen"
      :profile-id="profilesStore.activeProfile.id"
      :resume-to-edit="resumeToEdit"
      @close="isResumeModalOpen = false"
      @saved="onSaveResume"
    />

    <!-- Modal de Edição de Perfil -->
    <ProfileModal
      :is-open="isProfileModalOpen"
      :profile-to-edit="profilesStore.activeProfile"
      @close="isProfileModalOpen = false"
      @saved="onSaveProfile"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { Mail, Phone, MapPin, PlusCircle, UserPlus, FileText, Edit3, Trash2 } from 'lucide-vue-next'
import { useProfilesStore } from '~/stores/profiles'
import { useResumesStore, type Resume } from '~/stores/resumes'
import { useToast } from '~/composables/useToast'
import { useApi } from '~/composables/useApi'
import ResumeCard from '~/components/talenthub/ResumeCard.vue'
import ResumeEditorModal from '~/components/talenthub/ResumeEditorModal.vue'
import ProfileModal from '~/components/talenthub/ProfileModal.vue'

const profilesStore = useProfilesStore()
const resumesStore = useResumesStore()
const toast = useToast()
const api = useApi()

const isResumeModalOpen = ref(false)
const resumeToEdit = ref<Resume | null>(null)
const isProfileModalOpen = ref(false)

watch(() => profilesStore.activeProfile, async (novoPerfil) => {
  if (novoPerfil) {
    await resumesStore.fetchByProfile(novoPerfil.id)
  }
})

function openEditProfileModal() {
  isProfileModalOpen.value = true
}

async function confirmDeleteProfile() {
  if (!profilesStore.activeProfile) return
  if (confirm(`Tem certeza que deseja excluir o perfil "${profilesStore.activeProfile.nomeCompleto}" e todos os seus currículos?`)) {
    try {
      await profilesStore.deleteProfile(profilesStore.activeProfile.id)
      toast.success('Perfil excluído com sucesso!')
    } catch (err: any) {
      toast.error(err.message || 'Erro ao excluir perfil')
    }
  }
}

function onSaveProfile() {
  profilesStore.fetchProfiles()
}

function openNewResumeModal() {
  resumeToEdit.value = null
  isResumeModalOpen.value = true
}

function openEditResumeModal(resume: Resume) {
  resumeToEdit.value = resume
  isResumeModalOpen.value = true
}

async function handleDeleteResume(id: number) {
  try {
    await resumesStore.deleteResume(id)
    toast.success('Currículo removido com sucesso!')
  } catch (err: any) {
    toast.error(err.message || 'Erro ao remover currículo')
  }
}

function onSaveResume() {
  if (profilesStore.activeProfile) {
    resumesStore.fetchByProfile(profilesStore.activeProfile.id)
  }
}

onMounted(async () => {
  if (!profilesStore.activeProfile && profilesStore.profiles.length === 0) {
    await profilesStore.fetchProfiles()
  }
  if (profilesStore.activeProfile) {
    await resumesStore.fetchByProfile(profilesStore.activeProfile.id)
  }
})
</script>

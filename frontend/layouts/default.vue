<template>
  <div class="min-h-screen bg-color1 text-color4 flex flex-col font-sans selection:bg-color2 selection:text-color4">
    <!-- Header Apple / macOS Bento Style -->
    <header class="sticky top-0 z-30 px-4 sm:px-8 pt-4 pb-2">
      <div class="max-w-7xl mx-auto bg-surface/90 backdrop-blur-xl border border-slate-200/70 shadow-bento rounded-3xl px-5 py-3.5 flex items-center justify-between gap-4">
        
        <!-- Esquerda: Avatar e Identificação do Perfil Ativo -->
        <div class="flex items-center gap-3 min-w-0">
          <div class="relative group cursor-pointer" @click="openProfileModalEdit">
            <div class="w-11 h-11 rounded-2xl bg-color5 border-2 border-white shadow-sm overflow-hidden flex items-center justify-center text-color4 font-bold">
              <img
                v-if="profilesStore.activeProfile?.fotoUrl"
                :src="api.getFileUrl(profilesStore.activeProfile.fotoUrl)"
                alt="Foto"
                class="w-full h-full object-cover"
              />
              <span v-else-if="profilesStore.activeProfile">
                {{ getIniciais(profilesStore.activeProfile.nomeCompleto) }}
              </span>
              <User v-else class="w-5 h-5 text-slate-400" />
            </div>
            <div class="absolute -bottom-1 -right-1 w-4 h-4 rounded-full bg-emerald-500 border-2 border-white" />
          </div>

          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <span class="text-xs text-slate-400 font-medium">Perfil Ativo:</span>
              <select
                v-if="profilesStore.profiles.length > 1"
                :value="profilesStore.activeProfile?.id"
                @change="onSelectProfile"
                class="text-xs bg-transparent border-0 font-bold text-color4 cursor-pointer focus:ring-0 p-0 pr-4"
              >
                <option v-for="p in profilesStore.profiles" :key="p.id" :value="p.id">
                  {{ p.nomeCompleto }}
                </option>
              </select>
            </div>
            <h1 class="text-sm font-extrabold text-color4 truncate">
              {{ profilesStore.activeProfile?.nomeCompleto || 'Nenhum perfil ativo' }}
            </h1>
          </div>
        </div>

        <!-- Centro: Navegação em Pílulas (Pill Navigation) -->
        <nav class="hidden md:flex items-center p-1.5 bg-color1/70 border border-slate-200/50 rounded-full shadow-inner gap-1">
          <NuxtLink
            to="/"
            class="px-5 py-2 rounded-full text-xs font-bold transition flex items-center gap-2"
            :class="isRoute('/') ? 'bg-color2 text-color4 shadow-sm' : 'text-slate-600 hover:text-color4 hover:bg-white/50'"
          >
            <FileText class="w-4 h-4" />
            <span>Currículos</span>
          </NuxtLink>

          <NuxtLink
            to="/financeiro"
            class="px-5 py-2 rounded-full text-xs font-bold transition flex items-center gap-2"
            :class="isRoute('/financeiro') ? 'bg-color2 text-color4 shadow-sm' : 'text-slate-600 hover:text-color4 hover:bg-white/50'"
          >
            <Wallet class="w-4 h-4" />
            <span>Financeiro</span>
          </NuxtLink>
        </nav>

        <!-- Direita: Ações Rápidas -->
        <div class="flex items-center gap-2">
          <!-- Botão Tarefas com Badge -->
          <button
            @click="tasksStore.togglePanel()"
            class="relative px-3.5 py-2 rounded-full bg-color1 hover:bg-slate-200/80 text-color4 text-xs font-bold transition flex items-center gap-1.5 active:scale-95"
            aria-label="Abrir afazeres"
          >
            <CheckSquare class="w-4 h-4" />
            <span class="hidden sm:inline">Afazeres</span>
            <span
              v-if="pendentesCount > 0"
              class="w-5 h-5 rounded-full bg-color3 text-white text-[10px] font-bold flex items-center justify-center ml-0.5"
            >
              {{ pendentesCount }}
            </span>
          </button>

          <!-- Botão Novo Perfil -->
          <button
            @click="openProfileModalNew"
            class="px-4 py-2 rounded-full bg-color4 hover:bg-opacity-90 text-white text-xs font-bold transition flex items-center gap-1.5 shadow-sm active:scale-95"
          >
            <UserPlus class="w-4 h-4 text-color2" />
            <span class="hidden sm:inline">Perfil</span>
          </button>
        </div>
      </div>

      <!-- Navegação Mobile em Pílula Inferior no topo -->
      <div class="md:hidden flex justify-center mt-3">
        <nav class="flex items-center p-1 bg-surface border border-slate-200/80 rounded-full shadow-md gap-1">
          <NuxtLink
            to="/"
            class="px-4 py-1.5 rounded-full text-xs font-bold transition"
            :class="isRoute('/') ? 'bg-color2 text-color4' : 'text-slate-500'"
          >
            Currículos
          </NuxtLink>
          <NuxtLink
            to="/financeiro"
            class="px-4 py-1.5 rounded-full text-xs font-bold transition"
            :class="isRoute('/financeiro') ? 'bg-color2 text-color4' : 'text-slate-500'"
          >
            Financeiro
          </NuxtLink>
        </nav>
      </div>
    </header>

    <!-- Conteúdo Principal -->
    <main class="flex-1 max-w-7xl w-full mx-auto p-4 sm:p-8">
      <slot />
    </main>

    <!-- Componentes Globais -->
    <TasksDrawer />
    <ToastContainer />
    <ProfileModal
      :is-open="isProfileModalOpen"
      :profile-to-edit="profileToEdit"
      @close="isProfileModalOpen = false"
      @saved="onProfileSaved"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { User, FileText, Wallet, CheckSquare, UserPlus } from 'lucide-vue-next'
import { useProfilesStore, type Profile } from '~/stores/profiles'
import { useTasksStore } from '~/stores/tasks'
import { useApi } from '~/composables/useApi'
import TasksDrawer from '~/components/tasks/TasksDrawer.vue'
import ToastContainer from '~/components/ToastContainer.vue'
import ProfileModal from '~/components/talenthub/ProfileModal.vue'

const route = useRoute()
const profilesStore = useProfilesStore()
const tasksStore = useTasksStore()
const api = useApi()

const isProfileModalOpen = ref(false)
const profileToEdit = ref<Profile | null>(null)

const pendentesCount = computed(() => {
  return tasksStore.tasks.filter(t => !t.concluida).length
})

function isRoute(path: string) {
  return route.path === path
}

function getIniciais(nome: string) {
  if (!nome) return '?'
  const partes = nome.trim().split(' ')
  if (partes.length >= 2) {
    return (partes[0][0] + partes[partes.length - 1][0]).toUpperCase()
  }
  return partes[0].substring(0, 2).toUpperCase()
}

function onSelectProfile(e: Event) {
  const select = e.target as HTMLSelectElement
  const id = parseInt(select.value, 10)
  const found = profilesStore.profiles.find(p => p.id === id)
  if (found) {
    profilesStore.setActiveProfile(found)
  }
}

function openProfileModalNew() {
  profileToEdit.value = null
  isProfileModalOpen.value = true
}

function openProfileModalEdit() {
  if (profilesStore.activeProfile) {
    profileToEdit.value = profilesStore.activeProfile
    isProfileModalOpen.value = true
  }
}

function onProfileSaved(profile: Profile) {
  profilesStore.setActiveProfile(profile)
}

onMounted(async () => {
  await profilesStore.fetchProfiles()
  await tasksStore.fetchTasks()
})
</script>

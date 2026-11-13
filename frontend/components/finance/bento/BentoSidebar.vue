<template>
  <aside class="bg-surface rounded-3xl p-3.5 border border-slate-200/80 shadow-bento flex lg:flex-col items-center justify-between gap-4 shrink-0">
    <!-- Topo: Avatar e Navegação entre Módulos -->
    <div class="flex lg:flex-col items-center gap-4 w-full">
      <!-- Avatar do Perfil Ativo -->
      <div
        @click="$emit('editarPerfil')"
        class="relative group cursor-pointer"
        title="Editar perfil ativo"
      >
        <div class="w-14 h-14 rounded-full bg-color5 border-2 border-white shadow-sm overflow-hidden flex items-center justify-center text-color4 font-extrabold text-sm transition group-hover:scale-105 active:scale-95">
          <img
            v-if="profilesStore.activeProfile?.fotoUrl"
            :src="api.getFileUrl(profilesStore.activeProfile.fotoUrl)"
            alt="Foto"
            class="w-full h-full object-cover"
          />
          <span v-else-if="profilesStore.activeProfile">
            {{ getIniciais(profilesStore.activeProfile.nomeCompleto) }}
          </span>
          <User v-else class="w-6 h-6 text-slate-400" />
        </div>
      </div>

      <!-- Divisor sutil em desktop -->
      <div class="hidden lg:block w-8 h-px bg-slate-200/80 my-1" />

      <!-- Navegação Estrita entre Módulos -->
      <nav class="flex lg:flex-col items-center gap-2.5">
        <!-- Módulo Currículos (Talent Hub) -->
        <NuxtLink
          to="/"
          class="w-11 h-11 rounded-2xl flex items-center justify-center text-slate-500 hover:text-color4 hover:bg-color1 transition active:scale-90"
          title="Talent Hub / Currículos"
        >
          <FileText class="w-5 h-5" />
        </NuxtLink>

        <!-- Módulo Dashboard Financeiro (Ativo: Amarelo Primário) -->
        <NuxtLink
          to="/financeiro"
          class="w-11 h-11 rounded-2xl flex items-center justify-center bg-color2 text-color4 font-bold shadow-xs transition active:scale-90"
          title="Módulo Financeiro"
        >
          <LayoutDashboard class="w-5 h-5" />
        </NuxtLink>
      </nav>
    </div>

    <!-- Rodapé Limpo (Sem Botões de Criação) -->
    <div class="hidden lg:block w-8 h-px bg-slate-200/80 my-1" />
  </aside>
</template>

<script setup lang="ts">
import { User, FileText, LayoutDashboard } from 'lucide-vue-next'
import { useProfilesStore } from '~/stores/profiles'
import { useApi } from '~/composables/useApi'

defineEmits<{
  (e: 'editarPerfil'): void
}>()

const profilesStore = useProfilesStore()
const api = useApi()

function getIniciais(nome: string) {
  if (!nome) return '?'
  const partes = nome.trim().split(' ')
  if (partes.length >= 2) {
    return (partes[0][0] + partes[partes.length - 1][0]).toUpperCase()
  }
  return partes[0].substring(0, 2).toUpperCase()
}
</script>

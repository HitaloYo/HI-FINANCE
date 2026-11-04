<template>
  <div class="bg-surface rounded-3xl p-6 border border-slate-200/80 shadow-bento hover:shadow-bento-hover transition-all duration-300 flex flex-col justify-between group">
    <div>
      <!-- Cabeçalho do Card -->
      <div class="flex items-start justify-between gap-3 mb-4">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-2xl bg-color5/70 text-color4 flex items-center justify-center font-bold">
            <FileText class="w-5 h-5 text-color4" />
          </div>
          <div>
            <h3 class="text-base font-extrabold text-color4 group-hover:text-amber-600 transition">
              {{ resume.tituloCurriculo }}
            </h3>
            <p class="text-xs text-slate-400">
              Atualizado em {{ formatDateBR(resume.updatedAt?.substring(0, 10)) }}
            </p>
          </div>
        </div>
      </div>

      <!-- Resumo Profissional -->
      <p class="text-xs text-slate-600 line-clamp-3 mb-4 leading-relaxed">
        {{ resume.resumoProfissional || 'Nenhum resumo profissional informado.' }}
      </p>

      <!-- Badges de Contagem de Itens -->
      <div class="flex flex-wrap gap-1.5 mb-6">
        <span class="px-2.5 py-1 rounded-full bg-color1 text-[11px] font-semibold text-color4">
          {{ resume.educations?.length || 0 }} Formações
        </span>
        <span class="px-2.5 py-1 rounded-full bg-color1 text-[11px] font-semibold text-color4">
          {{ resume.experiences?.length || 0 }} Experiências
        </span>
        <span class="px-2.5 py-1 rounded-full bg-color1 text-[11px] font-semibold text-color4">
          {{ resume.skills?.length || 0 }} Skills
        </span>
      </div>
    </div>

    <!-- Botões de Ação Conforme o Contrato -->
    <div class="pt-4 border-t border-slate-100 flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-1.5">
        <!-- Download PDF -->
        <a
          :href="resumesStore.getExportPdfUrl(resume.id)"
          target="_blank"
          download
          class="px-3 py-1.5 rounded-full bg-color4 hover:bg-opacity-90 text-white text-xs font-bold transition flex items-center gap-1 active:scale-95"
          title="Baixar em PDF"
        >
          <Download class="w-3.5 h-3.5 text-color2" />
          <span>PDF</span>
        </a>

        <!-- Download DOCX -->
        <a
          :href="resumesStore.getExportDocxUrl(resume.id)"
          target="_blank"
          download
          class="px-3 py-1.5 rounded-full bg-color5 hover:bg-sky-200 text-color4 text-xs font-bold transition flex items-center gap-1 active:scale-95"
          title="Baixar em Word .docx"
        >
          <FileCode class="w-3.5 h-3.5 text-color4" />
          <span>DOCX</span>
        </a>
      </div>

      <div class="flex items-center gap-1.5">
        <!-- Modificar (color2) -->
        <button
          @click="$emit('edit', resume)"
          class="px-3.5 py-1.5 rounded-full bg-color2 hover:bg-amber-400 text-color4 text-xs font-bold transition flex items-center gap-1 shadow-sm active:scale-95"
        >
          <Edit3 class="w-3.5 h-3.5" />
          <span>Modificar</span>
        </button>

        <!-- Excluir (color3 com confirmação) -->
        <button
          @click="confirmDelete"
          class="p-2 rounded-full text-slate-400 hover:text-color3 hover:bg-red-50 transition"
          title="Excluir currículo"
          aria-label="Excluir currículo"
        >
          <Trash2 class="w-4 h-4" />
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { FileText, Download, FileCode, Edit3, Trash2 } from 'lucide-vue-next'
import { useResumesStore, type Resume } from '~/stores/resumes'
import { formatDateBR } from '~/composables/useFormat'

const props = defineProps<{
  resume: Resume
}>()

const emit = defineEmits<{
  (e: 'edit', resume: Resume): void
  (e: 'delete', id: number): void
}>()

const resumesStore = useResumesStore()

function confirmDelete() {
  if (confirm(`Tem certeza que deseja excluir o currículo "${props.resume.tituloCurriculo}"?`)) {
    emit('delete', props.resume.id)
  }
}
</script>

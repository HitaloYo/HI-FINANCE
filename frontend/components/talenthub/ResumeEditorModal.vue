<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-6 overflow-y-auto">
    <div class="fixed inset-0 bg-color4/40 backdrop-blur-sm" @click="closeModal" />

    <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/90 w-full max-w-4xl p-6 sm:p-8 my-auto z-10 max-h-[90vh] flex flex-col">
      <!-- Cabeçalho -->
      <div class="flex items-center justify-between pb-4 border-b border-slate-100 flex-shrink-0">
        <div>
          <h3 class="text-xl font-extrabold text-color4">
            {{ isEditing ? 'Editar Currículo' : 'Novo Currículo' }}
          </h3>
          <p class="text-xs text-slate-500">Preencha as seções profissionais do currículo</p>
        </div>
        <button
          @click="closeModal"
          class="p-2 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition"
          aria-label="Fechar"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Corpo com Rolagem -->
      <form @submit.prevent="handleSubmit" class="flex-1 overflow-y-auto py-4 space-y-6 pr-2">
        <!-- Dados Básicos -->
        <div class="bg-color1/30 p-4 rounded-2xl border border-slate-200/60 space-y-3">
          <div>
            <label class="block text-xs font-bold text-color4 mb-1">Título do Currículo *</label>
            <input
              v-model="form.tituloCurriculo"
              type="text"
              required
              placeholder="Ex: Desenvolvedor Full Stack Senior, Especialista em Vue & Go"
              class="w-full bg-surface border border-slate-200 focus:border-color2 rounded-xl px-4 py-2.5 text-sm text-color4 outline-none"
            />
          </div>
          <div>
            <label class="block text-xs font-bold text-color4 mb-1">Resumo Profissional</label>
            <textarea
              v-model="form.resumoProfissional"
              rows="3"
              placeholder="Apresentação de trajetória, principais conquistas e objetivos..."
              class="w-full bg-surface border border-slate-200 focus:border-color2 rounded-xl px-4 py-2.5 text-sm text-color4 outline-none resize-none"
            />
          </div>
        </div>

        <!-- Subcomponentes de Blocos Dinâmicos -->
        <EducationFields :items="form.educations" />
        <ExperienceFields :items="form.experiences" />
        <SkillFields :items="form.skills" />
      </form>

      <!-- Rodapé -->
      <div class="pt-4 border-t border-slate-100 flex items-center justify-end gap-2 flex-shrink-0">
        <button
          type="button"
          @click="closeModal"
          class="px-5 py-2 rounded-full text-xs font-bold text-slate-500 hover:bg-color1 transition"
        >
          Cancelar
        </button>
        <button
          type="button"
          @click="handleSubmit"
          :disabled="salvando"
          class="px-6 py-2 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-xs font-bold shadow transition active:scale-95 disabled:opacity-50"
        >
          {{ salvando ? 'Salvando...' : 'Salvar Currículo' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { X } from 'lucide-vue-next'
import { useResumesStore, type Resume, type Education, type Experience, type Skill } from '~/stores/resumes'
import { useToast } from '~/composables/useToast'
import EducationFields from '~/components/talenthub/EducationFields.vue'
import ExperienceFields from '~/components/talenthub/ExperienceFields.vue'
import SkillFields from '~/components/talenthub/SkillFields.vue'

const props = defineProps<{
  isOpen: boolean
  profileId: number
  resumeToEdit?: Resume | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved', resume: Resume): void
}>()

const resumesStore = useResumesStore()
const toast = useToast()

const isEditing = ref(false)
const salvando = ref(false)

const form = reactive({
  tituloCurriculo: '',
  resumoProfissional: '',
  educations: [] as Education[],
  experiences: [] as Experience[],
  skills: [] as Skill[]
})

watch(() => props.isOpen, (open) => {
  if (open) {
    if (props.resumeToEdit) {
      isEditing.value = true
      form.tituloCurriculo = props.resumeToEdit.tituloCurriculo
      form.resumoProfissional = props.resumeToEdit.resumoProfissional || ''
      form.educations = JSON.parse(JSON.stringify(props.resumeToEdit.educations || []))
      form.experiences = JSON.parse(JSON.stringify(props.resumeToEdit.experiences || []))
      form.skills = JSON.parse(JSON.stringify(props.resumeToEdit.skills || []))
    } else {
      isEditing.value = false
      form.tituloCurriculo = ''
      form.resumoProfissional = ''
      form.educations = []
      form.experiences = []
      form.skills = []
    }
  }
})

function closeModal() {
  emit('close')
}

async function handleSubmit() {
  if (!form.tituloCurriculo.trim()) {
    toast.error('O título do currículo é obrigatório')
    return
  }

  salvando.value = true
  const payload = {
    profileId: props.profileId,
    tituloCurriculo: form.tituloCurriculo.trim(),
    resumoProfissional: form.resumoProfissional.trim(),
    educations: form.educations,
    experiences: form.experiences,
    skills: form.skills
  }

  try {
    let saved: Resume
    if (isEditing.value && props.resumeToEdit) {
      saved = await resumesStore.updateResume(props.resumeToEdit.id, payload)
      toast.success('Currículo atualizado com sucesso!')
    } else {
      saved = await resumesStore.createResume(payload)
      toast.success('Currículo criado com sucesso!')
    }
    emit('saved', saved)
    closeModal()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar currículo')
  } finally {
    salvando.value = false
  }
}
</script>

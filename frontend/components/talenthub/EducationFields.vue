<template>
  <div class="space-y-3">
    <div class="flex items-center justify-between">
      <h4 class="text-sm font-extrabold text-color4 flex items-center gap-2">
        <GraduationCap class="w-4 h-4 text-color4" />
        <span>Formação Acadêmica</span>
      </h4>
      <button
        type="button"
        @click="add"
        class="px-3 py-1 rounded-full bg-color1 hover:bg-color2 text-color4 text-xs font-bold transition flex items-center gap-1"
      >
        <Plus class="w-3.5 h-3.5" /> Adicionar Formação
      </button>
    </div>

    <div v-for="(edu, i) in items" :key="i" class="p-4 bg-color1/20 rounded-2xl border border-slate-200/80 relative space-y-3">
      <button
        type="button"
        @click="remove(i)"
        class="absolute top-3 right-3 p-1.5 text-slate-400 hover:text-color3 transition"
        title="Remover formação"
      >
        <Trash2 class="w-4 h-4" />
      </button>

      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <div class="sm:col-span-2">
          <label class="block text-[11px] font-semibold text-color4 mb-1">Curso *</label>
          <input v-model="edu.curso" required placeholder="Ex: Ciência da Computação" class="w-full bg-surface border rounded-xl px-3 py-1.5 text-xs outline-none focus:border-color2" />
        </div>
        <div>
          <label class="block text-[11px] font-semibold text-color4 mb-1">Nível</label>
          <select v-model="edu.nivel" class="w-full bg-surface border rounded-xl px-3 py-1.5 text-xs outline-none focus:border-color2">
            <option value="Tecnico">Técnico</option>
            <option value="Superior">Superior</option>
            <option value="PosGraduacao">Pós-Graduação</option>
          </select>
        </div>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 items-center">
        <div>
          <label class="block text-[11px] font-semibold text-color4 mb-1">Instituição *</label>
          <input v-model="edu.instituicao" required placeholder="Ex: USP, FIAP, etc." class="w-full bg-surface border rounded-xl px-3 py-1.5 text-xs outline-none focus:border-color2" />
        </div>
        <div>
          <label class="block text-[11px] font-semibold text-color4 mb-1">Início (YYYY-MM)</label>
          <input v-model="edu.dataInicio" placeholder="2018-02" class="w-full bg-surface border rounded-xl px-3 py-1.5 text-xs outline-none focus:border-color2" />
        </div>
        <div>
          <label class="block text-[11px] font-semibold text-color4 mb-1">Conclusão / Previsão</label>
          <input v-model="edu.dataConclusaoOuPrevisao" :disabled="edu.emAndamento" placeholder="2022-12" class="w-full bg-surface border rounded-xl px-3 py-1.5 text-xs outline-none focus:border-color2 disabled:bg-slate-100" />
          <label class="flex items-center gap-1.5 mt-1 cursor-pointer text-[10px] text-slate-500">
            <input type="checkbox" v-model="edu.emAndamento" class="rounded text-color2 focus:ring-0" />
            Em andamento
          </label>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { GraduationCap, Plus, Trash2 } from 'lucide-vue-next'
import type { Education } from '~/stores/resumes'

const props = defineProps<{
  items: Education[]
}>()

function add() {
  props.items.push({
    instituicao: '',
    curso: '',
    nivel: 'Superior',
    dataInicio: '',
    dataConclusaoOuPrevisao: '',
    emAndamento: false
  })
}

function remove(index: number) {
  props.items.splice(index, 1)
}
</script>

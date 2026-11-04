<template>
  <div class="space-y-3">
    <div class="flex items-center justify-between">
      <h4 class="text-sm font-extrabold text-color4 flex items-center gap-2">
        <Briefcase class="w-4 h-4 text-color4" />
        <span>Experiência Profissional</span>
      </h4>
      <button
        type="button"
        @click="add"
        class="px-3 py-1 rounded-full bg-color1 hover:bg-color2 text-color4 text-xs font-bold transition flex items-center gap-1"
      >
        <Plus class="w-3.5 h-3.5" /> Adicionar Experiência
      </button>
    </div>

    <div v-for="(exp, i) in items" :key="i" class="p-4 bg-color1/20 rounded-2xl border border-slate-200/80 relative space-y-3">
      <button
        type="button"
        @click="remove(i)"
        class="absolute top-3 right-3 p-1.5 text-slate-400 hover:text-color3 transition"
        title="Remover experiência"
      >
        <Trash2 class="w-4 h-4" />
      </button>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <div>
          <label class="block text-[11px] font-semibold text-color4 mb-1">Cargo *</label>
          <input v-model="exp.cargo" required placeholder="Ex: Desenvolvedor Go" class="w-full bg-surface border rounded-xl px-3 py-1.5 text-xs outline-none focus:border-color2" />
        </div>
        <div>
          <label class="block text-[11px] font-semibold text-color4 mb-1">Empresa *</label>
          <input v-model="exp.empresa" required placeholder="Ex: Tech Corp" class="w-full bg-surface border rounded-xl px-3 py-1.5 text-xs outline-none focus:border-color2" />
        </div>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 items-center">
        <div>
          <label class="block text-[11px] font-semibold text-color4 mb-1">Início (YYYY-MM)</label>
          <input v-model="exp.dataInicio" placeholder="2020-01" class="w-full bg-surface border rounded-xl px-3 py-1.5 text-xs outline-none focus:border-color2" />
        </div>
        <div>
          <label class="block text-[11px] font-semibold text-color4 mb-1">Fim</label>
          <input v-model="exp.dataFim" :disabled="exp.atual" placeholder="2023-05" class="w-full bg-surface border rounded-xl px-3 py-1.5 text-xs outline-none focus:border-color2 disabled:bg-slate-100" />
          <label class="flex items-center gap-1.5 mt-1 cursor-pointer text-[10px] text-slate-500">
            <input type="checkbox" v-model="exp.atual" class="rounded text-color2 focus:ring-0" />
            Atualmente nesta função
          </label>
        </div>
      </div>

      <div>
        <label class="block text-[11px] font-semibold text-color4 mb-1">Descrição das Atividades</label>
        <textarea v-model="exp.descricaoAtividades" rows="2" placeholder="Principais realizações e tecnologias..." class="w-full bg-surface border rounded-xl px-3 py-1.5 text-xs outline-none focus:border-color2 resize-none" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Briefcase, Plus, Trash2 } from 'lucide-vue-next'
import type { Experience } from '~/stores/resumes'

const props = defineProps<{
  items: Experience[]
}>()

function add() {
  props.items.push({
    empresa: '',
    cargo: '',
    dataInicio: '',
    dataFim: '',
    atual: false,
    descricaoAtividades: ''
  })
}

function remove(index: number) {
  props.items.splice(index, 1)
}
</script>

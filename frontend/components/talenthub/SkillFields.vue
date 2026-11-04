<template>
  <div class="space-y-3">
    <div class="flex items-center justify-between">
      <h4 class="text-sm font-extrabold text-color4 flex items-center gap-2">
        <Zap class="w-4 h-4 text-color4" />
        <span>Competências & Habilidades</span>
      </h4>
      <button
        type="button"
        @click="add"
        class="px-3 py-1 rounded-full bg-color1 hover:bg-color2 text-color4 text-xs font-bold transition flex items-center gap-1"
      >
        <Plus class="w-3.5 h-3.5" /> Adicionar Skill
      </button>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div v-for="(sk, i) in items" :key="i" class="flex items-center gap-2 p-2.5 bg-color1/20 rounded-xl border border-slate-200">
        <input v-model="sk.nome" required placeholder="Nome da skill" class="flex-1 bg-surface border rounded-lg px-2.5 py-1 text-xs outline-none focus:border-color2" />
        <select v-model="sk.tipo" class="bg-surface border rounded-lg px-2 py-1 text-xs outline-none">
          <option value="HardSkill">Hard</option>
          <option value="SoftSkill">Soft</option>
        </select>
        <select v-model="sk.nivel" class="bg-surface border rounded-lg px-2 py-1 text-xs outline-none">
          <option value="Basico">Básico</option>
          <option value="Intermediario">Interm.</option>
          <option value="Avancado">Avançado</option>
        </select>
        <button type="button" @click="remove(i)" class="p-1 text-slate-400 hover:text-color3">
          <Trash2 class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Zap, Plus, Trash2 } from 'lucide-vue-next'
import type { Skill } from '~/stores/resumes'

const props = defineProps<{
  items: Skill[]
}>()

function add() {
  props.items.push({
    nome: '',
    tipo: 'HardSkill',
    nivel: 'Avancado'
  })
}

function remove(index: number) {
  props.items.splice(index, 1)
}
</script>

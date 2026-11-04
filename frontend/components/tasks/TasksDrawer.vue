<template>
  <div v-if="tasksStore.isPanelOpen" class="fixed inset-0 z-40 flex justify-end">
    <!-- Backdrop com blur -->
    <div
      class="fixed inset-0 bg-color4/20 backdrop-blur-sm transition-opacity"
      @click="tasksStore.closePanel()"
    />

    <!-- Painel Lateral Bento Style -->
    <div class="relative w-full max-w-md bg-surface h-full shadow-2xl z-50 flex flex-col p-6 overflow-hidden border-l border-slate-200">
      <div class="flex items-center justify-between pb-4 border-b border-slate-100">
        <div class="flex items-center gap-2">
          <div class="w-9 h-9 rounded-full bg-color2/20 text-color4 flex items-center justify-center font-bold">
            <CheckSquare class="w-5 h-5 text-color4" />
          </div>
          <div>
            <h2 class="text-lg font-bold text-color4">Lista de Afazeres</h2>
            <p class="text-xs text-slate-500">{{ pendentesCount }} pendência(s)</p>
          </div>
        </div>
        <button
          @click="tasksStore.closePanel()"
          class="p-2 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition"
          aria-label="Fechar painel"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Formulário de Nova Tarefa -->
      <form @submit.prevent="handleCreate" class="my-4 flex gap-2">
        <input
          v-model="novaTarefa"
          type="text"
          placeholder="O que você precisa fazer hoje?"
          class="flex-1 bg-color1/70 border border-transparent focus:border-color2 focus:bg-white rounded-full px-4 py-2.5 text-sm text-color4 placeholder:text-slate-400 outline-none transition"
        />
        <button
          type="submit"
          class="bg-color2 hover:bg-amber-400 text-color4 font-bold px-4 py-2.5 rounded-full text-sm flex items-center gap-1 shadow-sm transition active:scale-95"
          :disabled="!novaTarefa.trim() || salvando"
        >
          <Plus class="w-4 h-4" />
          <span>Add</span>
        </button>
      </form>

      <!-- Lista de Tarefas -->
      <div class="flex-1 overflow-y-auto space-y-2 pr-1">
        <div
          v-for="task in tasksStore.tasks"
          :key="task.id"
          class="group flex items-center justify-between p-3.5 rounded-2xl bg-color1/40 hover:bg-color1/80 border border-slate-200/50 transition"
        >
          <label class="flex items-center gap-3 cursor-pointer flex-1">
            <input
              type="checkbox"
              :checked="task.concluida"
              @change="tasksStore.toggleTask(task.id)"
              class="w-5 h-5 rounded-md text-color2 border-slate-300 focus:ring-color2 focus:ring-offset-0 cursor-pointer"
            />
            <span
              class="text-sm select-none transition"
              :class="task.concluida ? 'line-through text-slate-400' : 'text-color4 font-medium'"
            >
              {{ task.titulo }}
            </span>
          </label>
          <button
            @click="tasksStore.deleteTask(task.id)"
            class="opacity-0 group-hover:opacity-100 p-1.5 rounded-full text-slate-400 hover:text-color3 hover:bg-white transition"
            aria-label="Remover tarefa"
          >
            <Trash2 class="w-4 h-4" />
          </button>
        </div>

        <div v-if="tasksStore.tasks.length === 0" class="text-center py-12">
          <p class="text-sm text-slate-400">Nenhum afazer cadastrado.</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { CheckSquare, X, Plus, Trash2 } from 'lucide-vue-next'
import { useTasksStore } from '~/stores/tasks'

const tasksStore = useTasksStore()
const novaTarefa = ref('')
const salvando = ref(false)

const pendentesCount = computed(() => {
  return tasksStore.tasks.filter(t => !t.concluida).length
})

async function handleCreate() {
  if (!novaTarefa.value.trim() || salvando.value) return
  salvando.value = true
  try {
    await tasksStore.createTask(novaTarefa.value.trim())
    novaTarefa.value = ''
  } finally {
    salvando.value = false
  }
}

onMounted(() => {
  tasksStore.fetchTasks()
})
</script>

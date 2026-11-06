<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="closeModal" />

    <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-xl p-6 z-10 animate-in fade-in zoom-in-95 duration-200 max-h-[92vh] overflow-y-auto">
      <div class="flex items-center justify-between pb-3.5 border-b border-slate-100">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-2xl bg-color1 text-color4 flex items-center justify-center font-bold">
            <Settings class="w-5 h-5 text-color4" />
          </div>
          <div>
            <h3 class="text-base font-extrabold text-color4">Configurações Financeiras</h3>
            <p class="text-xs text-slate-500">Carteiras ativas, categorias de despesa e cores do gráfico</p>
          </div>
        </div>
        <button @click="closeModal" class="p-1.5 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition"><X class="w-5 h-5" /></button>
      </div>

      <div class="grid grid-cols-2 bg-color1/70 p-1 rounded-2xl border border-slate-200/50 my-4 text-xs font-bold">
        <button type="button" @click="abaAtiva = 'carteiras'" class="py-1.5 rounded-xl transition text-center" :class="abaAtiva === 'carteiras' ? 'bg-white text-color4 shadow-xs' : 'text-slate-500 hover:text-color4'">Carteiras & Benefícios</button>
        <button type="button" @click="abaAtiva = 'categorias'" class="py-1.5 rounded-xl transition text-center" :class="abaAtiva === 'categorias' ? 'bg-white text-color4 shadow-xs' : 'text-slate-500 hover:text-color4'">Categorias & Cores</button>
      </div>

      <!-- Aba Carteiras -->
      <div v-if="abaAtiva === 'carteiras'" class="space-y-4">
        <p class="text-xs text-slate-600">Ative ou desative as carteiras adicionais conforme seus benefícios. A carteira <strong>Livre</strong> é sempre obrigatória.</p>
        <div class="space-y-2.5">
          <div v-for="c in listaCarteiras" :key="c.key" class="flex items-center justify-between p-3 rounded-2xl border transition" :class="formCarteiras[c.key] ? 'bg-white border-slate-200 shadow-xs' : 'bg-slate-50 border-slate-200/50 opacity-60'">
            <div>
              <h4 class="text-xs font-extrabold text-color4">{{ c.nome }} ({{ c.sigla }})</h4>
              <p class="text-[11px] text-slate-400">{{ c.descricao }}</p>
            </div>
            <button type="button" @click="toggleCarteira(c.key)" class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out" :class="formCarteiras[c.key] ? 'bg-color2' : 'bg-slate-300'">
              <span class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out" :class="formCarteiras[c.key] ? 'translate-x-5' : 'translate-x-0'" />
            </button>
          </div>
        </div>
        <div class="flex justify-end pt-2">
          <button type="button" @click="salvarConfigCarteiras" :disabled="salvandoConfig" class="px-5 py-2 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-xs font-bold shadow-sm transition active:scale-95 disabled:opacity-50">
            {{ salvandoConfig ? 'Salvando...' : 'Salvar Preferências' }}
          </button>
        </div>
      </div>

      <!-- Aba Categorias -->
      <div v-else class="space-y-4">
        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-slate-400 uppercase tracking-wider">Categorias Cadastradas</span>
            <button v-if="!mostrandoFormCategoria" type="button" @click="iniciarNovaCategoria" class="text-xs font-bold text-color4 hover:text-amber-600 transition flex items-center gap-1">
              <Plus class="w-3.5 h-3.5" /><span>Nova Categoria</span>
            </button>
          </div>
          <div class="space-y-1.5 max-h-48 overflow-y-auto pr-1">
            <div v-for="cat in financeStore.categories" :key="cat.id" class="flex items-center justify-between p-2.5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
              <div class="flex items-center gap-2.5">
                <span class="w-4 h-4 rounded-full shadow-inner flex-shrink-0" :style="{ backgroundColor: cat.corHex }" />
                <span class="text-xs font-bold text-color4">{{ cat.nome }}</span>
              </div>
              <div class="flex items-center gap-1.5">
                <button type="button" @click="iniciarEditarCategoria(cat)" class="p-1 text-slate-400 hover:text-color4 transition" title="Editar"><Edit3 class="w-3.5 h-3.5" /></button>
                <button type="button" @click="excluirCategoria(cat.id)" class="p-1 text-slate-400 hover:text-color3 transition" title="Excluir"><Trash2 class="w-3.5 h-3.5" /></button>
              </div>
            </div>
          </div>
        </div>

        <!-- Form Categoria -->
        <div v-if="mostrandoFormCategoria" class="p-3.5 rounded-2xl bg-color1/40 border border-slate-200 space-y-3">
          <div class="flex items-center justify-between">
            <h4 class="text-xs font-extrabold text-color4">{{ categoriaEditando ? 'Editar Categoria' : 'Nova Categoria' }}</h4>
            <button type="button" @click="cancelarFormCategoria" class="text-[11px] text-slate-400 hover:text-color4">Cancelar</button>
          </div>
          <div>
            <label class="block text-[11px] font-semibold text-color4 mb-1">Nome da Categoria *</label>
            <input v-model="formCat.nome" type="text" required placeholder="Ex: Saúde, Moradia, Transporte..." class="w-full bg-white border border-slate-200 focus:border-color2 rounded-xl px-3 py-1.5 text-xs text-color4 font-bold outline-none" />
          </div>
          <div>
            <div class="flex items-center justify-between mb-1.5">
              <label class="block text-[11px] font-semibold text-color4">Cor no Gráfico</label>
              <div class="flex items-center gap-1.5">
                <input v-model="formCat.corHex" type="color" class="w-6 h-6 rounded cursor-pointer border-0 bg-transparent" title="Seletor livre de cor" />
                <span class="text-[10px] font-mono text-slate-500 font-bold uppercase">{{ formCat.corHex }}</span>
              </div>
            </div>
            <div class="grid grid-cols-10 gap-1.5 max-h-24 overflow-y-auto p-1.5 bg-white rounded-xl border border-slate-200/60">
              <button
                v-for="cor in PALETA_AMPLA_CORES"
                :key="cor.hex"
                type="button"
                @click="formCat.corHex = cor.hex"
                class="w-5 h-5 rounded-full border transition active:scale-90"
                :class="formCat.corHex.toLowerCase() === cor.hex.toLowerCase() ? 'ring-2 ring-color2 scale-110' : 'border-black/10 hover:scale-105'"
                :style="{ backgroundColor: cor.hex }"
                :title="cor.nome"
              />
            </div>
          </div>
          <div class="flex justify-end gap-2 pt-1">
            <button type="button" @click="salvarCategoria" :disabled="salvandoCat || !formCat.nome.trim()" class="px-4 py-1.5 bg-color4 hover:bg-slate-800 text-white rounded-xl text-xs font-bold transition disabled:opacity-50">
              {{ salvandoCat ? 'Gravando...' : 'Salvar Categoria' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { Settings, X, Plus, Edit3, Trash2 } from 'lucide-vue-next'
import { useFinanceStore, type ExpenseCategory } from '~/stores/finance'
import { PALETA_AMPLA_CORES } from '~/composables/useColors'
import { useToast } from '~/composables/useToast'
import { useScrollLock } from '~/composables/useScrollLock'

const props = defineProps<{ isOpen: boolean }>()
const emit = defineEmits<{ (e: 'close'): void }>()
useScrollLock(() => props.isOpen)

const financeStore = useFinanceStore()
const toast = useToast()
const abaAtiva = ref<'carteiras' | 'categorias'>('carteiras')
const salvandoConfig = ref(false)
const salvandoCat = ref(false)

const listaCarteiras = [
  { key: 'ativaVA' as const, sigla: 'VA', nome: 'Vale Alimentação', descricao: 'Compras em supermercados e hortifrutis' },
  { key: 'ativaVR' as const, sigla: 'VR', nome: 'Vale Refeição', descricao: 'Restaurantes, lanchonetes e entregas' },
  { key: 'ativaVT' as const, sigla: 'VT', nome: 'Vale Transporte', descricao: 'Passagens e deslocamentos diários' }
]

const formCarteiras = reactive({ ativaVA: true, ativaVR: true, ativaVT: true })
const mostrandoFormCategoria = ref(false)
const categoriaEditando = ref<ExpenseCategory | null>(null)
const formCat = reactive({ nome: '', corHex: '#030d4f' })

watch(() => props.isOpen, (open) => {
  if (open) {
    formCarteiras.ativaVA = financeStore.config?.ativaVA ?? true
    formCarteiras.ativaVR = financeStore.config?.ativaVR ?? true
    formCarteiras.ativaVT = financeStore.config?.ativaVT ?? true
    cancelarFormCategoria()
  }
})

function toggleCarteira(key: 'ativaVA' | 'ativaVR' | 'ativaVT') {
  formCarteiras[key] = !formCarteiras[key]
}

async function salvarConfigCarteiras() {
  salvandoConfig.value = true
  try {
    await financeStore.updateConfig({ ...formCarteiras })
    toast.success('Configurações de carteiras salvas com sucesso!')
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar configurações')
  } finally {
    salvandoConfig.value = false
  }
}

function iniciarNovaCategoria() {
  categoriaEditando.value = null
  formCat.nome = ''
  formCat.corHex = '#030d4f'
  mostrandoFormCategoria.value = true
}

function iniciarEditarCategoria(cat: ExpenseCategory) {
  categoriaEditando.value = cat
  formCat.nome = cat.nome
  formCat.corHex = cat.corHex
  mostrandoFormCategoria.value = true
}

function cancelarFormCategoria() {
  mostrandoFormCategoria.value = false
  categoriaEditando.value = null
  formCat.nome = ''
}

async function salvarCategoria() {
  if (!formCat.nome.trim()) return
  salvandoCat.value = true
  try {
    if (categoriaEditando.value) {
      await financeStore.updateCategory(categoriaEditando.value.id, { nome: formCat.nome.trim(), corHex: formCat.corHex })
      toast.success('Categoria atualizada!')
    } else {
      await financeStore.createCategory({ nome: formCat.nome.trim(), corHex: formCat.corHex })
      toast.success('Categoria criada com sucesso!')
    }
    cancelarFormCategoria()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar categoria')
  } finally {
    salvandoCat.value = false
  }
}

async function excluirCategoria(id: number) {
  try {
    await financeStore.deleteCategory(id)
    toast.success('Categoria removida com sucesso!')
  } catch (err: any) {
    toast.error(err.message || 'Erro ao excluir categoria')
  }
}

function closeModal() {
  emit('close')
}
</script>

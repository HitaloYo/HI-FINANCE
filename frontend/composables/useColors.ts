export interface ColorOption {
  hex: string
  nome: string
  grupo: string
}

export const PALETA_AMPLA_CORES: ColorOption[] = [
  // Tons Escuros & Sóbrios
  { hex: '#030d4f', nome: 'Azul RH Deep', grupo: 'Escuros' },
  { hex: '#0f172a', nome: 'Slate Noite', grupo: 'Escuros' },
  { hex: '#18181b', nome: 'Zinco Grafite', grupo: 'Escuros' },
  { hex: '#1e1b4b', nome: 'Índigo Profundo', grupo: 'Escuros' },
  
  // Roxos & Violetas
  { hex: '#820ad1', nome: 'Roxo Nubank', grupo: 'Roxos' },
  { hex: '#7c3aed', nome: 'Violeta Real', grupo: 'Roxos' },
  { hex: '#9333ea', nome: 'Púrpura Vivo', grupo: 'Roxos' },
  { hex: '#c026d3', nome: 'Fúcsia Glow', grupo: 'Roxos' },

  // Azuis & Cianos
  { hex: '#1d4ed8', nome: 'Azul Safira', grupo: 'Azuis' },
  { hex: '#0284c7', nome: 'Azul Oceano', grupo: 'Azuis' },
  { hex: '#0ea5e9', nome: 'Azul Céu', grupo: 'Azuis' },
  { hex: '#06b6d4', nome: 'Ciano Tropical', grupo: 'Azuis' },
  { hex: '#14b8a6', nome: 'Teal Petróleo', grupo: 'Azuis' },

  // Verdes & Menta
  { hex: '#059669', nome: 'Esmeralda', grupo: 'Verdes' },
  { hex: '#10b981', nome: 'Verde Menta', grupo: 'Verdes' },
  { hex: '#16a34a', nome: 'Verde Floresta', grupo: 'Verdes' },
  { hex: '#84cc16', nome: 'Verde Lima', grupo: 'Verdes' },

  // Amarelos & Laranjas
  { hex: '#ffc52c', nome: 'Âmbar RH Destaque', grupo: 'Quentes' },
  { hex: '#eab308', nome: 'Amarelo Dourado', grupo: 'Quentes' },
  { hex: '#f97316', nome: 'Laranja Coral', grupo: 'Quentes' },
  { hex: '#ea580c', nome: 'Laranja Queimado', grupo: 'Quentes' },
  { hex: '#e85d04', nome: 'Tangerina Intenso', grupo: 'Quentes' },

  // Vermelhos & Rosas
  { hex: '#fb0c06', nome: 'Vermelho RH Alerta', grupo: 'Vermelhos' },
  { hex: '#dc2626', nome: 'Vermelho Rubi', grupo: 'Vermelhos' },
  { hex: '#e11d48', nome: 'Carmim Rosado', grupo: 'Vermelhos' },
  { hex: '#ec4899', nome: 'Rosa Vibrante', grupo: 'Vermelhos' },
  { hex: '#f43f5e', nome: 'Cereja Pop', grupo: 'Vermelhos' },

  // Neutros & Metálicos
  { hex: '#64748b', nome: 'Cinza Prata', grupo: 'Neutros' },
  { hex: '#78716c', nome: 'Cinza Pedra', grupo: 'Neutros' },
  { hex: '#b45309', nome: 'Bronze Antigo', grupo: 'Neutros' }
]

export const CORES_HEX_PADRAO = PALETA_AMPLA_CORES.map(c => c.hex)

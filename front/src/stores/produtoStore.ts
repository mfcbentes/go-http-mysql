import { create } from "zustand"
import type { Produto, ProdutoInput } from "@/domain/produto"
import { produtoApi } from "@/services/produtoApi"

type Mensagem = { texto: string; erro: boolean }

type ProdutoState = {
  produtos: Produto[]
  editando: Produto | null
  carregando: boolean
  mensagem: Mensagem | null
  listar: () => Promise<void>
  editar: (id: number) => Promise<void>
  cancelar: () => void
  salvar: (dados: ProdutoInput) => Promise<boolean>
  excluir: (id: number) => Promise<void>
}

let timer: ReturnType<typeof setTimeout>

export const useProdutoStore = create<ProdutoState>()((set, get) => {
  const avisar = (texto: string, erro = false) => {
    clearTimeout(timer)
    set({ mensagem: { texto, erro } })
    timer = setTimeout(() => set({ mensagem: null }), 4000)
  }

  return {
    produtos: [],
    editando: null,
    carregando: true,
    mensagem: null,

    listar: async () => {
      set({ carregando: true })
      try {
        set({ produtos: await produtoApi.listar() })
      } catch {
        avisar("Não foi possível conectar com a API Go.", true)
      } finally {
        set({ carregando: false })
      }
    },

    editar: async (id) => {
      try {
        set({ editando: await produtoApi.buscar(id) })
        window.scrollTo({ top: 0, behavior: "smooth" })
      } catch {
        avisar("Não foi possível consultar o produto.", true)
      }
    },

    cancelar: () => set({ editando: null }),

    salvar: async (dados) => {
      const id = get().editando?.id
      try {
        await produtoApi.salvar(dados, id)
      } catch {
        avisar("Erro ao salvar produto.", true)
        return false
      }
      avisar(id ? "Produto atualizado com sucesso!" : "Produto cadastrado com sucesso!")
      set({ editando: null })
      await get().listar()
      return true
    },

    excluir: async (id) => {
      try {
        await produtoApi.excluir(id)
      } catch {
        avisar("Erro ao excluir produto.", true)
        return
      }
      if (get().editando?.id === id) set({ editando: null })
      avisar("Produto removido com sucesso!")
      await get().listar()
    },
  }
})

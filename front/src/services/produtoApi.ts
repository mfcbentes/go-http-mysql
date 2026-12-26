import type { Produto, ProdutoInput } from "@/domain/produto"

const API_URL = import.meta.env.VITE_API_URL ?? "http://localhost:8181"

async function request(path: string, init?: RequestInit): Promise<Response> {
  const res = await fetch(`${API_URL}${path}`, init)
  if (!res.ok) throw new Error(`Erro HTTP ${res.status}`)
  return res
}

export const produtoApi = {
  listar: async (): Promise<Produto[]> => (await (await request("/produtos")).json()) ?? [],
  buscar: async (id: number): Promise<Produto> => (await request(`/produtos/${id}`)).json(),
  salvar: (dados: ProdutoInput, id?: number) =>
    request(id ? `/produtos/${id}` : "/produtos", {
      method: id ? "PUT" : "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(dados),
    }),
  excluir: (id: number) => request(`/produtos/${id}`, { method: "DELETE" }),
}

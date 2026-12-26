import { z } from "zod"

export const produtoSchema = z.object({
  nome: z.string().trim().min(1, "Informe o nome").max(100),
  categoria: z.string().trim().min(1, "Informe a categoria").max(50),
  valor: z.number({ error: "Informe o valor" }).positive("O valor deve ser maior que zero"),
})

export type ProdutoInput = z.infer<typeof produtoSchema>
export type Produto = ProdutoInput & { id: number }

export const formatarValor = (valor: number) =>
  valor.toLocaleString("pt-BR", { style: "currency", currency: "BRL" })

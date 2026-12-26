import { Card, CardContent } from "@/components/ui/card"
import { formatarValor } from "@/domain/produto"
import { useProdutoStore } from "@/stores/produtoStore"

export function Indicadores() {
  const produtos = useProdutoStore((s) => s.produtos)
  const itens = [
    ["Total de produtos", produtos.length, "Produtos cadastrados"],
    ["Valor total", formatarValor(produtos.reduce((soma, p) => soma + p.valor, 0)), "Somatório do catálogo"],
    ["Categorias", new Set(produtos.map((p) => p.categoria)).size, "Categorias cadastradas"],
  ] as const

  return (
    <section className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
      {itens.map(([titulo, total, legenda]) => (
        <Card key={titulo}>
          <CardContent>
            <p className="text-sm text-muted-foreground">{titulo}</p>
            <p className="my-2 text-3xl font-bold">{total}</p>
            <p className="text-xs text-muted-foreground">{legenda}</p>
          </CardContent>
        </Card>
      ))}
    </section>
  )
}

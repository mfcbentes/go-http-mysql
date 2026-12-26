import { Pencil, RefreshCw } from "lucide-react"
import { useState } from "react"
import { ExcluirProduto } from "@/components/ExcluirProduto"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { formatarValor } from "@/domain/produto"
import { useProdutoStore } from "@/stores/produtoStore"

export function ProdutoTabela() {
  const { produtos, carregando, listar, editar } = useProdutoStore()
  const [busca, setBusca] = useState("")
  const termo = busca.toLowerCase()
  const filtrados = produtos.filter((p) =>
    [p.nome, p.categoria].some((texto) => texto.toLowerCase().includes(termo)),
  )

  return (
    <Card>
      <CardHeader>
        <CardTitle>Produtos cadastrados</CardTitle>
        <CardDescription>Consulte e gerencie seus produtos.</CardDescription>
        <Input
          aria-label="Buscar produto"
          placeholder="Buscar produto..."
          className="mt-2 sm:max-w-64"
          value={busca}
          onChange={(e) => setBusca(e.target.value)}
        />
      </CardHeader>
      <CardContent className="space-y-4">
        <Table>
          <TableHeader>
            <TableRow>
              {["ID", "Produto", "Categoria", "Valor", "Ações"].map((t) => <TableHead key={t}>{t}</TableHead>)}
            </TableRow>
          </TableHeader>
          <TableBody>
            {filtrados.length === 0 && (
              <TableRow>
                <TableCell colSpan={5} className="py-8 text-center text-muted-foreground">
                  {carregando ? "Carregando produtos..." : "Nenhum produto encontrado."}
                </TableCell>
              </TableRow>
            )}
            {filtrados.map((p) => (
              <TableRow key={p.id}>
                <TableCell>#{p.id}</TableCell>
                <TableCell className="font-semibold">{p.nome}</TableCell>
                <TableCell><Badge variant="secondary">{p.categoria}</Badge></TableCell>
                <TableCell className="font-semibold">{formatarValor(p.valor)}</TableCell>
                <TableCell className="space-x-2">
                  <Button size="icon" variant="outline" aria-label={`Editar ${p.nome}`} onClick={() => editar(p.id)}>
                    <Pencil />
                  </Button>
                  <ExcluirProduto produto={p} />
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        <div className="flex flex-wrap items-center justify-between gap-2 text-sm text-muted-foreground">
          <span>Exibindo {filtrados.length} de {produtos.length} produtos</span>
          <Button variant="link" onClick={listar} disabled={carregando}>
            <RefreshCw /> Atualizar lista
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}

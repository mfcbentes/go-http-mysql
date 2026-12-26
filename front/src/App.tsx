import { useEffect } from "react"
import { Indicadores } from "@/components/Indicadores"
import { ProdutoForm } from "@/components/ProdutoForm"
import { ProdutoTabela } from "@/components/ProdutoTabela"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { useProdutoStore } from "@/stores/produtoStore"

export default function App() {
  const { mensagem, listar } = useProdutoStore()

  useEffect(() => {
    void listar()
  }, [listar])

  return (
    <main className="mx-auto max-w-6xl space-y-6 p-4 sm:p-8">
      <header>
        <h1 className="text-2xl font-bold">Gestão de produtos</h1>
        <p className="text-sm text-muted-foreground">Gerencie seu catálogo de produtos.</p>
      </header>
      {mensagem && (
        <Alert variant={mensagem.erro ? "destructive" : "default"}>
          <AlertDescription>{mensagem.texto}</AlertDescription>
        </Alert>
      )}
      <Indicadores />
      <ProdutoForm />
      <ProdutoTabela />
    </main>
  )
}

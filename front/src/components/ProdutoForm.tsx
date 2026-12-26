import { zodResolver } from "@hookform/resolvers/zod"
import { Plus, Save } from "lucide-react"
import { useEffect } from "react"
import { useForm } from "react-hook-form"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { produtoSchema, type ProdutoInput } from "@/domain/produto"
import { useProdutoStore } from "@/stores/produtoStore"

const vazio = { nome: "", categoria: "", valor: Number.NaN }

const campos = [
  { name: "nome", label: "Nome do produto", placeholder: "Ex: Notebook Dell" },
  { name: "categoria", label: "Categoria", placeholder: "Ex: Informática" },
  { name: "valor", label: "Valor (R$)", placeholder: "0.00" },
] as const

export function ProdutoForm() {
  const { editando, salvar, cancelar } = useProdutoStore()
  const { register, handleSubmit, reset, formState: { errors, isSubmitting } } =
    useForm<ProdutoInput>({ resolver: zodResolver(produtoSchema), defaultValues: vazio })

  useEffect(() => reset(editando ?? vazio), [editando, reset])

  const onSubmit = handleSubmit(async (dados) => {
    if (await salvar(dados)) reset(vazio)
  })

  return (
    <Card>
      <CardHeader>
        <CardTitle>{editando ? "Editar produto" : "Novo produto"}</CardTitle>
        <CardDescription>Informe os dados do produto abaixo.</CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={onSubmit} noValidate className="space-y-6">
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-[2fr_1.5fr_1fr]">
            {campos.map(({ name, label, placeholder }) => (
              <div key={name} className="space-y-2">
                <Label htmlFor={name}>{label}</Label>
                <Input
                  id={name}
                  placeholder={placeholder}
                  aria-invalid={!!errors[name]}
                  {...(name === "valor"
                    ? { type: "number", step: "0.01", ...register(name, { valueAsNumber: true }) }
                    : register(name))}
                />
                {errors[name] && <p className="text-sm text-destructive">{errors[name]?.message}</p>}
              </div>
            ))}
          </div>
          <div className="flex gap-2">
            <Button type="submit" disabled={isSubmitting}>
              {editando ? <Save /> : <Plus />}
              {editando ? "Salvar alterações" : "Cadastrar produto"}
            </Button>
            {editando && (
              <Button type="button" variant="secondary" onClick={cancelar}>Cancelar</Button>
            )}
          </div>
        </form>
      </CardContent>
    </Card>
  )
}

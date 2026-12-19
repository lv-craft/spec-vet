# Contribuindo com o spec-vet

Obrigado pelo interesse. Este projeto é pequeno e opinativo de propósito:
poucas regras, cada uma com fonte, e nenhuma promessa que o eval ainda não
mediu. Contribuições que respeitam isso são bem-vindas.

## Feedback e relatos de uso

Nem tudo é PR. Os canais, do mais concreto ao mais aberto:

- **Relato de uso real** — usou num projeto, conta como foi:
  [template de relato](https://github.com/lv-craft/spec-vet/issues/new?template=relato-de-uso.yml).
  É esse relato que decide o que entra na próxima versão.
- **Bug da skill** — ela perguntou demais, gerou spec ruim ou código fora
  do padrão: [template de bug](https://github.com/lv-craft/spec-vet/issues/new?template=bug.yml).
- **Regra nova** — pelo [template de regra](https://github.com/lv-craft/spec-vet/issues/new?template=regra.yml)
  ou direto em PR com o card no formato abaixo.
- **Pergunta ou ideia solta** —
  [Discussões](https://github.com/lv-craft/spec-vet/discussions).

## A regra dura: nada de claim sem medição

Nenhum texto deste repositório — README, skill, exemplo, descrição de PR —
afirma economia de tokens, ganho de qualidade ou "código indistinguível de
sênior" como fato. Isso é hipótese e meta, testada pelo
[eval público](eval/PROTOCOL.md). Se a sua contribuição traz um número, ela
precisa trazer junto os dados brutos e o método reproduzível que gerou o
número. Número sem dado não entra.

## Propor uma regra nova

Regra nova entra como um **card**: um arquivo Markdown curto, um por regra, no
formato abaixo. Sem fonte e sem card, a regra não é discutida — gosto pessoal
não vira regra do projeto.

```markdown
---
id: NOM-001            # id único e estável; nunca reutilize nem renomeie
titulo: Nome responde o quê do domínio
fonte: <URL da fonte primária>
verificacao: lint | teste | julgamento
---

## Regra
Uma ou duas frases imperativas. O que fazer, não um ensaio sobre o tema.

## Por quê
O problema concreto que a regra evita, em no máximo um parágrafo.

## Antes / depois
Exemplo mínimo em Go, compilável, mostrando a violação e a correção.

## Exceções
Quando a regra não se aplica (se houver). "Nenhuma" também é resposta.
```

Critérios para a regra ser aceita:

- **Fonte primária**: Effective Go, Google Go Style Guide, Uber Go Style
  Guide, documentação oficial ou medição reproduzível. Post de blog opinativo
  pode motivar a proposta, mas não é a fonte.
- **Verificável**: dá para dizer como se confere — linter, teste ou julgamento
  sobre o diff com critério explícito. Regra que ninguém consegue verificar
  vira decoração.
- **Não duplica** uma regra existente; se refina uma, proponha a edição do card
  dela mantendo o mesmo `id`.
- Exemplo antes/depois compila (`go vet` limpo). Se o exemplo precisa de
  contexto para compilar, inclua o contexto mínimo no próprio bloco.

Prefixos de `id` em uso: `NOM` (nomenclatura), `COM` (comentários), `ERR`
(erros), `CON` (concorrência), `API` (superfície pública), `GRILL` (entrevista
e spec). Para um prefixo novo, proponha no PR e justifique em uma linha.

## Rodar o harness do eval

O eval é público desde a v0.1 e o protocolo completo — tarefas, condições
com/sem skill, métricas, formato dos dados brutos e comandos do harness —
está em [eval/PROTOCOL.md](eval/PROTOCOL.md). É ele a fonte da verdade; este
arquivo não duplica os comandos para não divergir dele.

Ao submeter uma execução:

1. Rode o harness exatamente como o protocolo descreve, sem ajustar tarefa,
   prompt ou métrica no meio do caminho. Se o protocolo estiver errado, abra
   uma issue propondo a correção **antes** de rodar — mudar o método depois de
   ver o resultado invalida a execução.
2. Declare modelo, versão da skill (commit) e data da execução, no formato que
   o protocolo pede.
3. Envie os dados brutos junto com o resumo. Resultado sem dado bruto não é
   publicado.
4. Não edite nem remova execução de outra pessoa, mesmo que o número seja
   feio. Resultado desfavorável publicado vale mais que resultado bonito sem
   lastro — é esse o ponto do eval ser público.

## Revisão cega

A revisão cega — desenvolvedores Go experientes classificando diffs com e sem
a skill, sem saber a origem — **ainda não está aberta**. Quando abrir, será
anunciada neste repositório com os critérios de participação e o formato de
envio. Até lá, não envie classificações avulsas: sem o protocolo fechado, elas
não são comparáveis e só geram ruído.

## PRs em geral

- Um assunto por PR; descrição dizendo o quê e por quê, em português ou inglês.
- Mudança de comportamento da skill vem com exemplo antes/depois atualizado.
- Texto novo segue o tom do projeto: direto, sem marketing inflado, sem número
  inventado.
- Ao contribuir, você concorda em licenciar sua contribuição sob a
  [licença MIT](LICENSE) do projeto.

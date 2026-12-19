# spec-vet — Java (planejado, ainda não existe)

Java é a segunda linguagem do spec-vet, depois de Go. **Ainda não há skill
Java**: este arquivo só reserva a estrutura para ela nascer no mesmo formato,
sem inventar conteúdo antes da hora.

## O que já está pronto para reusar

O núcleo agnóstico em `../../core/` foi escrito para ser compartilhado:

- `core/grill.md` — entrevista de decisões com teto (5 perguntas, 0 em tarefa
  pequena, relentless só opt-in);
- `core/spec.md` — spec mínima de uma página, aceitação como nomes de testes;
- `core/comments.md` — comentários em três camadas com orçamento verificável.

## O que falta construir (quando for a vez)

- `skills/spec-vet-java/SKILL.md` (name: spec-vet-java) — fluxo triagem → inspect → grill → spec → código →
  check → entrega, com invariantes Java no lugar dos de Go;
- `skills/spec-vet-java/references/` com cards `JAVA-*` destilados de fontes consagradas da
  linguagem, no mesmo formato dos cards `GO-*` de `skills/spec-vet/references/`;
- config de check mecânico curada equivalente ao `.golangci.yml`
  (ferramenta a decidir na época, com o mesmo critério: lista fechada,
  escolhas comentadas, fora-de-propósito declarado);
- eval próprio, antes de qualquer número ser publicado.

Até lá, quem usa Java pode aplicar o núcleo (`core/`) manualmente — mas isso é
improviso do usuário, não uma skill Java do spec-vet.

## Por que esta pasta não quebra a descoberta de skills

A descoberta do formato Agent Skills procura `skills/*/SKILL.md`. Esta pasta
não tem `SKILL.md` de propósito, então nenhum instalador (npx skills,
`gh skill`, plugin do Claude Code) a enxerga como skill — ela é só
documentação de estrutura reservada. Quando a skill Java nascer, basta
adicionar o `SKILL.md` aqui (com `name: spec-vet-java`, igual ao nome da
pasta) para ela passar a ser descoberta.

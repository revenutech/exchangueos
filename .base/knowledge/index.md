# Conhecimento — exchangeos

Todo conhecimento do módulo mora nesta pasta, e nenhum fica fora dela (Allenty 17724 a 17727). Conhecimento explica um assunto ou uma norma externa; não é regra, plano nem documentação do sistema, que ficam em `rules/`, `plans/` e `docs/`. A pasta `docs/` guarda os documentos do sistema e das funcionalidades (Allenty 17728).

- **Um assunto, uma pasta `<tema>/`**, em minúsculas com hífen. Na raiz fica só este índice, com `VERSION` e `CHANGELOG.md` se houver. Arquivo solto que já existia e é citado por código ou por outro repositório pode ficar, desde que apareça no índice.
- **Todo tema tem `README.md`** com origem, data e classe: `publico`, `interno`, `cliente` ou `licenciado`. Dado pessoal não entra.
- **Tema novo ou mexido:** uma pasta por contexto, `<tema>/<contexto>/README.md`, `VERSION`, `CHANGELOG.md` e o código `RKNW`, reservado pela sessão Allenty no DV. Material recebido vai em `<contexto>/fontes/`.
- **O que serve a mais de um módulo** mora no repositório `knowledge` e entra aqui só como ponteiro, com o código `RKNW`. Nunca por cópia.
- **`outbox/`** guarda o que esta sessão manda a outras (Allenty 6865); não é tema.

## Temas

Nenhum tema próprio: o conhecimento de câmbio mora no repositório `knowledge`, abaixo.

## Ponteiros

| Código | Assunto | Onde mora |
|--------|---------|-----------|
| `RKNW.368` | `cambio-bcb`: normas cambiais do BCB, documentos técnicos do Sistema Câmbio, fluxos de câmbio com as regras `CBF-*` e a síntese com as lacunas do exchangeos | `knowledge/plataforma/cambio-bcb/` ([índice](../../../knowledge/plataforma/cambio-bcb/index.md)); versão 1.6.0 no ramo `docs/rknw-368-cambio-bcb`, ainda fora da `main` |

Use `RKNW.368` antes de mexer em `pkg/bacen/`, `modules/compliance/`, `modules/trade/`, `modules/position/` ou nas regras `RN_FX_*`. Comece pela síntese `RKNW.368.002.01` e cite a regra `CBF-*` e a norma, não a memória.

Os outros temas da plataforma que este repositório consulta estão ligados em `.claude/knowledge/` (links locais, gerados por `knowledge/bin/liga-claude`); a lista viva é o próprio diretório.

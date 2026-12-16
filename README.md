# ARA 764 — Postmortem Assistant

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo ARA 764">

**Incidentes virando aprendizado — a caixa-preta que lê o seu postmortem, mede os tempos, desenrola a fita da timeline e aponta o que falta, sem culpar ninguém e sem nada sair da máquina.**

O ARA 764 recebe o JSON de um postmortem e devolve um relatório determinístico (regras explícitas, sem IA e sem nuvem): MTTD/MTTM/MTTR em minutos, timeline ordenada com a maior lacuna sem registro, completude dos 5 porquês e se eles chegam a uma causa sistêmica, ações vencidas/sem dono/sem prazo na data de referência, checagem *blameless* de linguagem de culpa com sugestão de reformulação, e nota 0–100 com cada dedução explicada.

![print da caixa-preta sobre a mesa de investigação](assets/print.png)

## O que ele mede

| Medida | Como |
|---|---|
| MTTD | início → detecção (minutos) |
| MTTM | detecção → mitigação (minutos) |
| MTTR | início → resolução (minutos) |
| Timeline | eventos ordenados, minutos desde o início e maior lacuna sem registro |
| 5 porquês | quantos há, se são 5+ e se o último chega a causa sistêmica (processo, alerta, automação, barreira…) |
| Ações | abertas/concluídas, vencidas vs. data de referência, sem dono, sem prazo |
| Blameless | detecta "culpado", "culpa de", "negligente", "incompetente", "erro humano", "esqueceu de"… e sugere reformulação |
| Nota | 100 menos deduções explicadas (marco ausente −6, detecção > 60 min −10, porquê faltante −4, ação vencida −6, sem dono −5, trecho de culpa −5…) |

Veredito: ≥85 **exemplar**, ≥70 **bom, com ajustes**, ≥50 **incompleto**, abaixo disso **refazer** (CLI sai com código 2).

## Exemplo real (demo)

`./bin/ara764 demo` analisa `exemplo/incidente.json` — checkout fora do ar após migração sem índice, referência fixa em 2026-12-15:

```text
CAIXA-PRETA DE INCIDENTES — ARA 764 Postmortem Assistant
Incidente: Checkout fora do ar após migração sem índice · severidade SEV-1 · referência 2026-12-15
Nota 84/100 — bom, com ajustes pontuais

Tempos: MTTD (início→detecção) 17 min · MTTM (detecção→mitigação) 46 min · MTTR (início→resolução) 158 min (2h38)

Fita da timeline (7 eventos):
  +   0 min 14:02 [deploy] Migração de pedidos aplicada em produção
  +   7 min 14:09 [sintoma] Latência do checkout sobe de 300ms para 8s
  +  17 min 14:19 [deteccao] Alerta de erros 5xx dispara e o plantão é acionado
  +  29 min 14:31 [diagnostico] Consulta sem índice identificada no banco de pedidos
  +  63 min 15:05 [mitigacao] Rollback da migração; checkout volta a responder
  + 110 min 15:52 [recuperacao] Fila de pedidos represados drenada
  + 158 min 16:40 [resolucao] Índice criado com CONCURRENTLY e latência normalizada
Maior lacuna: 48 min entre 10/12 15:52 e 10/12 16:40

5 porquês: 5 registrado(s) (completo) · chega a causa sistêmica ✓
  último: O checklist é incompleto porque o processo de migração nunca foi desenhado com barreira automática: falta de validação no CI e de alerta de latência do checkout.

Ações: 4 no total, 3 aberta(s), 1 concluída(s)
  [vencida] Adicionar EXPLAIN obrigatório ao checklist de migração (prazo 2026-12-12, dono: Rafael (plataforma))
  [sem dono] Alerta de latência p95 do checkout acima de 2s

Blameless: 1 trecho(s) para reformular:
  [erro humano em resumo] "…e 4.100 compras não concluídas. Não foi erro humano isolado: o processo de migração não exi…"
      → pergunte por que o sistema permitiu o erro e não o detectou

Deduções da nota:
  −6  1 ação(ões) vencida(s) em aberto na referência
  −5  1 ação(ões) aberta(s) sem dono
  −5  1 trecho(s) com linguagem de culpa (postmortem é blameless)
```

![gráfico da fita do incidente](assets/grafico.svg)

## Formato do incidente

```json
{
  "titulo": "Checkout fora do ar após migração sem índice",
  "severidade": "SEV-1",
  "inicio": "2026-12-10T14:02:00-03:00",
  "deteccao": "2026-12-10T14:19:00-03:00",
  "mitigacao": "2026-12-10T15:05:00-03:00",
  "resolucao": "2026-12-10T16:40:00-03:00",
  "referencia": "2026-12-15",
  "resumo": "O que aconteceu, impacto e aprendizado…",
  "eventos": [{"hora": "2026-12-10T14:02:00-03:00", "tipo": "deploy", "descricao": "…"}],
  "porques": ["porque…", "porque…"],
  "acoes": [{"titulo": "…", "dono": "Marina (banco)", "prazo": "2026-12-22", "status": "aberta"}]
}
```

Marcos e eventos em RFC3339; `referencia` e `prazo` aceitam `AAAA-MM-DD`. Status `concluida`/`feita`/`done`/`fechada` contam como ação encerrada; o resto é ação aberta.

## Como rodar (CLI)

Requer Go 1.22+ (só biblioteca padrão). O lançador compila na primeira chamada.

```bash
./bin/ara764 demo                            # postmortem determinístico de exemplo
./bin/ara764 analisar exemplo/incidente.json # analisa um arquivo (exit 2 se nota < 50)
cat incidente.json | ./bin/ara764 analisar   # ou pelo stdin
./bin/ara764 analisar --json incidente.json  # relatório em JSON (CI/scripts)
./bin/ara764 grafico assets/grafico.svg      # regenera o gráfico (determinístico)
./bin/ara764 serve                           # interface web local
./bin/ara764 --version
```

## Interface web

`./bin/ara764 serve` abre a **caixa-preta aberta sobre a mesa de investigação** em <http://127.0.0.1:7640>: caixa laranja internacional com rebites e letras stencil, placas de MTTD/MTTM/MTTR, a fita de gravação com a timeline da demo e etiquetas de evidência para ação vencida, ação sem dono e linguagem de culpa. Cole outro JSON para investigar na hora.

API JSON (só localhost):

- `GET /api/health` → `{"ok":true,"agente":"ara764","versao":"1.0.0","porta":7640}`
- `GET /api/demo` → relatório da demo
- `POST /api/analisar` com `{"incidente": {...}}` ou o objeto do incidente direto → relatório completo

## Testes

```bash
make test    # go vet + go test ./... (núcleo, blameless, demo=exemplo, gráfico=asset, servidor)
make check   # testes + gráfico byte a byte + demo + analisar o exemplo (texto e JSON)
make assets  # regenera print.png e demo.gif (PIL)
```

## Privacidade

Tudo roda localmente: servidor só em `127.0.0.1:7640`, sem rede externa, sem CDN, sem telemetria e sem dependências além da biblioteca padrão do Go. O postmortem da sua empresa não sai da sua mesa de investigação.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).

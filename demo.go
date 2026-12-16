package main

// IncidenteDemoJSON é idêntico a exemplo/incidente.json (conferido em
// teste): incidente fictício fixo, referência fixa, tudo offline.
const IncidenteDemoJSON = `{
  "titulo": "Checkout fora do ar após migração sem índice",
  "severidade": "SEV-1",
  "inicio": "2026-12-10T14:02:00-03:00",
  "deteccao": "2026-12-10T14:19:00-03:00",
  "mitigacao": "2026-12-10T15:05:00-03:00",
  "resolucao": "2026-12-10T16:40:00-03:00",
  "referencia": "2026-12-15",
  "resumo": "A migração das 14:02 criou uma consulta sem índice na tabela de pedidos; o checkout ficou lento e depois indisponível por 2h38, com cerca de 4.100 compras não concluídas. Não foi erro humano isolado: o processo de migração não exigia análise de plano de consulta nem tinha alerta de latência do checkout.",
  "eventos": [
    {"hora": "2026-12-10T14:02:00-03:00", "tipo": "deploy", "descricao": "Migração de pedidos aplicada em produção"},
    {"hora": "2026-12-10T14:09:00-03:00", "tipo": "sintoma", "descricao": "Latência do checkout sobe de 300ms para 8s"},
    {"hora": "2026-12-10T14:19:00-03:00", "tipo": "deteccao", "descricao": "Alerta de erros 5xx dispara e o plantão é acionado"},
    {"hora": "2026-12-10T14:31:00-03:00", "tipo": "diagnostico", "descricao": "Consulta sem índice identificada no banco de pedidos"},
    {"hora": "2026-12-10T15:05:00-03:00", "tipo": "mitigacao", "descricao": "Rollback da migração; checkout volta a responder"},
    {"hora": "2026-12-10T15:52:00-03:00", "tipo": "recuperacao", "descricao": "Fila de pedidos represados drenada"},
    {"hora": "2026-12-10T16:40:00-03:00", "tipo": "resolucao", "descricao": "Índice criado com CONCURRENTLY e latência normalizada"}
  ],
  "porques": [
    "O checkout ficou indisponível porque as consultas de pedidos passaram a varrer a tabela inteira.",
    "A varredura aconteceu porque a migração adicionou um filtro novo sem o índice correspondente.",
    "O índice faltou porque a revisão da migração olhou só o schema, não o plano de consulta.",
    "A revisão não olhou o plano porque o checklist de migração não pede EXPLAIN em tabela grande.",
    "O checklist é incompleto porque o processo de migração nunca foi desenhado com barreira automática: falta de validação no CI e de alerta de latência do checkout."
  ],
  "acoes": [
    {"titulo": "Criar índice em pedidos com CONCURRENTLY", "dono": "Marina (banco)", "prazo": "2026-12-10", "status": "concluida"},
    {"titulo": "Adicionar EXPLAIN obrigatório ao checklist de migração", "dono": "Rafael (plataforma)", "prazo": "2026-12-12", "status": "aberta"},
    {"titulo": "Alerta de latência p95 do checkout acima de 2s", "dono": "", "prazo": "2026-12-20", "status": "aberta"},
    {"titulo": "Validação de migração no CI com plano de consulta", "dono": "Marina (banco)", "prazo": "2026-12-22", "status": "em andamento"}
  ]
}
`

func RelatorioDemo() Relatorio {
	rel, err := AnalisarJSON([]byte(IncidenteDemoJSON))
	if err != nil {
		panic(err)
	}
	return rel
}

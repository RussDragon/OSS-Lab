Категория 1: Single-shot (1 вызов LLM, фиксированный контекст)
Суть: один запрос к LLM; контекст задаём мы (обычно ±20 строк); цель — минимальная цена/латентность.
* E1 Zero-shot baseline: простой промпт, строгий JSON.
* E1.1 Few-shot: промпт + примеры (in-context examples) для стабилизации формата/логики.
* E2 Advanced single-shot (Role + CoT + trimodal verdict): роль, CoT-инструкция и TP/FP/NONE (у вас уже есть).
* E3 SGR single-shot: schema-guided output (evidence_lines, assumptions, verdict, confidence) с обязательной привязкой к строкам контекста.
* E5 Rule-aware single-shot: добавление нормализованной справки по правилу/категории (CWE/паттерны правила).

Категория 2: Multi-step deterministic (2–3 вызова LLM, без агентности)
Суть: граф фиксирован, LLM не “ходит” по коду сама; цель — поднять качество за счёт проверки/суда.
* E4 Enhancer + Judge: дешёвая модель структурирует фактуру/риски, “судья” (ризонинг/большая) выносит вердикт TP/FP/NONE.
* E6 Reflexion / Critic: второй проход-критик, который пытается опровергнуть вывод; при слабом доказательстве понижает до NONE.

Категория 3: Static context engineering (контекст лучше, LLM та же)
Суть: LLM остаётся pipeline‑модулем (E1–E6), но “глаза” улучшаем мы, подмешивая нужный код без агентной петли.
* E9 Context ablation: ±20 / ±50 / ±200 / whole-file на выбранных single-shot (E2/E3) — цена/качество/NONE-rate.
* E7 Grep/calls expansion: grep/regex‑поиск валидаторов/санитайзеров/обёрток + подклейка тел функций в промпт.
* E8 AST-lite expansion: tree-sitter/AST “enclosing function” + 1-hop вызовы (сигнатуры/тела) как компактный контекст.

Категория 4: Agentic (динамический сбор контекста через tools)
Суть: LLM сама решает, что читать; контекст добывается через read-only инструменты и лимиты бюджета.
* E10 qwen-coder agent + local corp: агентный режим (tools: read_file, опционально search_symbol), лимиты на итерации/чтения.
* E11 opencode agent + local corp: альтернативный оркестратор.
* E12 opencode agent + cloud large (Oracle): верхняя граница качества (и “судья” для спорных кейсов).
* E13 Custom read-only tool-calling agent (Go): самописный агент, строгие guardrails, трассировка шагов.

Категория 5: Hybrid / Cost-aware orchestration (роутинг между категориями)
Суть: мета-уровень, который комбинирует лучшие ячейки матрицы.
* E14 Cost-aware cascade: старт с дешёвого E2/E3; если verdict=NONE или confidence<T/high-risk rule — эскалация на E4 или на агента E10–E13.

Категория 6: Closed-loop prompt evolution (автоэволюция промптов)
Суть: есть eval harness + анализ ошибок + автоматическое изменение промпта/правил. В докладе описан именно такой замкнутый цикл и проблемы дедупликации/непротиворечивости правил.
* E15 Prompt Evolver (single-shot):Вход: ошибки (FP→TP, TP→FP, TP/FP→NONE) на датасете + сырой ответ/evidence.Выход: патч к prompts/pipelines/*.tmpl (добавить правило, пример, уточнение).Цель: максимизировать Automation Rate при ограничении на FN (не терять TP).
* E16 Prompt Compactor/Deduplicator:“Ремонт” промпта после нескольких поколений: дедуп правил, устранение противоречий, укорочение (чтобы не упираться в токены), как отмечалось в опыте эволюции. Цель: держать качество при меньшем числе токенов/меньшей “хрупкости”.

Категория 7: Tool engineering for agents (умные инструменты вместо тупого read_file)
Суть: в ERC3 упирались в сотни вызовов tool и решали это кастомными инструментами; для вашего кейса это напрямую повышает скорость и снижает стоимость agentic‑подходов.
* E17 Smart Tools v1 (agent efficiency):Добавить tools: search_symbol, find_callers, extract_function_ast, extract_imports, grep_pattern.Метрики: avg tool calls per finding, avg latency, resolve-rate (TP/FP без NONE) при фиксированном бюджете шагов.

Категория 8: Budget/guardrails ablation (управление агентом как системой)
Суть: системно померить, где агент “перепахивает” репо и как его ограничивать.
* E18 Agent budget study:Варьировать: max_iterations, max_files_read, max_lines_total, max_tokens, “stop when evidence found”.Метрики: resolve-rate, FN-rate, cost/latency, tail latency (p95/p99).
<script>
  import { onMount } from 'svelte'
  import { apiGet } from '../api.js'
  import { viewMode } from '../stores/documents.js'
  import { memoryTimeLabel, memoryDays, memoryRangeLabel } from '../stores/memories.js'

  // memories: Calendário de Memórias — places each Memória on its Data da
  // Memória (not created_at) and honors the sidebar Ativos/Arquivados/Todos.
  let { memories = false } = $props()

  let today = new Date()
  let year = $state(today.getFullYear())
  let month = $state(today.getMonth() + 1)
  let calData = $state([]) // [{day, documents: [{id, title, icon, time?}]}]
  let undated = $state([]) // memories mode: Memórias of this month with no day
  let selectedDay = $state(null)
  let loading = $state(true)
  let allMemories = null // memories mode: full list, fetched once per view

  const WEEKDAYS = ['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb']
  const MONTHS = ['', 'Janeiro', 'Fevereiro', 'Março', 'Abril', 'Maio', 'Junho',
    'Julho', 'Agosto', 'Setembro', 'Outubro', 'Novembro', 'Dezembro']

  onMount(() => {
    if (!memories) { loadMonth(); return }
    // ponytail: whole Memória list in one GET, sliced per month client-side; a per-month endpoint if the MC grows to thousands.
    return viewMode.subscribe(v => {
      allMemories = null
      apiGet('/api/memories' + (v && v !== 'active' ? `?view=${v}` : ''))
        .then(list => { allMemories = list; loadMonth() })
    })
  })

  async function loadMonth() {
    selectedDay = null
    if (memories) {
      if (!allMemories) return
      // Server order is the MC tree order: chronological inside a day. A
      // multi-day Memória marks every day it covers, even ones in a later
      // month/year; on those days it comes first, as it was already running.
      undated = allMemories.filter(m => m.year === year && m.month === month && m.day == null).map(toItem)
      const days = new Map()
      for (const m of allMemories) {
        for (const [i, d] of memoryDays(m).entries()) {
          if (d.year !== year || d.month !== month) continue
          if (!days.has(d.day)) days.set(d.day, { day: d.day, documents: [], running: [] })
          const bucket = days.get(d.day)
          ;(i === 0 ? bucket.documents : bucket.running).push(toItem(m))
        }
      }
      calData = [...days.values()].map(b => ({ day: b.day, documents: [...b.running, ...b.documents] }))
      loading = false
      return
    }
    loading = true
    try {
      calData = await apiGet(`/api/calendar/${year}/${month}`)
    } finally {
      loading = false
    }
  }

  function toItem(m) {
    const time = [memoryTimeLabel(m), memoryRangeLabel(m)].filter(Boolean).join(' · ')
    return { id: m.id, title: m.title || 'Sem título', icon: m.icon || 'bx-calendar-event', time }
  }

  function prevMonth() {
    if (month === 1) { month = 12; year-- } else { month-- }
    loadMonth()
  }

  function nextMonth() {
    if (month === 12) { month = 1; year++ } else { month++ }
    loadMonth()
  }

  // Build grid
  function buildGrid() {
    const firstDay = new Date(year, month - 1, 1).getDay()
    const daysInMonth = new Date(year, month, 0).getDate()
    const grid = []
    // Leading empty cells
    for (let i = 0; i < firstDay; i++) grid.push(null)
    for (let d = 1; d <= daysInMonth; d++) grid.push(d)
    // Trailing empty cells for full weeks
    while (grid.length % 7 !== 0) grid.push(null)
    return grid
  }

  function docsForDay(day) {
    return calData.find(e => e.day === day)?.documents || []
  }

  function selectDay(day) {
    selectedDay = selectedDay === day ? null : day
  }
</script>

<div class="cal-wrap">
  <!-- Header -->
  <div class="cal-header">
    <button class="icon-btn" onclick={prevMonth} aria-label="Mês anterior">‹</button>
    <h2 class="cal-title">{MONTHS[month]} {year}</h2>
    <button class="icon-btn" onclick={nextMonth} aria-label="Próximo mês">›</button>
  </div>

  {#if loading}
    <div class="empty-state"><div class="spinner"></div></div>
  {:else}
    <!-- Weekday headers -->
    <div class="calendar-grid weekday-header">
      {#each WEEKDAYS as wd}
        <div class="weekday-label">{wd}</div>
      {/each}
    </div>

    <!-- Day cells -->
    <div class="calendar-grid">
      {#each buildGrid() as day}
        {#if day === null}
          <div class="cal-day empty"></div>
        {:else}
          {@const docs = docsForDay(day)}
          <button
            class="cal-day {docs.length > 0 ? 'has-docs' : ''} {selectedDay === day ? 'selected' : ''}"
            onclick={() => selectDay(day)}
            aria-label="{day}/{month}/{year}, {docs.length} documentos"
          >
            <span>{day}</span>
            {#if docs.length > 0}<span class="dot"></span>{/if}
          </button>
        {/if}
      {/each}
    </div>

    <!-- Selected day documents -->
    {#if selectedDay !== null}
      {@const docs = docsForDay(selectedDay)}
      <div class="day-docs">
        <h3>{selectedDay} de {MONTHS[month]}</h3>
        {#if docs.length === 0}
          <p class="muted">{memories ? 'Nenhuma Memória neste dia.' : 'Nenhum documento criado neste dia.'}</p>
        {:else}
          {#each docs as doc}
            <a class="day-doc-link" href="#{`/doc/${doc.id}`}">
              <i class="bx {doc.icon || 'bx-file-blank'}"></i>
              {#if doc.time}<span class="time">{doc.time}</span>{/if}
              {doc.title}
            </a>
          {/each}
        {/if}
      </div>
    {/if}

    {#if memories && undated.length > 0}
      <div class="day-docs">
        <h3>Neste mês, sem dia</h3>
        {#each undated as doc}
          <a class="day-doc-link" href="#{`/doc/${doc.id}`}">
            <i class="bx {doc.icon}"></i> {doc.title}
          </a>
        {/each}
      </div>
    {/if}
  {/if}
</div>

<style>
  .cal-wrap {
    padding: 1.5rem 2rem;
    max-width: 600px;
    margin: 0 auto;
    width: 100%;
  }

  .cal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 1rem;
  }

  .cal-title { font-size: 1.125rem; font-weight: 600; }

  .weekday-header { margin-bottom: 2px; }
  .weekday-label {
    text-align: center;
    font-size: .75rem;
    font-weight: 600;
    color: var(--text-muted);
    padding: .25rem 0;
  }

  .cal-day {
    aspect-ratio: 1;
    min-height: 40px;
    border-radius: var(--radius);
    background: none;
    border: none;
    cursor: pointer;
    font-size: .9rem;
    color: var(--text);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 2px;
  }
  .cal-day:hover { background: var(--bg-hover); }
  .cal-day.has-docs { color: var(--accent); font-weight: 600; }
  .cal-day.selected { background: var(--bg-active); }
  .cal-day.empty { cursor: default; }

  .day-docs {
    margin-top: 1.25rem;
    padding: .75rem;
    background: var(--bg-panel);
    border-radius: var(--radius-lg);
    border: 1px solid var(--border);
    max-height: 260px;
    overflow-y: auto;
    scrollbar-width: thin;
  }

  .day-docs h3 { font-size: .9rem; margin-bottom: .5rem; }

  .day-doc-link {
    display: flex;
    align-items: center;
    gap: .375rem;
    padding: .3rem 0;
    font-size: .9rem;
    color: var(--text);
    cursor: pointer;
  }
  .day-doc-link:hover { color: var(--accent); }

  .muted { color: var(--text-muted); font-size: .875rem; }
  .time { color: var(--text-muted); font-size: .8rem; font-variant-numeric: tabular-nums; }
</style>

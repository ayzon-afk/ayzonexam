<script lang="ts">
  import { onMount } from 'svelte'
  import Head from '../../components/Head.svelte'
  import Skeleton from '../../components/Skeleton.svelte'
  import Summary from './Summary.svelte'
  import Task from './Task.svelte'
  import { api, type DrillResult, type DrillToday } from '../../lib/api'
  import { t, type Key } from '../../lib/i18n/index.svelte'

  // Тренажёр «Мои ошибки»: задания дня по одному, затем итог. Уже отвеченные за день не показываются снова.
  let day = $state<DrillToday | null>(null)
  let failed = $state(false)
  let pos = $state(0) // номер текущего задания; 0 — все сделаны, итог
  let result = $state<DrillResult | null>(null)
  let busy = $state(false)

  const task = $derived(day?.tasks.find((x) => x.pos === pos) ?? null)
  const own = $derived(day?.tasks.some((x) => x.source !== 'bank') ?? false)

  function nextOpen(d: DrillToday): number {
    return d.tasks.find((x) => x.given === null)?.pos ?? 0
  }

  onMount(async () => {
    try {
      day = await api.drill()
      pos = nextOpen(day)
    } catch {
      failed = true
    }
  })

  async function answer(value: string) {
    if (!day || !task) return
    busy = true
    try {
      result = await api.drillAnswer(task.pos, value)
      task.given = value
      task.correct = result.correct
      day.done = result.done
      day.right = result.right
      day.streak = result.streak
    } catch {
      failed = true
    } finally {
      busy = false
    }
  }

  function next() {
    if (!day) return
    result = null
    pos = nextOpen(day)
  }
</script>

<Head title={t('drill.title')} demo={false} />

{#if failed}
  <p class="error">{t('app.error')}</p>
{:else if !day}
  <Skeleton rows={3} />
{:else if task}
  <div class="top">
    <p class="hint">{task.pos > day.total ? t('drill.bonus') : t('drill.progress', { i: task.pos, n: day.total })}</p>
    <p class="tag">{t(`drill.src.${task.source}` as Key)}</p>
  </div>
  <div class="bar" role="progressbar" aria-valuenow={day.done} aria-valuemin="0" aria-valuemax={day.total}>
    {#each day.tasks as x (x.pos)}
      <i class:ok={x.correct === true} class:bad={x.correct === false} class:now={x.pos === pos}></i>
    {/each}
  </div>
  {#key task.pos}
    <Task {task} {result} {busy} onsubmit={answer} />
  {/key}
  {#if result}
    <button class="btn" onclick={next}>{nextOpen(day) ? t('drill.next') : t('drill.toResult')}</button>
  {/if}
  {#if !own && task.pos === 1 && !result}<p class="hint note">{t('drill.noOwn')}</p>{/if}
{:else}
  <Summary streak={day.streak} />
{/if}

<style>
  .top {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: baseline;
    gap: 4px 12px;
  }

  .bar {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(0, 1fr));
    gap: 6px;
  }

  .bar i {
    height: 6px;
    border-radius: 3px;
    background: var(--section);
    box-shadow: inset 0 0 0 1px var(--separator);
  }

  .bar .now {
    box-shadow: inset 0 0 0 2px var(--accent);
  }

  .bar .ok {
    background: var(--ok);
    box-shadow: none;
  }

  .bar .bad {
    background: var(--danger);
    box-shadow: none;
  }

  .note {
    text-align: center;
  }
</style>

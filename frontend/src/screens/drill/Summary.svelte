<script lang="ts">
  import { onMount } from 'svelte'
  import Skeleton from '../../components/Skeleton.svelte'
  import { api, type DrillStreak, type DrillSummary, type DrillTopicStat } from '../../lib/api'
  import { t, type Key } from '../../lib/i18n/index.svelte'

  // Итог дня: «сегодня 4 из 5», серия дней и темы ошибок — сколько ещё повторяется и как изменилось за 2 недели.
  let { streak }: { streak: DrillStreak } = $props()
  let sum = $state<DrillSummary | null>(null)
  let failed = $state(false)

  onMount(() => {
    api.drillSummary().then((s) => (sum = s), () => (failed = true))
  })

  function trend(x: DrillTopicStat): { text: string; good: boolean | null } | null {
    if (x.change === null) return null
    if (x.change < 0) return { text: t('drill.less', { p: -x.change }), good: true }
    if (x.change > 0) return { text: t('drill.more', { p: x.change }), good: false }
    return { text: t('drill.same'), good: null }
  }
</script>

{#if failed}
  <p class="error">{t('app.error')}</p>
{:else if !sum}
  <Skeleton rows={3} />
{:else}
  <div class="card score">
    <p class="big">{t('drill.score', { r: sum.today.right, n: sum.today.total })}</p>
    <div class="dots">
      {#each sum.today.tasks.filter((x) => x.pos <= sum!.today.total) as x (x.pos)}
        <i class:ok={x.correct === true} class:bad={x.correct === false}></i>
      {/each}
    </div>
    {#if streak.days > 0}<p class="fire">🔥 {t('streak.title')}: {t('streak.days', { n: streak.days })}</p>{/if}
    <p class="hint">{t('drill.tomorrow')}</p>
  </div>

  <div class="sect"><h2>{t('drill.topics')}</h2></div>
  {#if sum.topics.length === 0}
    <p class="card hint">{t('drill.noTopics')}</p>
  {:else}
    <ul class="card rows">
      {#each sum.topics as x (x.topic)}
        {@const tr = trend(x)}
        <li class="topic">
          <strong>{t(`drill.topic.${x.topic}` as Key)}</strong>
          {#if tr}<span class:up={tr.good === true} class:down={tr.good === false} class:tag={tr.good === null}>{tr.text}</span>{/if}
          <span class="tag">{t('drill.counts', { a: x.active, l: x.learned })}</span>
        </li>
      {/each}
    </ul>
    {#if sum.learned > 0}<p class="hint center">{t('drill.learnedTotal', { n: sum.learned })}</p>{/if}
  {/if}
  <p class="hint center">{t('drill.rule')}</p>
{/if}

<style>
  .score {
    display: grid;
    justify-items: center;
    gap: 10px;
    text-align: center;
  }

  .big {
    font-size: 26px;
    font-weight: 700;
    color: var(--score);
  }

  .fire {
    font-weight: 600;
  }

  .dots {
    display: flex;
    gap: 6px;
  }

  i {
    width: 28px;
    height: 8px;
    border-radius: 4px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--separator);
  }

  .ok {
    background: var(--ok);
    box-shadow: none;
  }

  .bad {
    background: var(--danger);
    box-shadow: none;
  }

  .topic {
    display: grid;
    gap: 2px;
    padding: 12px 0;
    overflow-wrap: anywhere;
  }

  .center {
    text-align: center;
  }
</style>

<script lang="ts">
  import { onMount } from 'svelte'
  import Icon from './Icon.svelte'
  import { api, type DrillToday } from '../lib/api'
  import { t } from '../lib/i18n/index.svelte'
  import { go } from '../lib/nav.svelte'

  // Карточка на главной: «5 заданий на сегодня», сколько сделано и серия дней. Нет ответа сервера — карточки нет.
  let day = $state<DrillToday | null>(null)

  onMount(() => {
    api.drill().then((d) => (day = d), () => {})
  })

  const finished = $derived(day !== null && day.total > 0 && day.done === day.total)
</script>

{#if day && day.total > 0}
  <button class="card drill" class:finished onclick={() => go({ s: 'drill' })}>
    <span class="ico"><Icon name="repeat" /></span>
    <span class="grow">
      <strong>
        {t('drill.card')}
        {#if day.streak.days > 0}<span class="fire" title={t('streak.title')}>🔥 {day.streak.days}</span>{/if}
      </strong>
      <span class="tag">{finished ? t('drill.score', { r: day.right, n: day.total }) : t('drill.cardHint')}</span>
      <span class="dots" aria-label={t('drill.score', { r: day.done, n: day.total })}>
        {#each day.tasks.filter((x) => x.pos <= day!.total) as task (task.pos)}
          <i class:ok={task.correct === true} class:bad={task.correct === false}></i>
        {/each}
      </span>
    </span>
    <span class="btn btn-small">{finished ? '✓' : day.done ? t('drill.continue') : t('drill.start')}</span>
  </button>
{/if}

<style>
  .drill {
    display: flex;
    align-items: center;
    gap: 12px;
    text-align: left;
    border: 1.5px solid var(--accent);
  }

  .finished {
    border-color: var(--separator);
  }

  .grow {
    display: grid;
    gap: 3px;
    min-width: 0;
  }

  strong {
    font-size: 17px;
  }

  .fire {
    margin-left: 6px;
    font-size: 15px;
    white-space: nowrap;
  }

  .ico {
    display: grid;
    place-items: center;
    width: 42px;
    height: 42px;
    border-radius: 12px;
    background: color-mix(in srgb, var(--accent) 14%, transparent);
    color: var(--accent);
    flex: none;
  }

  .dots {
    display: flex;
    gap: 5px;
    margin-top: 3px;
  }

  i {
    width: 18px;
    height: 6px;
    border-radius: 3px;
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

  .btn {
    flex: none;
  }
</style>

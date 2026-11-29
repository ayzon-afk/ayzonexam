<script lang="ts">
  import { onMount } from 'svelte'
  import Head from '../../components/Head.svelte'
  import Skeleton from '../../components/Skeleton.svelte'
  import Badges from './Badges.svelte'
  import { api, type SlangItem, type SlangTopic } from '../../lib/api'
  import { t, type Key } from '../../lib/i18n/index.svelte'
  import { go } from '../../lib/nav.svelte'

  // «Как говорят американцы»: слово дня и все фразы с отбором по уровню и теме.
  let phrases = $state<SlangItem[] | null>(null)
  let word = $state<SlangItem | null>(null)
  let failed = $state(false)
  let level = $state<'' | SlangItem['level']>('')
  let topic = $state<'' | SlangTopic>('')

  const levels = ['', 'A2', 'B1', 'B2'] as const
  const topics: SlangTopic[] = ['greetings', 'fillers', 'reactions', 'agree', 'feelings', 'plans', 'people', 'everyday']
  const shown = $derived((phrases ?? []).filter((p) => (!level || p.level === level) && (!topic || p.topic === topic)))

  onMount(() => {
    api.slang().then(
      (r) => ((phrases = r.phrases), (word = r.word)),
      () => (failed = true),
    )
  })
</script>

<Head title={t('slang.title')} sub={t('slang.sub')} demo={false} />

<p class="card warn">⚠️ {t('slang.warn')}</p>

{#if failed}
  <p class="error">{t('app.error')}</p>
{:else if !phrases}
  <Skeleton rows={5} />
{:else}
  {#if word}
    <button class="card word" onclick={() => go({ s: 'slangCard', id: word!.id })}>
      <span class="tag">{t('slang.word')}</span>
      <strong>{word.phrase}</strong>
      <span class="hint">{word.meaning}</span>
    </button>
  {/if}

  <div class="seg" role="tablist">
    {#each levels as l (l)}
      <button role="tab" aria-selected={level === l} class:on={level === l} onclick={() => (level = l)}>{l || t('slang.allLevels')}</button>
    {/each}
  </div>
  <div class="chips">
    <button class:on={topic === ''} onclick={() => (topic = '')}>{t('slang.allLevels')}</button>
    {#each topics as tp (tp)}
      <button class:on={topic === tp} onclick={() => (topic = tp)}>{t(`slang.topic.${tp}` as Key)}</button>
    {/each}
  </div>

  {#if shown.length === 0}
    <p class="card hint">{t('slang.empty')}</p>
  {:else}
    <ul class="card rows">
      {#each shown as p (p.id)}
        <li>
          <button class="row" onclick={() => go({ s: 'slangCard', id: p.id })}>
            <span class="grow">
              <strong>{p.phrase}</strong>
              <span class="tag">{p.meaning}</span>
              <Badges {p} />
            </span>
            <span class="chev" aria-hidden="true">›</span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
{/if}

<style>
  .warn {
    font-size: 14px;
    background: color-mix(in srgb, #f0a020 14%, var(--section));
  }

  .word {
    display: grid;
    gap: 2px;
    text-align: left;
    background: var(--grad);
    color: #fff;
  }

  .word .tag,
  .word .hint {
    color: #fff;
    opacity: 0.9;
  }

  .word strong {
    font-size: 24px;
  }

  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .chips button {
    min-height: 34px;
    padding: 4px 12px;
    border: 1px solid var(--separator);
    border-radius: 17px;
    background: var(--section);
    font-size: 14px;
  }

  .chips .on {
    border-color: var(--accent);
    background: var(--accent);
    color: var(--accent-text);
  }

  .row .grow {
    display: grid;
    gap: 3px;
  }
</style>

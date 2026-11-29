<script lang="ts">
  import { onMount } from 'svelte'
  import BackBar from '../../components/BackBar.svelte'
  import Skeleton from '../../components/Skeleton.svelte'
  import Badges from './Badges.svelte'
  import { api, type SlangCard } from '../../lib/api'
  import { t } from '../../lib/i18n/index.svelte'
  import { back, type Route } from '../../lib/nav.svelte'
  import { sayPhrase } from '../../lib/speak'

  // Карточка фразы: произношение, перевод на русский и узбекский, когда говорят, пример диалога, пометки
  // «в Writing не использовать» (всегда) и «можно на Speaking», кнопка «Повторять».
  let { r }: { r: Extract<Route, { s: 'slangCard' }> } = $props()

  let card = $state<SlangCard | null>(null)
  let failed = $state(false)
  let busy = $state(false)

  const lines = $derived((card?.dialog ?? '').split('\n').map((l) => {
    const [who, ...rest] = l.split(': ')
    return { who, text: rest.join(': ') }
  }))

  onMount(() => {
    api.slangCard(r.id).then((c) => (card = c), () => (failed = true))
  })

  async function learn() {
    if (!card || busy) return
    busy = true
    try {
      card = await api.slangLearn(card.id)
    } catch {
      // не вышло — кнопка останется, можно нажать снова
    } finally {
      busy = false
    }
  }
</script>

<BackBar onback={back} />

{#if failed}
  <p class="error">{t('app.error')}</p>
{:else if !card}
  <Skeleton rows={4} />
{:else}
  <section class="card head">
    <h1>{card.phrase}</h1>
    <Badges p={card} />
    <button class="btn btn-small listen" onclick={() => sayPhrase(card!.id, card!.phrase)}>▶ {t('slang.listen')}</button>
  </section>

  <ul class="card rows">
    <li class="tr"><span class="tag">{t('slang.ru')}</span><strong>{card.translations.ru}</strong></li>
    <li class="tr"><span class="tag">{t('slang.uz')}</span><strong>{card.translations.uz}</strong></li>
  </ul>

  <section class="card text">
    <h2>{t('slang.when')}</h2>
    <p>{card.usage}</p>
    <h2>{t('slang.example')}</h2>
    <div class="dialog">
      {#each lines as l, i (i)}
        <p><b>{l.who}:</b> {l.text}</p>
      {/each}
    </div>
  </section>

  <p class="card warn">⚠️ {t('slang.warn')}</p>
  {#if card.speaking}<p class="card ok">🎤 {t('slang.speakingHint')}</p>{/if}

  {#if card.status === ''}
    <button class="btn" disabled={busy} onclick={learn}>{t('slang.learn')}</button>
    <p class="hint center">{t('slang.learnHint')}</p>
  {:else}
    <p class="card center done">{card.status === 'learned' ? t('slang.learned') : t('slang.learning')}</p>
  {/if}
{/if}

<style>
  .head {
    display: grid;
    justify-items: center;
    gap: 10px;
    text-align: center;
  }

  h1 {
    font-size: 30px;
    overflow-wrap: anywhere;
  }

  .listen {
    padding: 0 18px;
  }

  .tr {
    display: grid;
    gap: 2px;
    padding: 12px 0;
    overflow-wrap: anywhere;
  }

  .text {
    display: grid;
    gap: 8px;
    overflow-wrap: anywhere;
  }

  h2 {
    font-size: 15px;
    color: var(--hint);
  }

  .dialog {
    display: grid;
    gap: 6px;
    padding: 10px 12px;
    border-radius: 12px;
    background: var(--surface);
    font-style: italic;
  }

  .warn {
    font-size: 14px;
    background: color-mix(in srgb, #f0a020 14%, var(--section));
  }

  .ok {
    font-size: 14px;
    background: color-mix(in srgb, var(--ok) 12%, var(--section));
  }

  .center {
    text-align: center;
  }

  .done {
    font-weight: 600;
    color: var(--ok);
  }
</style>

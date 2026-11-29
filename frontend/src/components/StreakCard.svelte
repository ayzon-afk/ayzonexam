<script lang="ts">
  import { onMount } from 'svelte'
  import { api, type DrillStreak } from '../lib/api'
  import { t } from '../lib/i18n/index.svelte'
  import { go } from '../lib/nav.svelte'

  // Профиль: серия дней (день засчитан, когда сделаны 5 заданий тренажёра) и напоминания ботом — выключаются здесь.
  let st = $state<DrillStreak | null>(null)
  let busy = $state(false)

  onMount(() => {
    api.drillStreak().then((s) => (st = s), () => {})
  })

  async function toggle() {
    if (!st || busy) return
    busy = true
    try {
      st = await api.drillRemind(!st.remind)
    } catch {
      // не вышло — переключатель остаётся как был
    } finally {
      busy = false
    }
  }
</script>

{#if st}
  <section class="card streak">
    <button class="head" onclick={() => go({ s: 'drill' })}>
      <span class="fire" aria-hidden="true">🔥</span>
      <span class="grow">
        <span class="hint">{t('streak.title')}</span>
        <strong>{t('streak.days', { n: st.days })}</strong>
        <span class="tag">{st.today ? t('streak.today') : t('streak.todo')}</span>
        {#if st.used_freeze}<span class="tag">{t('streak.frozen')}</span>{/if}
        {#if st.freeze}<span class="tag">{t('streak.freezes', { n: st.freezes })}</span>{/if}
      </span>
      <span class="chev" aria-hidden="true">›</span>
    </button>
    <button class="row" role="switch" aria-checked={st.remind} disabled={busy} onclick={toggle}>
      <span class="grow">{t('streak.remind')}<span class="tag">{t('streak.remindHint')}</span></span>
      <span class="switch" class:on={st.remind}></span>
    </button>
  </section>
{/if}

<style>
  .streak {
    display: grid;
    gap: 6px;
    padding-bottom: 6px;
  }

  .head {
    display: flex;
    align-items: center;
    gap: 12px;
    text-align: left;
  }

  .fire {
    font-size: 32px;
    line-height: 1;
  }

  strong {
    display: block;
    font-size: 22px;
  }

  .row {
    border-top: 1px solid var(--separator);
  }

  .switch {
    position: relative;
    flex: none;
    width: 46px;
    height: 28px;
    border-radius: 14px;
    background: var(--separator);
    transition: background 0.15s;
  }

  .switch::after {
    content: '';
    position: absolute;
    top: 3px;
    left: 3px;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 1px 3px rgb(0 0 0 / 0.25);
    transition: transform 0.15s;
  }

  .on {
    background: var(--ok);
  }

  .on::after {
    transform: translateX(18px);
  }
</style>

<script lang="ts">
  import { onMount } from 'svelte'
  import Loader from '../../components/Loader.svelte'
  import { api, type Rewrite, type RewriteView } from '../../lib/api'
  import { formatBand } from '../../lib/exam'
  import { t } from '../../lib/i18n/index.svelte'

  // «Перепиши на 7.0»: у каждого слабого предложения (где разбор нашёл ошибки) — кнопка «Как звучало бы на 7.0».
  // Первое нажатие просит AI переписать все сразу (один запрос, сохраняется), остальные открываются мгновенно.
  let { id }: { id: number } = $props()

  let v = $state<RewriteView | null>(null)
  let busy = $state(false)
  let failed = $state(false)
  let open = $state<Record<number, boolean>>({})

  const target = $derived(v ? formatBand(v.target) : '')
  // Строки: переписанные, а до этого — слабые предложения ученика.
  const rows = $derived<Rewrite[]>(v?.items ?? (v?.sentences ?? []).map((s) => ({ original: s, rewrite: '', changes: [] })))

  onMount(() => {
    api.rewrite(id).then((r) => (v = r), () => {})
  })

  async function show(i: number | null) {
    if (!v || busy) return
    failed = false
    if (!v.items) {
      busy = true
      try {
        v = await api.rewriteNow(id)
      } catch {
        failed = true
        return
      } finally {
        busy = false
      }
    }
    if (i === null) v.items?.forEach((_, j) => (open[j] = true))
    else open[i] = !open[i]
  }
</script>

{#if v}
  <h2 class="section">{t('rewrite.title', { band: target })}</h2>
  <section class="card stack">
    {#if rows.length}
      <p class="hint">{t('rewrite.hint')}</p>
      {#each rows as row, i (i)}
        <div class="item">
          <p class="mine">{row.original}</p>
          {#if open[i] && row.rewrite}
            <p class="better">{row.rewrite}</p>
            {#if row.changes.length}
              <p class="tag">{t('rewrite.changed')}</p>
              <ul>
                {#each row.changes as c, j (j)}<li>{c}</li>{/each}
              </ul>
            {/if}
          {/if}
          <button class="btn btn-small" disabled={busy} onclick={() => show(i)}>
            {open[i] ? '▲' : '✨'} {t('rewrite.btn', { band: target })}
          </button>
        </div>
      {/each}
    {:else}
      <button class="btn" disabled={busy} onclick={() => show(null)}>✨ {t('rewrite.pick', { band: target })}</button>
    {/if}
    {#if busy}
      <Loader />
      <p class="hint center">{t('rewrite.busy')}</p>
    {/if}
    {#if failed}<p class="error center">{t('rewrite.failed')}</p>{/if}
  </section>
{/if}

<style>
  /* Как заголовки разделов разбора (Result.svelte). */
  h2 {
    margin-top: 4px;
    font-size: 16px;
    font-weight: 600;
  }

  .item {
    display: grid;
    gap: 8px;
    justify-items: start;
    padding-bottom: 12px;
    border-bottom: 1px solid var(--separator);
    overflow-wrap: anywhere;
  }

  .item:last-of-type {
    border-bottom: 0;
    padding-bottom: 0;
  }

  .mine {
    color: var(--hint);
  }

  .better {
    padding: 10px 12px;
    border-radius: 12px;
    background: color-mix(in srgb, var(--ok) 12%, transparent);
    font-weight: 500;
  }

  ul {
    margin: 0;
    padding-left: 18px;
    font-size: 14px;
  }

  .btn-small {
    padding: 0 14px;
  }

  .center {
    text-align: center;
  }
</style>

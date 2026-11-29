<script lang="ts">
  import type { DrillResult, DrillTask } from '../../lib/api'
  import { t, type Key } from '../../lib/i18n/index.svelte'

  // Одно задание тренажёра: исправить фразу, выбрать вариант или вписать пропущенное слово. После ответа —
  // верно ли, правильный ответ, пояснение и что будет с этой ошибкой дальше.
  let { task, result, busy, onsubmit }: { task: DrillTask; result: DrillResult | null; busy: boolean; onsubmit: (answer: string) => void } =
    $props()

  // Поле «исправь» сразу с фразой ученика: на телефоне проще поправить, чем набрать заново.
  // svelte-ignore state_referenced_locally
  let value = $state(task.kind === 'fix' ? task.text : '')
  const answered = $derived(result !== null)
  const parts = $derived(task.text.split('____'))

  function submit(e: SubmitEvent) {
    e.preventDefault()
    if (value.trim() && !busy && !answered) onsubmit(value)
  }
</script>

<form class="card task" onsubmit={submit}>
  <p class="kicker">
    <span>{task.source === 'slang' ? t('drill.kind.slang') : t(`drill.kind.${task.kind}` as Key)}</span>
    <span class="tag">{t(`drill.topic.${task.topic}` as Key)}</span>
  </p>

  {#if task.source === 'slang'}
    <p class="phrase">{task.text}</p>
  {:else if task.kind !== 'fix'}
    <div class="was">
      <span class="tag">{t('drill.was')}</span>
      <s>{task.wrong}</s>
    </div>
  {/if}

  {#if task.kind === 'fix'}
    <label>
      <span class="tag">{t('drill.fixLabel')}</span>
      <textarea bind:value rows="4" disabled={answered} autocapitalize="sentences" spellcheck="false"></textarea>
    </label>
  {:else if task.kind === 'gap'}
    <p class="gap">
      {parts[0]}<input
        bind:value
        aria-label={t('drill.gapLabel')}
        maxlength="40"
        disabled={answered}
        autocomplete="off"
        autocapitalize="off"
        spellcheck="false"
      />{parts.slice(1).join('____')}
    </p>
  {:else}
    <div class="options" role="radiogroup">
      {#each task.options as o (o)}
        <button
          type="button"
          role="radio"
          aria-checked={value === o}
          class:on={value === o}
          class:right={answered && o === result?.answer}
          class:wrong={answered && value === o && !result?.correct}
          disabled={answered}
          onclick={() => (value = o)}>{o}</button
        >
      {/each}
    </div>
  {/if}

  {#if result}
    <div class="verdict" class:good={result.correct}>
      <strong>{result.correct ? t('drill.right') : t('drill.wrong')}</strong>
      {#if !result.correct || task.kind !== 'choice'}<p>{t('drill.answer', { a: result.answer })}</p>{/if}
      {#if result.why}<p class="hint">{result.why}</p>{/if}
      <p class="tag">
        {result.learned ? t('drill.learned') : result.correct ? t('drill.later') : t('drill.again')}
      </p>
    </div>
  {:else}
    <button class="btn" disabled={!value.trim() || busy}>{t('drill.check')}</button>
  {/if}
</form>

<style>
  .task {
    display: grid;
    gap: 14px;
  }

  .kicker {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 4px 12px;
    font-weight: 600;
  }

  .phrase {
    font-size: 24px;
    font-weight: 700;
    text-align: center;
    overflow-wrap: anywhere;
  }

  .verdict .hint {
    white-space: pre-line;
  }

  .was {
    display: grid;
    gap: 2px;
    overflow-wrap: anywhere;
  }

  s {
    color: var(--danger);
    text-decoration-thickness: 1px;
  }

  label {
    display: grid;
    gap: 6px;
  }

  textarea,
  input {
    border: 1px solid var(--separator);
    border-radius: 12px;
    background: var(--surface);
    color: inherit;
    font: inherit;
  }

  textarea {
    width: 100%;
    padding: 10px 12px;
    resize: vertical;
  }

  textarea:focus,
  input:focus {
    border-color: var(--accent);
    outline: none;
  }

  .gap {
    line-height: 2.2;
    font-size: 17px;
    overflow-wrap: anywhere;
  }

  input {
    width: 7em;
    max-width: 100%;
    min-height: 36px;
    margin: 0 4px;
    padding: 2px 10px;
  }

  .options {
    display: grid;
    gap: 8px;
  }

  .options button {
    min-height: 48px;
    padding: 10px 14px;
    border: 1px solid var(--separator);
    border-radius: 12px;
    text-align: left;
    overflow-wrap: anywhere;
  }

  .options button:disabled {
    cursor: default;
  }

  .on {
    border-color: var(--accent);
    background: color-mix(in srgb, var(--accent) 12%, transparent);
  }

  .options .right {
    border-color: var(--ok);
    background: color-mix(in srgb, var(--ok) 14%, transparent);
  }

  .options .wrong {
    border-color: var(--danger);
    background: color-mix(in srgb, var(--danger) 12%, transparent);
  }

  .verdict {
    display: grid;
    gap: 4px;
    padding: 12px 14px;
    border-radius: 12px;
    background: color-mix(in srgb, var(--danger) 10%, transparent);
    overflow-wrap: anywhere;
  }

  .verdict strong {
    color: var(--danger);
  }

  .good {
    background: color-mix(in srgb, var(--ok) 12%, transparent);
  }

  .good strong {
    color: var(--ok);
  }
</style>
